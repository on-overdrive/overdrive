package linear

import (
	"encoding/json"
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

const validKey = "lin_api_secret"

func newLinearServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != validKey {
			writer.WriteHeader(http.StatusBadRequest)
			_, _ = writer.Write([]byte(`{"errors":[{"message":"Authentication required","extensions":{"code":"AUTHENTICATION_ERROR"}}]}`))
			return
		}
		var body graphQLRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Errorf("decoding the request: %v", err)
		}
		switch {
		case strings.HasPrefix(body.Query, "query Workspace"):
			_, _ = writer.Write([]byte(`{"data":{"viewer":{"name":"ada","displayName":"Ada Lovelace"},` +
				`"organization":{"name":"Acme","urlKey":"acme"},"teams":{"nodes":[{"key":"ENG"},{"key":"des"}]}}}`))
		case strings.HasPrefix(body.Query, "query Issue") && body.Variables["id"] == "ENG-42":
			_, _ = writer.Write([]byte(`{"data":{"issue":{"identifier":"ENG-42","title":"Fix the login redirect",` +
				`"url":"https://linear.app/acme/issue/ENG-42/fix-the-login-redirect","state":{"name":"In Progress","type":"started"},` +
				`"team":{"name":"Engineering"},"description":"Safari loops on /login.","priorityLabel":"High",` +
				`"assignee":{"name":"ada","displayName":"Ada Lovelace","isMe":true},"labels":{"nodes":[{"name":"safari"}]},` +
				`"comments":{"nodes":[{"body":"Second.","createdAt":"2026-11-21T10:00:00.000Z","user":{"name":"grace","displayName":"Grace"}},` +
				`{"body":"First.","createdAt":"2026-11-20T10:00:00.000Z","user":null}]}}}}`))
		case strings.HasPrefix(body.Query, "query Issue"):
			_, _ = writer.Write([]byte(`{"data":null,"errors":[{"message":"Entity not found: Issue","extensions":{"code":"INVALID_INPUT"}}]}`))
		case strings.HasPrefix(body.Query, "query AssignedIssues"):
			_, _ = writer.Write([]byte(`{"data":{"viewer":{"assignedIssues":{"nodes":[{"identifier":"ENG-7","title":"Mine",` +
				`"url":"https://linear.app/acme/issue/ENG-7","state":{"name":"Todo","type":"unstarted"},"team":{"name":"Engineering"}}]}}}}`))
		case strings.HasPrefix(body.Query, "query ReadyIssues"):
			_, _ = writer.Write([]byte(`{"data":{"viewer":{"assignedIssues":{"nodes":[` +
				`{"identifier":"ENG-1","title":"Someday","priority":0,"priorityLabel":"No priority"},` +
				`{"identifier":"ENG-2","title":"Low","priority":4,"priorityLabel":"Low"},` +
				`{"identifier":"ENG-3","title":"Now","priority":1,"priorityLabel":"Urgent"}]}}}}`))
		case strings.HasPrefix(body.Query, "query SearchIssues") && body.Variables["term"] == "login redirect":
			_, _ = writer.Write([]byte(`{"data":{"searchIssues":{"nodes":[{"identifier":"ENG-42","title":"Fix the login redirect",` +
				`"url":"https://linear.app/acme/issue/ENG-42","state":{"name":"Done","type":"completed"},"team":{"name":"Engineering"}}]}}}`))
		default:
			t.Errorf("unexpected query %q", body.Query)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func connectedService(t *testing.T) *Service {
	t.Helper()
	service := NewService(newMemoryStore(), newMemoryStore(), newLinearServer(t).URL)
	if err := service.Save(SaveRequest{APIKey: " " + validKey + " "}); err != nil {
		t.Fatal(err)
	}
	return service
}

func TestSaveChecksTheKeyAndRemembersTheWorkspace(t *testing.T) {
	service := connectedService(t)
	configuration, err := service.Configuration()
	if err != nil {
		t.Fatal(err)
	}
	if !configuration.Connected() || configuration.Organization != "Acme" || configuration.OrganizationKey != "acme" ||
		strings.Join(configuration.TeamKeys, ",") != "ENG,DES" {
		t.Fatalf("configuration = %+v", configuration)
	}
	if !service.Handles("eng-42") || !service.Handles("DES-1") || service.Handles("WEB-42") {
		t.Fatal("the team keys do not decide which issues Linear holds")
	}
	account, err := service.TestConnection()
	if err != nil || account.DisplayName != "Ada Lovelace" || account.Organization != "Acme" {
		t.Fatalf("account = %+v, %v", account, err)
	}

	if err := service.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if configuration, _ := service.Configuration(); configuration.Connected() || len(configuration.TeamKeys) != 0 {
		t.Fatalf("configuration after disconnecting = %+v", configuration)
	}
}

func TestSaveRefusesAWrongKey(t *testing.T) {
	service := NewService(newMemoryStore(), newMemoryStore(), newLinearServer(t).URL)
	err := service.Save(SaveRequest{APIKey: "lin_api_wrong"})
	if !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("err = %v, want an invalid input", err)
	}
	if configuration, _ := service.Configuration(); configuration.Connected() {
		t.Fatal("a refused key was saved")
	}
}

