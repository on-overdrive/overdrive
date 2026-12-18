package websessions

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// fakeBrowser opens fake pages the tests drive.
type fakeBrowser struct {
	mutex  sync.Mutex
	opened []*fakePage
}

func (*fakeBrowser) Supported() bool { return true }

func (browser *fakeBrowser) Open(options pageOptions) (page, error) {
	opened := &fakePage{options: options, answers: map[string]pageAnswer{}}
	browser.mutex.Lock()
	browser.opened = append(browser.opened, opened)
	browser.mutex.Unlock()
	return opened, nil
}

func (browser *fakeBrowser) last() *fakePage {
	browser.mutex.Lock()
	defer browser.mutex.Unlock()
	if len(browser.opened) == 0 {
		return nil
	}
	return browser.opened[len(browser.opened)-1]
}

type fakePage struct {
	options pageOptions
	mutex   sync.Mutex
	shown   bool
	kept    int
	closed  bool
	scripts []string
	// answers are given to the requests whose script names the address.
	answers map[string]pageAnswer
}

func (opened *fakePage) Show() {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	opened.shown = true
}

func (opened *fakePage) Hide() {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	opened.shown = false
}

func (opened *fakePage) KeepCookies() {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	opened.kept++
}

func (opened *fakePage) Close() {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	opened.closed = true
}

func (opened *fakePage) Evaluate(script string) {
	opened.mutex.Lock()
	opened.scripts = append(opened.scripts, script)
	var answer pageAnswer
	for address, candidate := range opened.answers {
		if strings.Contains(script, address) {
			answer = candidate
		}
	}
	opened.mutex.Unlock()
	start := strings.Index(script, `var identifier = "`) + len(`var identifier = "`)
	answer.Identifier = script[start : start+32]
	encoded, _ := json.Marshal(answer)
	go opened.options.Events.Message(string(encoded))
}

func waitForPage(t *testing.T, browser *fakeBrowser) *fakePage {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for browser.last() == nil {
		if time.Now().After(deadline) {
			t.Fatal("no window opened")
		}
		time.Sleep(5 * time.Millisecond)
	}
	return browser.last()
}

func connect(service *Service, request ConnectRequest) chan error {
	result := make(chan error, 1)
	go func() { result <- service.Connect(context.Background(), request) }()
	return result
}

func TestASessionConnectsOnTheReadyPageAndCapturesItsHeaders(t *testing.T) {
	browser := &fakeBrowser{}
	service := newService(browser)
	result := connect(service, ConnectRequest{
		URL: "https://erp.example.com/app/", ReadyURL: "https://erp.example.com/app/", CaptureHeaders: []string{"X-CSRF-Token"},
	})
	opened := waitForPage(t, browser)
	events := opened.options.Events

	events.Navigated("https://sso.example.com/login")
	if service.Status("https://erp.example.com").Connected {
		t.Fatal("the sign-on page is not the application")
	}
	events.Navigated("https://erp.example.com/app/home")
	events.Request("https://other.example.com/api", map[string]string{"X-CSRF-Token": "stolen"})
	events.Request("https://erp.example.com/rest/ping", map[string]string{"x-csrf-token": "secret"})
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if !service.Status("https://erp.example.com").Connected {
		t.Fatal("the session must be open")
	}

	opened.answers["/rest/entries"] = pageAnswer{Status: 200, Body: "[]", URL: "https://erp.example.com/rest/entries"}
	response, err := service.Fetch(context.Background(), Request{URL: "https://erp.example.com/rest/entries", Method: "post", Body: "{}"})
	if err != nil || response.Status != 200 || response.Body != "[]" || response.SignedOut {
		t.Fatalf("Fetch = %+v, %v", response, err)
	}
	script := opened.scripts[len(opened.scripts)-1]
	if !strings.Contains(script, `"X-CSRF-Token":"secret"`) || strings.Contains(script, "stolen") || !strings.Contains(script, `"method":"POST"`) {
		t.Fatalf("the request must carry the captured header of the origin alone: %s", script)
	}
}

func TestARequestSentAwayEndsTheSession(t *testing.T) {
	browser := &fakeBrowser{}
	service := newService(browser)
	result := connect(service, ConnectRequest{URL: "https://erp.example.com/app/"})
	opened := waitForPage(t, browser)
	opened.options.Events.Navigated("https://erp.example.com/app/")
	if err := <-result; err != nil {
		t.Fatal(err)
	}

	opened.answers["/rest/entries"] = pageAnswer{Status: 200, Body: "<html>", URL: "https://sso.example.com/login"}
	response, err := service.Fetch(context.Background(), Request{URL: "https://erp.example.com/rest/entries"})
	if err != nil || !response.SignedOut {
		t.Fatalf("Fetch = %+v, %v", response, err)
	}
	if service.Status("https://erp.example.com").Connected {
		t.Fatal("a session sent to the sign-on page is over")
	}
	if response, _ := service.Fetch(context.Background(), Request{URL: "https://erp.example.com/rest/entries"}); !response.SignedOut {
		t.Fatal("nothing goes through a closed session")
	}
}

func TestClosingTheSignInWindowCancelsTheConnection(t *testing.T) {
	browser := &fakeBrowser{}
	service := newService(browser)
	result := connect(service, ConnectRequest{URL: "https://erp.example.com/app/"})
	opened := waitForPage(t, browser)
	opened.options.Events.Navigated("https://sso.example.com/login")
	opened.options.Events.Closed()
	if err := <-result; !failures.Is(err, failures.KindDenied) {
		t.Fatalf("Connect = %v", err)
	}
	if service.Status("https://erp.example.com").Connected {
		t.Fatal("no session after a cancelled sign-in")
	}
}

func TestConnectRefusesAReadyPageOnAnotherOrigin(t *testing.T) {
	service := newService(&fakeBrowser{})
	err := service.Connect(context.Background(), ConnectRequest{URL: "https://erp.example.com/app/", ReadyURL: "https://evil.example.com/"})
	if !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("Connect = %v", err)
	}
	if _, err := OriginOf("http://erp.example.com/"); err == nil {
		t.Fatal("a session needs https away from this computer")
	}
}

func TestTheWindowShowsOnceTheSignInPageSettles(t *testing.T) {
	browser := &fakeBrowser{}
	service := newService(browser)
	result := connect(service, ConnectRequest{URL: "https://erp.example.com/app/", ReadyURL: "https://erp.example.com/app/"})
	opened := waitForPage(t, browser)

	opened.options.Events.Navigated("https://erp.example.com/login.html")
	deadline := time.Now().Add(3 * time.Second)
	for {
		opened.mutex.Lock()
		shown := opened.shown
		opened.mutex.Unlock()
		if shown {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the sign-on page must show without waiting")
		}
		time.Sleep(5 * time.Millisecond)
	}
	opened.options.Events.Navigated("https://erp.example.com/app/")
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if opened.shown {
		t.Fatal("the window hides once signed in")
	}
}
