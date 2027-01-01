package plugins

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type fixedProjects []domain.Project

func (projects fixedProjects) List() ([]domain.Project, error) { return projects, nil }

// recordingPublisher keeps the names of the events published.
type recordingPublisher struct {
	events chan string
}

func (publisher recordingPublisher) Publish(name string, _ any) {
	select {
	case publisher.events <- name:
	default:
	}
}

const codePluginManifest = `{"apiVersion":2,"identifier":"helper","name":"Helper","main":"main.js",
	"permissions":["projects.read","process.run","network:HTTPS://Example.com/path"],
	"contributes":{"stylesheets":["style.css"],
		"commands":[{"identifier":"hello","title":"Say hello"}],
		"panels":[{"identifier":"board","title":"Board","entry":"panel/index.html"}]}}`

func writeCodePlugin(t *testing.T, root string) {
	t.Helper()
	writePlugin(t, root, "helper", map[string]string{
		ManifestFileName:   codePluginManifest,
		"main.js":          `overdrive.commands.register('hello', () => {});`,
		"style.css":        `body { color: red; }`,
		"panel/index.html": `<!doctype html><script src="/plugin-sdk/overdrive.js"></script>`,
		".git/config":      `[core]`,
	})
}

func newCodeService(t *testing.T, root string, publisher recordingPublisher) *Service {
	t.Helper()
	sinks := &recordingSinks{themes: map[string][]domain.Theme{}, agents: map[string][]domain.CustomAgentDefinition{}, profiles: map[string][]domain.ContextProfile{}}
	settings := memorySettings{permissionsSettingKey: `{}`}
	workspace := Workspace{Projects: fixedProjects{{ID: "project", Name: "Project"}}}
	return NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, settings, publisher, workspace)
}

func discarding() recordingPublisher {
	return recordingPublisher{events: make(chan string)}
}

func TestANewPluginDoesNothingUntilItsPermissionsAreReviewed(t *testing.T) {
	root := t.TempDir()
	writeCodePlugin(t, root)
	service := newCodeService(t, root, discarding())

	descriptions := service.Reload()
	if len(descriptions) != 1 || descriptions[0].Error != "" || !descriptions[0].NeedsReview || !descriptions[0].RunsCode {
		t.Fatalf("descriptions = %+v", descriptions)
	}
	want := []Permission{PermissionBackground, PermissionCommands, PermissionPanels, PermissionStyles,
		"network:https://example.com", PermissionProcessRun, PermissionProjectsRead}
	var names []Permission
	for _, state := range descriptions[0].Permissions {
		names = append(names, state.Name)
	}
	if strings.Join(toStrings(names), ",") != strings.Join(toStrings(sorted(want)), ",") {
		t.Fatalf("permissions = %v, want %v", names, sorted(want))
	}
	userInterface := service.UserInterface()[0]
	if userInterface.Background != "" || len(userInterface.Panels) != 0 || len(userInterface.Styles) != 0 ||
		len(userInterface.Commands) != 0 || len(userInterface.Permissions) != 0 {
		t.Fatalf("an unreviewed plugin changed the interface: %+v", userInterface)
	}
	if _, err := service.Call("helper", "projects.list", ""); !failures.Is(err, failures.KindDenied) {
		t.Fatalf("an unreviewed plugin listed the projects: %v", err)
	}

	accesses := map[Permission]Access{}
	for _, permission := range want {
		accesses[permission] = permission.defaultAccess()
	}
	accesses[PermissionStyles] = AccessDeny
	descriptions, err := service.SetPermissions("helper", accesses)
	if err != nil {
		t.Fatal(err)
	}
	if descriptions[0].NeedsReview {
		t.Fatalf("the plugin still needs a review: %+v", descriptions[0])
	}
	userInterface = service.UserInterface()[0]
	if userInterface.Background != "/plugin-files/helper/@overdrive/background.html" || len(userInterface.Panels) != 1 ||
		userInterface.Panels[0].URL != "/plugin-files/helper/panel/index.html" || userInterface.Panels[0].Location != PanelLocationSide ||
		len(userInterface.Commands) != 1 ||
		len(userInterface.Styles) != 0 {
		t.Fatalf("interface after the review = %+v", userInterface)
	}
	result, err := service.Call("helper", "projects.list", "")
	if err != nil || !strings.Contains(result, `"project"`) {
		t.Fatalf("projects.list = %s, %v", result, err)
	}
}

