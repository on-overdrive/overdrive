// Package websessions keeps the sessions of web applications the user signs
// in to, such as one behind a single sign-on page, in a browser window of the
// application. Plugins send their requests through that window, so the
// session cookies never leave it.
package websessions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// silentSignInDelay is how long a hidden window may sign in alone, as
	// when the sign-on page remembers the user, before it is shown.
	silentSignInDelay = 8 * time.Second
	// settledPageDelay is how long a page other than the ready one stays
	// before it is taken for a sign-in page waiting for the user, rather than
	// a step of a sign-in going on alone.
	settledPageDelay = 1500 * time.Millisecond
	// signInTimeout bounds the wait for the user to sign in.
	signInTimeout = 10 * time.Minute
	// headerCaptureDelay is how long the page has, once signed in, to send
	// the headers asked for, such as a CSRF token.
	headerCaptureDelay = 10 * time.Second
	// requestTimeout bounds a request sent through a session.
	requestTimeout = 30 * time.Second
	// maximumResponseSize bounds the body of a response.
	maximumResponseSize = 8 * 1024 * 1024
)

// ConnectRequest opens the session of an origin.
type ConnectRequest struct {
	// Title names the window, such as the name of the plugin.
	Title string `json:"title"`
	// URL is the page to open, on the origin of the session.
	URL string `json:"url"`
	// ReadyURL starts the addresses telling that the user is signed in,
	// such as https://example.com/app/.
	ReadyURL string `json:"readyUrl"`
	// CaptureHeaders are request headers the page itself sends, such as a
	// CSRF token, added to the requests sent through the session.
	CaptureHeaders []string `json:"captureHeaders"`
}

// Request is an HTTP request sent through a session.
type Request struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// Response is the answer to a request sent through a session.
type Response struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
	// SignedOut tells that the session ended: the request left the origin,
	// as to the sign-on page, or was refused for want of a session.
	SignedOut bool `json:"signedOut"`
}

// Status tells whether the session of an origin is open.
type Status struct {
	Connected bool `json:"connected"`
	// Supported is false where the application cannot open sessions yet.
	Supported bool `json:"supported"`
}

// Service opens, uses and closes the sessions, one for each origin.
type Service struct {
	browser  browser
	mutex    sync.Mutex
	sessions map[string]*session
}

// NewService returns the service, whose windows keep their cookies in
// dataDirectory.
func NewService(dataDirectory string) *Service {
	return newService(newPlatformBrowser(dataDirectory))
}

func newService(browser browser) *Service {
	return &Service{browser: browser, sessions: map[string]*session{}}
}

// Connect opens the session of an origin: the page opens hidden, and shows
// when the user has to sign in. It returns once signed in, or fails when the
// user closes the window.
func (service *Service) Connect(ctx context.Context, request ConnectRequest) error {
	if !service.browser.Supported() {
		return failures.New(failures.KindInvalidInput, "signing in to a web application is not available on this system yet")
	}
	origin, err := OriginOf(request.URL)
	if err != nil {
		return err
	}
	readyURL := request.ReadyURL
	if readyURL == "" {
		readyURL = origin + "/"
	}
	if readyOrigin, err := OriginOf(readyURL); err != nil || readyOrigin != origin {
		return failures.New(failures.KindInvalidInput, "the address telling that the user is signed in must be on "+origin)
	}

	service.mutex.Lock()
	current := service.sessions[origin]
	if current != nil && current.isConnected() {
		service.mutex.Unlock()
		return nil
	}
	if current != nil {
		current.close()
	}
	opened := newSession(origin, readyURL, request.CaptureHeaders)
	service.sessions[origin] = opened
	service.mutex.Unlock()

	page, err := service.browser.Open(pageOptions{Title: request.Title, Origin: origin, URL: request.URL, Events: opened.events()})
	if err != nil {
		service.forget(opened)
		return err
	}
	opened.attach(page)
	if err := opened.waitForSignIn(ctx); err != nil {
		opened.close()
		service.forget(opened)
		return err
	}
	return nil
}

// Fetch sends a request through the session of its origin, as the page of
// the application would.
func (service *Service) Fetch(ctx context.Context, request Request) (Response, error) {
	origin, err := OriginOf(request.URL)
	if err != nil {
		return Response{}, err
	}
	service.mutex.Lock()
	current := service.sessions[origin]
	service.mutex.Unlock()
	if current == nil || !current.isConnected() {
		return Response{SignedOut: true}, nil
	}
	response, err := current.fetch(ctx, request)
	if err == nil && !response.SignedOut {
		// The application may have renewed its cookies.
		current.keepCookies()
	}
	return response, err
}