func TestIssueReadsAnIssueAndBriefsTheAgent(t *testing.T) {
	service := connectedService(t)
	issue, err := service.Issue(" eng-42 ")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Summary != "Fix the login redirect" || issue.StatusCategory != "indeterminate" || issue.Type != "Engineering" ||
		issue.Priority != "High" || issue.Assignee != "Ada Lovelace" || !issue.AssignedToMe || len(issue.Labels) != 1 {
		t.Fatalf("issue = %+v", issue)
	}
	if len(issue.Comments) != 2 || issue.Comments[0].Body != "First." || issue.Comments[1].Author != "Grace" {
		t.Fatalf("comments = %+v", issue.Comments)
	}
	for _, expected := range []string{"# ENG-42: Fix the login redirect", "- Status: In Progress", "## Description", "Safari loops", "**Grace**"} {
		if !strings.Contains(issue.Brief, expected) {
			t.Errorf("the brief lacks %q:\n%s", expected, issue.Brief)
		}
	}

	if _, err := service.Issue("ENG-404"); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("a missing issue gave %v", err)
	}
	if _, err := service.Issue("not a key"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("a malformed key gave %v", err)
	}
}

func TestSearchIssues(t *testing.T) {
	service := connectedService(t)
	cases := map[string]struct {
		query string
		want  string
	}{
		"the open issues of the user for nothing typed": {query: "", want: "ENG-7"},
		"an issue by its identifier":                    {query: "eng-42", want: "ENG-42"},
		"issues matching words":                         {query: "login redirect", want: "ENG-42"},
		"nothing for an unknown identifier":             {query: "ENG-404", want: ""},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			results, err := service.SearchIssues(testCase.query)
			if err != nil {
				t.Fatal(err)
			}
			keys := []string{}
			for _, result := range results {
				keys = append(keys, result.Key)
			}
			if strings.Join(keys, ",") != testCase.want {
				t.Fatalf("found %v, want %q", keys, testCase.want)
			}
		})
	}
}

func TestReadyIssuesPutTheMostUrgentFirst(t *testing.T) {
	results, err := connectedService(t).ReadyIssues()
	if err != nil {
		t.Fatal(err)
	}
	found := []string{}
	for _, result := range results {
		found = append(found, result.Key+" "+result.Priority)
	}
	if strings.Join(found, ",") != "ENG-3 Urgent,ENG-2 Low,ENG-1 " {
		t.Fatalf("ready issues = %q", found)
	}
}

func TestStatusCategoryOf(t *testing.T) {
	cases := map[string]string{"triage": "new", "backlog": "new", "unstarted": "new", "started": "indeterminate", "completed": "done", "canceled": "done"}
	for stateType, want := range cases {
		if got := statusCategoryOf(stateType); got != want {
			t.Errorf("statusCategoryOf(%q) = %q, want %q", stateType, got, want)
		}
	}
}

func TestRequestsWithoutAKeyAskToConnect(t *testing.T) {
	service := NewService(newMemoryStore(), newMemoryStore(), "http://127.0.0.1:1")
	if _, err := service.SearchIssues(""); err == nil || !strings.Contains(err.Error(), "connect Linear") {
		t.Fatalf("err = %v", err)
	}
}