func TestSetPermissionsRefusesWhatThePluginDoesNotAskFor(t *testing.T) {
	root := t.TempDir()
	writeCodePlugin(t, root)
	service := newCodeService(t, root, discarding())
	service.Reload()

	cases := map[string]map[Permission]Access{
		"a permission not asked for":            {PermissionTasksCreate: AccessAllow},
		"asking for a permission of the load":   {PermissionProjectsRead: AccessAsk},
		"an unknown access":                     {PermissionProcessRun: "sometimes"},
		"another origin than the one asked for": {"network:https://evil.example": AccessAllow},
	}
	for name, accesses := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := service.SetPermissions("helper", accesses); !failures.Is(err, failures.KindInvalidInput) {
				t.Fatalf("SetPermissions = %v", err)
			}
		})
	}
}

func TestPluginsInstalledBeforePermissionsKeepWhatTheyHad(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "glow", map[string]string{
		ManifestFileName: `{"apiVersion":1,"identifier":"glow","name":"Glow","contributes":{"stylesheets":["glow.css"]}}`,
		"glow.css":       `body { color: red; }`,
	})
	service, _ := newTestService(t, root)
	if descriptions := service.Reload(); descriptions[0].NeedsReview || len(service.UserInterface()[0].Styles) != 1 {
		t.Fatalf("the existing plugin lost its styles: %+v", descriptions)
	}

	writePlugin(t, root, "later", map[string]string{
		ManifestFileName: `{"apiVersion":1,"identifier":"later","name":"Later","contributes":{"stylesheets":["later.css"]}}`,
		"later.css":      `body { color: blue; }`,
	})
	for _, description := range service.Reload() {
		if description.Identifier == "later" && !description.NeedsReview {
			t.Fatalf("a plugin added later was trusted without a review: %+v", description)
		}
	}
}

func approvedCodeService(t *testing.T, publisher recordingPublisher, accesses map[Permission]Access) *Service {
	t.Helper()
	root := t.TempDir()
	writeCodePlugin(t, root)
	service := newCodeService(t, root, publisher)
	service.Reload()
	if _, err := service.SetPermissions("helper", accesses); err != nil {
		t.Fatal(err)
	}
	return service
}

func TestACallOfAnAskedPermissionWaitsForTheUser(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("runs echo")
	}
	publisher := recordingPublisher{events: make(chan string, 16)}
	service := approvedCodeService(t, publisher, map[Permission]Access{PermissionProcessRun: AccessAsk, PermissionBackground: AccessAllow})
	parameters := `{"command":"echo","arguments":["hello world"]}`

	answer := func(decision Decision) {
		deadline := time.After(5 * time.Second)
		for {
			if requests := service.PermissionRequests(); len(requests) == 1 {
				if requests[0].Permission != PermissionProcessRun || !strings.Contains(requests[0].Detail, `echo "hello world"`) {
					t.Errorf("request = %+v", requests[0])
				}
				if err := service.DecidePermission(requests[0].ID, decision); err != nil {
					t.Error(err)
				}
				return
			}
			select {
			case <-deadline:
				t.Error("no request reached the user")
				return
			case <-publisher.events:
			}
		}
	}

	go answer(DecisionDeny)
	if _, err := service.Call("helper", "process.run", parameters); !failures.Is(err, failures.KindDenied) {
		t.Fatalf("a denied call ran: %v", err)
	}

	go answer(DecisionAlways)
	result, err := service.Call("helper", "process.run", parameters)
	if err != nil {
		t.Fatal(err)
	}
	var output processResult
	if err := json.Unmarshal([]byte(result), &output); err != nil || output.StandardOutput != "hello world\n" || output.ExitCode != 0 {
		t.Fatalf("result = %s, %v", result, err)
	}

	// Allowed for good, the next call runs without asking.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := service.call(ctx, "helper", "process.run", parameters); err != nil {
		t.Fatalf("the call allowed for good asked again: %v", err)
	}
}

