package reviews

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

func TestReadsWhatAPullRequestAsksOnGitHub(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/v3/user":
			writeJSON(writer, map[string]any{"login": "ada"})
		case "/api/v3/repos/acme/api/pulls":
			writeJSON(writer, []map[string]any{{"number": 7, "title": "Pagination", "state": "open", "html_url": "u7", "base": map[string]any{"ref": "main"}}})
		case "/api/v3/repos/acme/api/pulls/7":
			writeJSON(writer, map[string]any{"mergeable": false, "head": map[string]any{"sha": "abc123"}})
		case "/api/v3/repos/acme/api/commits/abc123/check-runs":
			writeJSON(writer, map[string]any{"check_runs": []map[string]any{
				{"name": "build", "status": "completed", "conclusion": "success"},
				{"name": "lint", "status": "completed", "conclusion": "failure", "html_url": "https://ci/lint"},
			}})
		case "/api/v3/repos/acme/api/commits/abc123/status":
			writeJSON(writer, map[string]any{"statuses": []any{}})
		case "/api/v3/repos/acme/api/issues/7/comments":
			writeJSON(writer, []map[string]any{
				{"id": 1, "body": "my own note", "created_at": "2026-12-01T10:00:00Z", "user": map[string]any{"login": "ada"}},
				{"id": 2, "body": "Please add a test", "created_at": "2026-12-01T11:00:00Z", "user": map[string]any{"login": "grace"}},
			})
		case "/api/v3/repos/acme/api/pulls/7/comments":
			writeJSON(writer, []map[string]any{
				{"id": 3, "body": "Rename this", "path": "main.go", "line": 12, "created_at": "2026-12-01T09:00:00Z", "user": map[string]any{"login": "claude[bot]"}},
			})
		case "/api/v3/repos/acme/api/pulls/7/reviews":
			writeJSON(writer, []map[string]any{
				{"id": 4, "body": "", "state": "COMMENTED", "submitted_at": "2026-12-01T09:00:00Z", "user": map[string]any{"login": "claude[bot]"}},
				{"id": 5, "body": "Looks good", "state": "APPROVED", "submitted_at": "2026-12-01T12:00:00Z", "user": map[string]any{"login": "grace"}},
			})
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	if _, err := service.SaveAccount(AccountRequest{Provider: ProviderGitHub, SiteURL: server.URL, Token: "secret"}); err != nil {
		t.Fatal(err)
	}

	activity, err := ReadActivity(service, "", newWorkspace(t, server.URL), "feature")
	if err != nil {
		t.Fatal(err)
	}
	if activity.PullRequest == nil || activity.PullRequest.Number != 7 || activity.HeadSHA != "abc123" || !activity.HasConflicts {
		t.Fatalf("activity = %+v", activity)
	}
	if activity.Checks != BuildFailing || len(activity.FailingChecks) != 1 || activity.FailingChecks[0] != (FailingCheck{Name: "lint", URL: "https://ci/lint"}) {
		t.Fatalf("checks = %s %+v", activity.Checks, activity.FailingChecks)
	}
	// The account's own comment, the empty review and the approval say
	// nothing to do; the rest comes oldest first.
	if len(activity.Feedback) != 2 || activity.Feedback[0].ID != "code:3" || activity.Feedback[0].Path != "main.go" || activity.Feedback[1].ID != "comment:2" {
		t.Fatalf("feedback = %+v", activity.Feedback)
	}
}

func TestReadsWhatAPullRequestAsksOnGitea(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/v1/user":
			writeJSON(writer, map[string]any{"login": "ada"})
		case "/api/v1/repos/acme/api/pulls":
			writeJSON(writer, []map[string]any{{"number": 2, "title": "Pagination", "state": "open", "html_url": "u2", "head": map[string]any{"ref": "feature"}, "base": map[string]any{"ref": "main"}}})
		case "/api/v1/repos/acme/api/pulls/2":
			writeJSON(writer, map[string]any{"mergeable": true, "head": map[string]any{"sha": "def456"}})
		case "/api/v1/repos/acme/api/commits/def456/status":
			writeJSON(writer, map[string]any{"state": "failure", "statuses": []map[string]any{
				{"status": "success", "context": "build"},
				{"status": "failure", "context": "test", "target_url": "https://ci/test"},
			}})
		case "/api/v1/repos/acme/api/issues/2/comments":
			writeJSON(writer, []any{})
		case "/api/v1/repos/acme/api/pulls/2/reviews":
			writeJSON(writer, []map[string]any{
				{"id": 9, "body": "A few things", "state": "REQUEST_CHANGES", "submitted_at": "2026-12-01T10:00:00Z", "user": map[string]any{"login": "grace"}},
			})
		case "/api/v1/repos/acme/api/pulls/2/reviews/9/comments":
			writeJSON(writer, []map[string]any{
				{"id": 10, "body": "Handle the error", "path": "api.go", "position": 4, "created_at": "2026-12-01T10:00:00Z", "user": map[string]any{"login": "grace"}},
				{"id": 11, "body": "Already fixed", "path": "api.go", "created_at": "2026-12-01T10:00:00Z", "user": map[string]any{"login": "grace"}, "resolver": map[string]any{"login": "ada"}},
			})
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	if _, err := service.SaveAccount(AccountRequest{Provider: ProviderGitea, SiteURL: server.URL, Token: "secret"}); err != nil {
		t.Fatal(err)
	}

	activity, err := ReadActivity(service, "", newWorkspace(t, server.URL), "feature")
	if err != nil {
		t.Fatal(err)
	}
	if activity.PullRequest == nil || activity.HeadSHA != "def456" || activity.HasConflicts {
		t.Fatalf("activity = %+v", activity)
	}
	if activity.Checks != BuildFailing || len(activity.FailingChecks) != 1 || activity.FailingChecks[0].URL != "https://ci/test" {
		t.Fatalf("checks = %s %+v", activity.Checks, activity.FailingChecks)
	}
	// The resolved comment on the code is left out.
	if len(activity.Feedback) != 2 || activity.Feedback[0].ID != "review:9" || activity.Feedback[1].ID != "code:10" || activity.Feedback[1].Line != 4 {
		t.Fatalf("feedback = %+v", activity.Feedback)
	}
}
