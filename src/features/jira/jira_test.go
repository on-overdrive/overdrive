package jira

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type memoryStore struct {
	values map[string]string
}

func newMemoryStore() *memoryStore {
	return &memoryStore{values: map[string]string{}}
}

func (store *memoryStore) Get(key string) (string, bool, error) {
	value, found := store.values[key]
	return value, found, nil
}

func (store *memoryStore) Set(key string, value string) error {
	store.values[key] = value
	return nil
}

func (store *memoryStore) Delete(key string) error {
	delete(store.values, key)
	return nil
}

func newJiraServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		user, password, ok := request.BasicAuth()
		if !ok || user != "ada@example.com" || password != "secret" {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch request.URL.Path {
		case "/rest/api/2/myself":
			_, _ = writer.Write([]byte(`{"accountId":"ada-1","displayName":"Ada Lovelace"}`))
		case "/rest/api/2/issue/WEB-42":
			_, _ = writer.Write([]byte(`{"key":"WEB-42","fields":{"summary":"Fix the login redirect","description":"Safari loops on /login.",` +
				`"status":{"name":"In Progress","statusCategory":{"key":"indeterminate"}},"issuetype":{"name":"Bug"},"priority":{"name":"High"},` +
				`"assignee":{"accountId":"ada-1","displayName":"Ada Lovelace"},"labels":["safari"],` +
				`"parent":{"key":"WEB-7","fields":{"summary":"Sign-in","issuetype":{"name":"Epic"}}},` +
				`"comment":{"comments":[{"author":{"displayName":"Grace"},"body":"Only on Safari 18.","created":"2026-11-20T10:00:00.000+0000"}]}}}`))
		case "/rest/api/2/issue/WEB-44":
			_, _ = writer.Write([]byte(`{"key":"WEB-44","fields":{"summary":"Taken","assignee":{"accountId":"grace-1","displayName":"Grace"}}}`))
		case "/rest/api/3/search/jql":
			if request.URL.Query().Get("jql") != `text ~ "login redirect" ORDER BY updated DESC` {
				writer.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = writer.Write([]byte(`{"issues":[{"key":"WEB-42","fields":{"summary":"Fix the login redirect","status":{"name":"In Progress","statusCategory":{"key":"indeterminate"}},"issuetype":{"name":"Bug"}}}]}`))
		case "/rest/api/2/issue/WEB-43":
			_, _ = writer.Write([]byte(`{"key":"WEB-43","fields":{"summary":"Rich","description":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"First"}]},{"type":"paragraph","content":[{"type":"text","text":"Second"}]}]}}}`))
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func newConnectedService(t *testing.T, siteURL string, token string) *Service {
	t.Helper()
	service := NewService(newMemoryStore(), newMemoryStore())
	if err := service.Save(SaveRequest{SiteURL: siteURL + "/", Email: " ada@example.com ", Token: token}); err != nil {
		t.Fatal(err)
	}
	return service
}

func TestReadsAnIssueWithTheSavedCredentials(t *testing.T) {
	server := newJiraServer(t)
	service := newConnectedService(t, server.URL, "secret")

	account, err := service.TestConnection()
	if err != nil || account.DisplayName != "Ada Lovelace" {
		t.Fatalf("account = %+v, %v", account, err)
	}
	issue, err := service.Issue("web-42")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Key != "WEB-42" || issue.Summary != "Fix the login redirect" || issue.Description != "Safari loops on /login." ||
		issue.URL != server.URL+"/browse/WEB-42" || issue.Type != "Bug" || issue.Status != "In Progress" ||
		issue.StatusCategory != "indeterminate" || issue.Priority != "High" || issue.Assignee != "Ada Lovelace" ||
		len(issue.Labels) != 1 || len(issue.Comments) != 1 || issue.Comments[0].Author != "Grace" ||
		issue.Parent == nil || *issue.Parent != (IssueParent{Key: "WEB-7", Summary: "Sign-in", Type: "Epic"}) {
		t.Fatalf("issue = %+v", issue)
	}
	for _, part := range []string{"# WEB-42: Fix the login redirect", "- Status: In Progress", "## Description", "Safari loops on /login.", "**Grace**", "Only on Safari 18."} {
		if !strings.Contains(issue.Brief, part) {
			t.Fatalf("brief misses %q:\n%s", part, issue.Brief)
		}
	}
	rich, err := service.Issue("WEB-43")
	if err != nil || rich.Description != "First\n\nSecond" || rich.Parent != nil {
		t.Fatalf("description = %q, %v", rich.Description, err)
	}
}

func TestReportsWhyAnIssueCannotBeRead(t *testing.T) {
	server := newJiraServer(t)

	if _, err := NewService(newMemoryStore(), newMemoryStore()).Issue("WEB-42"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("without a connection: %v", err)
	}
	if _, err := newConnectedService(t, server.URL, "wrong").Issue("WEB-42"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("with a wrong token: %v", err)
	}
	if _, err := newConnectedService(t, server.URL, "secret").Issue("WEB-404"); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("with a missing issue: %v", err)
	}
	if _, err := newConnectedService(t, server.URL, "secret").Issue("not a key"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("with a bad key: %v", err)
	}
}

func TestSavingKeepsTheTokenAndDisconnectingForgetsIt(t *testing.T) {
	service := newConnectedService(t, "acme.atlassian.net", "secret")
	if err := service.Save(SaveRequest{SiteURL: "https://acme.atlassian.net/", Email: "ada@example.com"}); err != nil {
		t.Fatal(err)
	}
	configuration, _ := service.Configuration()
	if configuration != (Configuration{SiteURL: "https://acme.atlassian.net", Email: "ada@example.com", HasToken: true}) {
		t.Fatalf("configuration = %+v", configuration)
	}
	if err := service.Save(SaveRequest{SiteURL: "not a site"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("invalid site: %v", err)
	}
	if err := service.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if configuration, _ := service.Configuration(); configuration.Connected() || configuration.HasToken {
		t.Fatalf("still connected: %+v", configuration)
	}
}

func TestUsesABearerTokenWithoutAnEmail(t *testing.T) {
	credentials := credentials{token: "personal"}
	if got := credentials.authorization(); got != "Bearer personal" {
		t.Fatalf("authorization = %q", got)
	}
}

func TestSearchesIssuesOnCloudAndFallsBackOnServer(t *testing.T) {
	cloud := newJiraServer(t)
	results, err := newConnectedService(t, cloud.URL, "secret").SearchIssues("login: redirect!")
	if err != nil || len(results) != 1 || results[0].Key != "WEB-42" || results[0].Type != "Bug" || results[0].URL != cloud.URL+"/browse/WEB-42" {
		t.Fatalf("cloud results = %+v, %v", results, err)
	}

	// Jira Server has no version 3 search.
	var searchedJQL string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/rest/api/2/search" {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		searchedJQL = request.URL.Query().Get("jql")
		_, _ = writer.Write([]byte(`{"issues":[]}`))
	}))
	t.Cleanup(server.Close)
	if _, err := newConnectedService(t, server.URL, "secret").SearchIssues(""); err != nil {
		t.Fatal(err)
	}
	if searchedJQL != myOpenIssues {
		t.Fatalf("empty search = %q", searchedJQL)
	}
}