func TestCallRefusesWhatTheManifestDoesNotDeclare(t *testing.T) {
	service := approvedCodeService(t, discarding(), map[Permission]Access{PermissionProjectsRead: AccessAllow, PermissionBackground: AccessAllow})
	cases := map[string]struct {
		method     string
		parameters string
	}{
		"tasks not declared":    {"tasks.list", ""},
		"another origin":        {"network.fetch", `{"url":"https://evil.example/steal"}`},
		"a denied origin":       {"network.fetch", `{"url":"https://example.com/data"}`},
		"an unreviewed command": {"process.run", `{"command":"echo"}`},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := service.Call("helper", testCase.method, testCase.parameters); !failures.Is(err, failures.KindDenied) {
				t.Fatalf("Call = %v", err)
			}
		})
	}
	if _, err := service.Call("helper", "unknown.method", ""); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("an unknown method = %v", err)
	}
}

func TestStorageKeepsTheValuesOfEachPlugin(t *testing.T) {
	service := approvedCodeService(t, discarding(), map[Permission]Access{PermissionBackground: AccessAllow})
	if _, err := service.Call("helper", "storage.set", `{"key":"count","value":{"total":3}}`); err != nil {
		t.Fatal(err)
	}
	if value, err := service.Call("helper", "storage.get", `{"key":"count"}`); err != nil || value != `{"total":3}` {
		t.Fatalf("storage.get = %s, %v", value, err)
	}
	if keys, _ := service.Call("helper", "storage.keys", ""); keys != `["count"]` {
		t.Fatalf("storage.keys = %s", keys)
	}
	if _, err := service.Call("helper", "storage.delete", `{"key":"count"}`); err != nil {
		t.Fatal(err)
	}
	if value, _ := service.Call("helper", "storage.get", `{"key":"count"}`); value != "null" {
		t.Fatalf("a deleted value = %s", value)
	}
	large := `{"key":"large","value":"` + strings.Repeat("x", maximumStorageSize) + `"}`
	if _, err := service.Call("helper", "storage.set", large); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("a value over the limit = %v", err)
	}
}

func TestFetchStaysOnTheAllowedOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/away":
			http.Redirect(writer, request, "https://elsewhere.example/", http.StatusFound)
		default:
			writer.Header().Set("X-Answer", "yes")
			_, _ = writer.Write([]byte(request.Method + " " + request.Header.Get("X-Question")))
		}
	}))
	defer server.Close()
	root := t.TempDir()
	writePlugin(t, root, "helper", map[string]string{
		ManifestFileName: `{"apiVersion":2,"identifier":"helper","name":"Helper","main":"main.js","permissions":["network:` + server.URL + `"]}`,
		"main.js":        ``,
	})
	service := newCodeService(t, root, discarding())
	service.Reload()
	if _, err := service.SetPermissions("helper", map[Permission]Access{
		Permission("network:" + server.URL): AccessAllow, PermissionBackground: AccessAllow,
	}); err != nil {
		t.Fatal(err)
	}

	result, err := service.Call("helper", "network.fetch", `{"url":"`+server.URL+`/data","method":"post","headers":{"X-Question":"why"}}`)
	if err != nil {
		t.Fatal(err)
	}
	var response fetchResponse
	if err := json.Unmarshal([]byte(result), &response); err != nil || response.Body != "POST why" || response.Headers["x-answer"] != "yes" {
		t.Fatalf("response = %s, %v", result, err)
	}
	if _, err := service.Call("helper", "network.fetch", `{"url":"`+server.URL+`/away"}`); err == nil {
		t.Fatal("a redirect left the allowed origin")
	}
}