// Status tells whether the session of an origin is open.
func (service *Service) Status(origin string) Status {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	current := service.sessions[origin]
	return Status{Connected: current != nil && current.isConnected(), Supported: service.browser.Supported()}
}

// Disconnect closes the window of a session. The cookies stay, so that the
// sign-on page may remember the user next time.
func (service *Service) Disconnect(origin string) {
	service.mutex.Lock()
	current := service.sessions[origin]
	delete(service.sessions, origin)
	service.mutex.Unlock()
	if current != nil {
		current.close()
	}
}

// Shutdown closes every window, as the application quits.
func (service *Service) Shutdown() {
	service.mutex.Lock()
	sessions := service.sessions
	service.sessions = map[string]*session{}
	service.mutex.Unlock()
	for _, current := range sessions {
		current.close()
	}
}

func (service *Service) forget(forgotten *session) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.sessions[forgotten.origin] == forgotten {
		delete(service.sessions, forgotten.origin)
	}
}

// OriginOf returns the scheme, host and port of an https address, or of an
// http one on this computer.
func OriginOf(address string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && (parsed.Scheme != "http" || !isLoopback(parsed.Hostname()))) {
		return "", failures.New(failures.KindInvalidInput, fmt.Sprintf("%q is not an https address", address))
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host), nil
}

