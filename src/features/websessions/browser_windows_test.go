//go:build windows

package websessions

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// An application whose sign-in sets an HttpOnly cookie, and whose page sends
// a CSRF token with its requests, as the ones behind a sign-on page do.
func signInApplication() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/login", func(writer http.ResponseWriter, request *http.Request) {
		http.SetCookie(writer, &http.Cookie{Name: "session", Value: "cookie-1", Path: "/", HttpOnly: true})
		http.Redirect(writer, request, "/app/", http.StatusFound)
	})
	mux.HandleFunc("/app/", func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(writer, `<!doctype html><script>fetch('/rest/ping', { headers: { 'X-CSRF-Token': 'token-1' } });</script>`)
	})
	mux.HandleFunc("/rest/ping", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/rest/echo", func(writer http.ResponseWriter, request *http.Request) {
		cookie, _ := request.Cookie("session")
		body, _ := io.ReadAll(request.Body)
		value := ""
		if cookie != nil {
			value = cookie.Value
		}
		_ = json.NewEncoder(writer).Encode(map[string]string{
			"cookie": value, "token": request.Header.Get("X-CSRF-Token"), "method": request.Method, "body": string(body),
		})
	})
	return httptest.NewServer(mux)
}

func TestAWebView2WindowKeepsTheSessionAndSendsRequestsThroughIt(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a WebView2 window")
	}
	server := signInApplication()
	defer server.Close()
	// WebView2 may hold its files a while after closing: not a test failure.
	dataDirectory, err := os.MkdirTemp("", "overdrive-web-sessions-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dataDirectory) }()
	service := NewService(dataDirectory)
	defer service.Shutdown()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err = service.Connect(ctx, ConnectRequest{
		Title: "Test", URL: server.URL + "/login", ReadyURL: server.URL + "/app/", CaptureHeaders: []string{"X-CSRF-Token"},
	})
	if err != nil {
		t.Fatal(err)
	}

	response, err := service.Fetch(ctx, Request{URL: server.URL + "/rest/echo", Method: "POST", Body: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	var echoed map[string]string
	if err := json.Unmarshal([]byte(response.Body), &echoed); err != nil || response.Status != 200 {
		t.Fatalf("response = %+v, %v", response, err)
	}
	if echoed["cookie"] != "cookie-1" || echoed["token"] != "token-1" || echoed["method"] != "POST" || echoed["body"] != "hello" {
		t.Fatalf("the request must go with the session and the captured token: %v", echoed)
	}

	origin, _ := OriginOf(server.URL)
	service.Disconnect(origin)
	if service.Status(origin).Connected {
		t.Fatal("a closed window holds no session")
	}
}

func TestTheSessionCookiesOutliveTheWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens WebView2 windows")
	}
	server := signInApplication()
	defer server.Close()
	dataDirectory, err := os.MkdirTemp("", "overdrive-web-sessions-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dataDirectory) }()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	echo := func(service *Service) string {
		t.Helper()
		response, err := service.Fetch(ctx, Request{URL: server.URL + "/rest/echo", Method: "POST"})
		var echoed map[string]string
		if err != nil || json.Unmarshal([]byte(response.Body), &echoed) != nil {
			t.Fatalf("response = %+v, %v", response, err)
		}
		return echoed["cookie"]
	}

	first := NewService(dataDirectory)
	if err := first.Connect(ctx, ConnectRequest{Title: "Test", URL: server.URL + "/login", ReadyURL: server.URL + "/app/"}); err != nil {
		t.Fatal(err)
	}
	if cookie := echo(first); cookie != "cookie-1" {
		t.Fatalf("cookie = %q", cookie)
	}
	time.Sleep(time.Second)
	first.Shutdown()
	// The browser process ends a while after its window.
	time.Sleep(3 * time.Second)

	second := NewService(dataDirectory)
	defer second.Shutdown()
	if err := second.Connect(ctx, ConnectRequest{Title: "Test", URL: server.URL + "/app/", ReadyURL: server.URL + "/app/"}); err != nil {
		t.Fatal(err)
	}
	if cookie := echo(second); cookie != "cookie-1" {
		t.Fatalf("the session cookie must outlive the window, got %q", cookie)
	}
}