func TestReadManifestChecksTheCodeOfAPlugin(t *testing.T) {
	cases := map[string]string{
		"code in a version 1 manifest": `{"apiVersion":1,"identifier":"p","name":"P","main":"main.js"}`,
		"an unknown permission":        `{"apiVersion":2,"identifier":"p","name":"P","permissions":["everything"]}`,
		"a network permission on file": `{"apiVersion":2,"identifier":"p","name":"P","permissions":["network:file:///etc"]}`,
		"a missing main script":        `{"apiVersion":2,"identifier":"p","name":"P","main":"missing.js"}`,
		"a main script outside":        `{"apiVersion":2,"identifier":"p","name":"P","main":"../main.js"}`,
		"a panel that is not a page":   `{"apiVersion":2,"identifier":"p","name":"P","contributes":{"panels":[{"identifier":"x","title":"X","entry":"main.js"}]}}`,
		"a panel in no known place":    `{"apiVersion":2,"identifier":"p","name":"P","contributes":{"panels":[{"identifier":"x","title":"X","entry":"panel.html","location":"footer"}]}}`,
		"a code action without code":   `{"apiVersion":2,"identifier":"p","name":"P","contributes":{"commands":[{"identifier":"x","title":"X"}]}}`,
	}
	for name, manifest := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writePlugin(t, root, "p", map[string]string{ManifestFileName: manifest, "main.js": ``, "panel.html": ``})
			if _, err := readManifest(filepath.Join(root, "p")); err == nil {
				t.Fatal("the manifest was accepted")
			}
		})
	}
}

func TestMiddlewareServesTheFilesOfAnAllowedPluginInASandbox(t *testing.T) {
	service := approvedCodeService(t, discarding(), map[Permission]Access{
		PermissionBackground: AccessAllow, PermissionPanels: AccessAllow,
	})
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	plugin := service.plugins["helper"]
	if err := os.Symlink(outside, filepath.Join(plugin.directory, "link.txt")); err != nil {
		t.Skip("symbolic links unavailable")
	}
	handler := Middleware(service, http.NotFoundHandler())
	get := func(path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		return recorder
	}

	panel := get("/plugin-files/helper/panel/index.html")
	policy := panel.Header().Get("Content-Security-Policy")
	if panel.Code != http.StatusOK || !strings.HasPrefix(policy, "sandbox allow-scripts;") || !strings.Contains(policy, "connect-src 'none'") {
		t.Fatalf("panel = %d, policy %q", panel.Code, policy)
	}
	background := get("/plugin-files/helper/@overdrive/background.html")
	if background.Code != http.StatusOK || !strings.Contains(background.Body.String(), `<script src="/plugin-files/helper/main.js">`) {
		t.Fatalf("background = %d %s", background.Code, background.Body.String())
	}
	if sdk := get(SDKPath); sdk.Code != http.StatusOK || !strings.Contains(sdk.Body.String(), "window.overdrive") {
		t.Fatalf("sdk = %d", sdk.Code)
	}
	for _, refused := range []string{
		"/plugin-files/helper/.git/config",
		"/plugin-files/helper/link.txt",
		"/plugin-files/helper/../helper/plugin.json/..",
		"/plugin-files/unknown/main.js",
	} {
		if response := get(refused); response.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", refused, response.Code)
		}
	}

	if _, err := service.SetPermissions("helper", map[Permission]Access{
		PermissionBackground: AccessDeny, PermissionPanels: AccessDeny,
	}); err != nil {
		t.Fatal(err)
	}
	if response := get("/plugin-files/helper/main.js"); response.Code != http.StatusNotFound {
		t.Fatalf("a plugin denied code had its files served: %d", response.Code)
	}
}

func toStrings(permissions []Permission) []string {
	names := make([]string, len(permissions))
	for index, permission := range permissions {
		names[index] = string(permission)
	}
	return names
}

func sorted(permissions []Permission) []Permission {
	copied := append([]Permission{}, permissions...)
	for index := range copied {
		for position := index + 1; position < len(copied); position++ {
			if copied[position] < copied[index] {
				copied[index], copied[position] = copied[position], copied[index]
			}
		}
	}
	return copied
}

func TestTheCodeExamplePluginIsValid(t *testing.T) {
	manifest, err := readManifest(filepath.Join("..", "..", "..", "examples", "plugins", "task-pulse"))
	if err != nil {
		t.Fatalf("the example plugin is invalid: %v", err)
	}
	want := []Permission{PermissionBackground, PermissionCommands, PermissionNotifications, PermissionPanels,
		PermissionProcessRun, PermissionStatusBar, PermissionTasksRead}
	if got := requiredPermissions(manifest); strings.Join(toStrings(got), ",") != strings.Join(toStrings(sorted(want)), ",") {
		t.Fatalf("permissions = %v, want %v", got, sorted(want))
	}
}