func isLoopback(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// session is the window of one origin and what it learned.
type session struct {
	origin         string
	readyURL       string
	captureHeaders []string

	mutex     sync.Mutex
	page      page
	location  string
	connected bool
	closed    bool
	captured  map[string]string
	pending   map[string]chan pageAnswer
	// changed is closed and replaced at each change the waits look for.
	changed chan struct{}
}

// pageAnswer is what the page posts back for a request.
type pageAnswer struct {
	Identifier string            `json:"overdriveRequest"`
	Status     int               `json:"status"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	URL        string            `json:"url"`
	Error      string            `json:"error"`
}

func newSession(origin string, readyURL string, captureHeaders []string) *session {
	return &session{
		origin: origin, readyURL: readyURL, captureHeaders: captureHeaders,
		captured: map[string]string{}, pending: map[string]chan pageAnswer{}, changed: make(chan struct{}),
	}
}

func (current *session) events() pageEvents {
	return pageEvents{
		Navigated: current.navigated,
		Message:   current.received,
		Request:   current.requested,
		Closed:    current.windowClosed,
	}
}

func (current *session) attach(opened page) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.page = opened
}

// notify wakes the waits up; the mutex is held.
func (current *session) notify() {
	close(current.changed)
	current.changed = make(chan struct{})
}

func (current *session) navigated(address string) {
	slog.Info("web session page", "origin", current.origin, "page", withoutQuery(address))
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.location = address
	if strings.HasPrefix(address, current.readyURL) {
		current.connected = true
	} else if !strings.HasPrefix(address, current.origin+"/") {
		// Sent away, as to the sign-on page: the session ended.
		current.connected = false
	}
	current.notify()
}

func (current *session) requested(address string, headers map[string]string) {
	if !strings.HasPrefix(address, current.origin+"/") {
		return
	}
	current.mutex.Lock()
	defer current.mutex.Unlock()
	found := false
	for _, wanted := range current.captureHeaders {
		for name, value := range headers {
			if strings.EqualFold(name, wanted) && value != "" && current.captured[wanted] != value {
				current.captured[wanted] = value
				found = true
			}
		}
	}
	if found {
		current.notify()
	}
}

func (current *session) received(message string) {
	var answer pageAnswer
	if json.Unmarshal([]byte(message), &answer) != nil || answer.Identifier == "" {
		return
	}
	current.mutex.Lock()
	waiting, found := current.pending[answer.Identifier]
	delete(current.pending, answer.Identifier)
	current.mutex.Unlock()
	if found {
		waiting <- answer
	}
}

func (current *session) windowClosed() {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.closed = true
	current.connected = false
	current.notify()
}

func (current *session) keepCookies() {
	current.mutex.Lock()
	opened := current.page
	current.mutex.Unlock()
	if opened != nil {
		opened.KeepCookies()
	}
}

func (current *session) isConnected() bool {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.connected && !current.closed
}

// waitForSignIn waits for the page to reach the ready address, showing the
// window when that takes long, then for the headers to capture.
func (current *session) waitForSignIn(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, signInTimeout)
	defer cancel()
	silent := time.NewTimer(silentSignInDelay)
	defer silent.Stop()
	shown := false
	settledFor := ""
	var settled <-chan time.Time
	for {
		current.mutex.Lock()
		connected, closed, changed, opened, location := current.connected, current.closed, current.changed, current.page, current.location
		current.mutex.Unlock()
		if closed {
			return failures.New(failures.KindDenied, "the sign-in window was closed")
		}
		if connected {
			opened.Hide()
			opened.KeepCookies()
			current.waitForCapturedHeaders(ctx)
			return nil
		}
		if location != settledFor && location != "" && !strings.HasPrefix(location, current.readyURL) {
			settledFor = location
			settled = time.After(settledPageDelay)
		}
		select {
		case <-changed:
		case <-settled:
			settled = nil
			if !shown {
				opened.Show()
				shown = true
			}
		case <-silent.C:
			if !shown {
				opened.Show()
				shown = true
			}
		case <-ctx.Done():
			return failures.New(failures.KindDenied, "the sign-in did not finish in time")
		}
	}
}

func (current *session) waitForCapturedHeaders(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, headerCaptureDelay)
	defer cancel()
	for {
		current.mutex.Lock()
		complete := len(current.captured) == len(current.captureHeaders)
		changed := current.changed
		current.mutex.Unlock()
		if complete {
			return
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return
		}
	}
}

func (current *session) close() {
	current.mutex.Lock()
	opened := current.page
	current.closed = true
	current.connected = false
	current.notify()
	current.mutex.Unlock()
	if opened != nil {
		opened.Close()
	}
}

func (current *session) fetch(ctx context.Context, request Request) (Response, error) {
	identifier, err := newIdentifier()
	if err != nil {
		return Response{}, err
	}
	headers := map[string]string{}
	answers := make(chan pageAnswer, 1)
	current.mutex.Lock()
	for name, value := range current.captured {
		headers[name] = value
	}
	current.pending[identifier] = answers
	opened := current.page
	current.mutex.Unlock()
	for name, value := range request.Headers {
		headers[name] = value
	}
	script, err := fetchScript(identifier, request, headers)
	if err != nil {
		return Response{}, err
	}
	opened.Evaluate(script)

	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	select {
	case answer := <-answers:
		return current.response(answer)
	case <-ctx.Done():
		current.mutex.Lock()
		delete(current.pending, identifier)
		current.mutex.Unlock()
		return Response{}, failures.New(failures.KindConflict, "the web application did not answer in time")
	}
}

func (current *session) response(answer pageAnswer) (Response, error) {
	if answer.Error != "" {
		return Response{}, fmt.Errorf("the request failed in the page: %s", answer.Error)
	}
	if len(answer.Body) > maximumResponseSize {
		return Response{}, failures.New(failures.KindInvalidInput, fmt.Sprintf("the response is larger than %d MiB", maximumResponseSize/1024/1024))
	}
	response := Response{Status: answer.Status, Headers: answer.Headers, Body: answer.Body}
	leftOrigin := answer.URL != "" && !strings.HasPrefix(answer.URL, current.origin+"/")
	if leftOrigin || answer.Status == 401 {
		response.SignedOut = true
		current.mutex.Lock()
		current.connected = false
		current.notify()
		current.mutex.Unlock()
	}
	return response, nil
}

// fetchScript runs the request in the page, with its cookies, and posts the
// answer back under its identifier.
func fetchScript(identifier string, request Request, headers map[string]string) (string, error) {
	method := strings.ToUpper(strings.TrimSpace(request.Method))
	if method == "" {
		method = "GET"
	}
	options := map[string]any{"method": method, "headers": headers, "credentials": "include", "redirect": "follow"}
	if request.Body != "" && method != "GET" && method != "HEAD" {
		options["body"] = request.Body
	}
	encodedOptions, err := json.Marshal(options)
	if err != nil {
		return "", err
	}
	encodedURL, _ := json.Marshal(request.URL)
	encodedIdentifier, _ := json.Marshal(identifier)
	return `(function () {
  var identifier = ` + string(encodedIdentifier) + `;
  var post = function (answer) {
    answer.overdriveRequest = identifier;
    window.chrome.webview.postMessage(JSON.stringify(answer));
  };
  fetch(` + string(encodedURL) + `, ` + string(encodedOptions) + `)
    .then(function (response) {
      return response.text().then(function (body) {
        var headers = {};
        response.headers.forEach(function (value, name) { headers[name] = value; });
        post({ status: response.status, headers: headers, body: body, url: response.url });
      });
    })
    .catch(function (error) { post({ error: String(error) }); });
})();`, nil
}

func newIdentifier() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// withoutQuery drops the query and fragment of an address, which may carry
// sign-in codes.
func withoutQuery(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host + parsed.Path
}
