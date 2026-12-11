package plugins

import (
	_ "embed"
	"fmt"
	"html"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// filesPathPrefix starts the address of the files of a plugin:
// /plugin-files/<identifier>/<path inside the plugin>.
const filesPathPrefix = "/plugin-files/"

// SDKPath is the address of the script giving plugin code its API.
const SDKPath = "/plugin-sdk/overdrive.js"

// backgroundPageName is the page generated to run the main script of a
// plugin; the @ keeps it apart from the files of the plugin.
const backgroundPageName = "@overdrive/background.html"

// servedContentTypes are the types of the files pages need, written out:
// on Windows the registry may map .js to text/plain, which nosniff refuses.
var servedContentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
}

// sdkScript is the API of plugin code: it talks to the application with
// messages to the parent window, the only way out of the sandbox.
//
//go:embed sdk/overdrive.js
var sdkScript []byte

// fileAddress returns the address a file of a plugin is served at.
func fileAddress(pluginIdentifier string, relativePath string) string {
	segments := strings.Split(filepath.ToSlash(filepath.Clean(relativePath)), "/")
	for index, segment := range segments {
		segments[index] = url.PathEscape(segment)
	}
	return filesPathPrefix + url.PathEscape(pluginIdentifier) + "/" + strings.Join(segments, "/")
}

// backgroundAddress returns the address of the page running the main script.
func backgroundAddress(pluginIdentifier string) string {
	return filesPathPrefix + url.PathEscape(pluginIdentifier) + "/" + backgroundPageName
}

// contentSecurityPolicy keeps plugin pages in a sandbox: they get an opaque
// origin, so they cannot reach the application, its storage or its bindings,
// and they cannot load or send anything outside the application. They reach
// the network only through the plugin API, which checks their permissions.
func contentSecurityPolicy(request *http.Request) string {
	// WebKit matches 'self' against the opaque origin of a sandboxed page,
	// that is against nothing: the address of the application is written out.
	sources := "'self'"
	if request.Host != "" {
		sources += " " + applicationScheme(request) + "://" + request.Host
	}
	return strings.Join([]string{
		"sandbox allow-scripts",
		"default-src 'none'",
		"script-src " + sources + " 'unsafe-inline' 'unsafe-eval'",
		"style-src " + sources + " 'unsafe-inline'",
		"img-src " + sources + " data: blob:",
		"font-src " + sources + " data:",
		"media-src " + sources + " data: blob:",
		"connect-src 'none'",
		"worker-src blob:",
		"frame-src 'none'",
		"object-src 'none'",
		"form-action 'none'",
		"base-uri 'none'",
	}, "; ")
}

// applicationScheme returns the scheme the window loads the application
// with: wails:// on macOS and Linux, http:// on Windows.
func applicationScheme(request *http.Request) string {
	if request.URL.Scheme != "" {
		return request.URL.Scheme
	}
	if runtime.GOOS == "windows" {
		return "http"
	}
	return "wails"
}

// Middleware serves the files of the enabled plugins allowed to run code,
// and the SDK, to the sandboxed frames of the interface. It is a function, not
// a method, so that it is not bound to the frontend.
func Middleware(service *Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case request.URL.Path == SDKPath:
			service.serve(writer, request, "overdrive.js", sdkScript)
		case strings.HasPrefix(request.URL.Path, filesPathPrefix):
			service.serveFile(writer, request)
		default:
			next.ServeHTTP(writer, request)
		}
	})
}

func (service *Service) serveFile(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	identifier, relativePath, found := strings.Cut(strings.TrimPrefix(request.URL.Path, filesPathPrefix), "/")
	service.mutex.Lock()
	plugin, loaded := service.plugins[identifier]
	userInterface, active := service.activeInterface(identifier)
	service.mutex.Unlock()
	if !found || !loaded || !active || (userInterface.Background == "" && len(userInterface.Panels) == 0) {
		http.NotFound(writer, request)
		return
	}
	if relativePath == backgroundPageName {
		if userInterface.Background == "" {
			http.NotFound(writer, request)
			return
		}
		service.serve(writer, request, "background.html", backgroundPage(plugin.manifest))
		return
	}
	content, err := readServedFile(plugin.directory, relativePath)
	if err != nil {
		http.NotFound(writer, request)
		return
	}
	service.serve(writer, request, relativePath, content)
}

// activeInterface returns the interface of an enabled plugin; the caller
// holds the mutex.
func (service *Service) activeInterface(identifier string) (UserInterface, bool) {
	for _, userInterface := range service.userInterfaces {
		if userInterface.PluginIdentifier == identifier {
			return userInterface, true
		}
	}
	return UserInterface{}, false
}

// readServedFile reads a file of a plugin, refusing hidden files, such as
// the .git folder, and links leading out of the plugin.
func readServedFile(directory string, relativePath string) ([]byte, error) {
	cleaned := path.Clean("/" + relativePath)
	for _, segment := range strings.Split(cleaned, "/") {
		if strings.HasPrefix(segment, ".") {
			return nil, fmt.Errorf("%s is hidden", relativePath)
		}
	}
	root, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(directory, filepath.FromSlash(cleaned)))
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(resolved, root+string(filepath.Separator)) {
		return nil, fmt.Errorf("%s leaves the plugin", relativePath)
	}
	information, err := os.Stat(resolved)
	if err != nil || information.IsDir() {
		return nil, fmt.Errorf("%s is not a file", relativePath)
	}
	return os.ReadFile(resolved)
}

// serve writes a file to a sandboxed frame.
func (service *Service) serve(writer http.ResponseWriter, request *http.Request, name string, content []byte) {
	contentType, known := servedContentTypes[strings.ToLower(path.Ext(name))]
	if !known {
		contentType = mime.TypeByExtension(path.Ext(name))
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	headers := writer.Header()
	headers.Set("Content-Type", contentType)
	headers.Set("Content-Security-Policy", contentSecurityPolicy(request))
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Cache-Control", "no-store")
	// Frames with an opaque origin load fonts and module scripts in CORS
	// mode; nothing else reads these responses across origins.
	headers.Set("Access-Control-Allow-Origin", "*")
	writer.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		_, _ = writer.Write(content)
	}
}

// backgroundPage is the page running the main script of a plugin.
func backgroundPage(manifest Manifest) []byte {
	return []byte(`<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <title>` + html.EscapeString(manifest.Name) + `</title>
    <script src="` + SDKPath + `"></script>
    <script src="` + html.EscapeString(fileAddress(manifest.Identifier, manifest.Main)) + `"></script>
  </head>
  <body></body>
</html>
`)
}