func TestListsTheIssuesReadyToStart(t *testing.T) {
	var searchedJQL string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		searchedJQL = request.URL.Query().Get("jql")
		_, _ = writer.Write([]byte(`{"issues":[{"key":"WEB-7","fields":{"summary":"Ready","priority":{"name":"High"},` +
			`"status":{"name":"To Do","statusCategory":{"key":"new"}}}}]}`))
	}))
	t.Cleanup(server.Close)
	results, err := newConnectedService(t, server.URL, "secret").ReadyIssues()
	if err != nil || len(results) != 1 || results[0].Key != "WEB-7" || results[0].Priority != "High" {
		t.Fatalf("ready issues = %+v, %v", results, err)
	}
	if searchedJQL != myReadyIssues {
		t.Fatalf("searched %q", searchedJQL)
	}
}

func TestSearchJQL(t *testing.T) {
	cases := map[string]string{
		"":                  myOpenIssues,
		"  web-7 ":          `key = "WEB-7"`,
		`fix "the" (login)`: `text ~ "fix the login" ORDER BY updated DESC`,
		"***":               myOpenIssues,
	}
	for query, want := range cases {
		if got := searchJQL(query); got != want {
			t.Errorf("searchJQL(%q) = %q, want %q", query, got, want)
		}
	}
}

func TestTellsWhetherAnIssueIsAssignedToTheAccount(t *testing.T) {
	service := newConnectedService(t, newJiraServer(t).URL, "secret")
	for _, expected := range []struct {
		key, assignee string
		mine          bool
	}{{"WEB-42", "Ada Lovelace", true}, {"WEB-43", "", false}, {"WEB-44", "Grace", false}} {
		issue, err := service.Issue(expected.key)
		if err != nil || issue.Assignee != expected.assignee || issue.AssignedToMe != expected.mine {
			t.Errorf("%s: assignee = %q, mine = %v, %v", expected.key, issue.Assignee, issue.AssignedToMe, err)
		}
	}
	// Jira Server has no account identifiers, and people may share a name.
	ada := user{Key: "JIRAUSER1", DisplayName: "Ada"}
	if !ada.is(user{Key: "JIRAUSER1"}) || ada.is(user{Key: "JIRAUSER2", DisplayName: "Ada"}) || (user{}).is(user{}) {
		t.Error("the key does not tell people of Jira Server apart")
	}
}