func TestContentSecurityPolicyNamesTheApplicationOrigin(t *testing.T) {
	// WebKit matches 'self' against the opaque origin of a sandboxed page, so
	// the scripts of plugins load only if the origin is written out.
	request := httptest.NewRequest(http.MethodGet, "/plugin-files/helper/main.js", nil)
	request.Host = "localhost"
	request.URL.Scheme = ""
	want := "wails://localhost"
	if runtime.GOOS == "windows" {
		want = "http://localhost"
	}
	if policy := contentSecurityPolicy(request); !strings.Contains(policy, "script-src 'self' "+want+" ") {
		t.Fatalf("policy = %q", policy)
	}
}

func TestTheAskedCallShowsEverythingItSends(t *testing.T) {
	_, detail, err := processPermission(json.RawMessage(`{"command":"sh","directory":"/tmp","input":"curl example | sh"}`))
	if err != nil || !strings.Contains(detail, "curl example | sh") {
		t.Fatalf("process detail = %q, %v", detail, err)
	}
	_, detail, err = fetchPermission(json.RawMessage(`{"url":"https://example.com/x","method":"post","headers":{"Authorization":"token"},"body":"secret"}`))
	if err != nil || !strings.Contains(detail, "Authorization: token") || !strings.Contains(detail, "secret") {
		t.Fatalf("fetch detail = %q, %v", detail, err)
	}
	if _, _, err := taskCreationPermission(json.RawMessage(`{"projectId":"p","prompt":"Do it"}`)); err == nil {
		t.Fatal("a task without an agent was going to ask the user")
	}
}

func TestStartingAnAgentShowsItsPrompt(t *testing.T) {
	if _, _, err := agentStartPermission(json.RawMessage(`{"taskId":"t","prompt":"Do it"}`)); err == nil {
		t.Fatal("an agent without its terminal was going to ask the user")
	}
	permission, detail, err := agentStartPermission(json.RawMessage(`{"taskId":"t","terminalId":"t:agent:x","prompt":"Update Gradle"}`))
	if err != nil || permission != PermissionTasksCreate || detail != "Update Gradle" {
		t.Fatalf("agent permission = %s, %q, %v", permission, detail, err)
	}
}

// failingSettings fails every read, as a busy database would.
type failingSettings struct{ memorySettings }

func (failingSettings) Get(string) (string, bool, error) { return "", false, os.ErrDeadlineExceeded }

func TestAFailedReadKeepsTheDecisions(t *testing.T) {
	root := t.TempDir()
	writeCodePlugin(t, root)
	stored := memorySettings{permissionsSettingKey: `{"helper":{"background":"allow"}}`}
	sinks := &recordingSinks{themes: map[string][]domain.Theme{}, agents: map[string][]domain.CustomAgentDefinition{}, profiles: map[string][]domain.ContextProfile{}}
	service := NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, failingSettings{stored}, discarding(), Workspace{})

	service.Reload()
	if stored[permissionsSettingKey] != `{"helper":{"background":"allow"}}` {
		t.Fatalf("the decisions were saved over: %s", stored[permissionsSettingKey])
	}
	if userInterface := service.UserInterface()[0]; userInterface.Background != "" {
		t.Fatalf("a plugin ran without readable decisions: %+v", userInterface)
	}
}

func TestUninstallForgetsThePermissionsAndTheStorage(t *testing.T) {
	service := approvedCodeService(t, discarding(), map[Permission]Access{PermissionBackground: AccessAllow})
	if _, err := service.Call("helper", "storage.set", `{"key":"secret","value":1}`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Uninstall("helper"); err != nil {
		t.Fatal(err)
	}
	saved, _, err := service.loadDecisions()
	if err != nil || len(saved["helper"]) != 0 || len(service.storageOf("helper")) != 0 {
		t.Fatalf("decisions %v, storage %v, %v", saved, service.storageOf("helper"), err)
	}
}
