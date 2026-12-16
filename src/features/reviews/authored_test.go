package reviews

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// newAuthoredServer answers as GitHub, GitLab and Gitea at once, with one
// merged pull request then one open; GitHub gives them on two pages.
func newAuthoredServer(t *testing.T) *httptest.Server {
	t.Helper()
	merged := object{"createdAt": "2026-12-01T10:00:00Z", "mergedAt": "2026-12-02T10:00:00Z"}
	open := object{"createdAt": "2026-12-03T10:00:00Z", "mergedAt": nil}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/user") {
			writeJSON(writer, object{"login": "ada", "username": "ada"})
			return
		}
		if request.URL.Path == "/api/v1/repos/issues/search" {
			query := request.URL.Query()
			if query.Get("state") != "all" || query.Get("created") != "true" || query.Get("since") != "2026-12-01T00:00:00Z" {
				t.Errorf("Gitea query = %v", query)
			}
			writeJSON(writer, []object{
				{"created_at": "2026-12-01T10:00:00Z", "pull_request": object{"merged_at": "2026-12-02T10:00:00Z"}},
				{"created_at": "2026-12-03T10:00:00Z", "pull_request": object{"merged_at": nil}},
			})
			return
		}
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Errorf("%s: %v", request.URL.Path, err)
		}
		if strings.Contains(body.Query, "currentUser") {
			if body.Variables["since"] != "2026-12-01T00:00:00Z" {
				t.Errorf("GitLab variables = %v", body.Variables)
			}
			page := object{"pageInfo": object{"hasNextPage": false}, "nodes": []any{merged, nil, open}}
			writeJSON(writer, object{"data": object{"currentUser": object{"authoredMergeRequests": page}}})
			return
		}
		if search, _ := body.Variables["search"].(string); !strings.Contains(search, "author:@me") || !strings.Contains(search, "updated:>=2026-12-01T00:00:00Z") {
			t.Errorf("GitHub search = %q", search)
		}
		page := object{"pageInfo": object{"hasNextPage": true, "endCursor": "next"}, "nodes": []any{merged}}
		if body.Variables["cursor"] == "next" {
			page = object{"pageInfo": object{"hasNextPage": false}, "nodes": []any{open}}
		}
		writeJSON(writer, object{"data": object{"search": page}})
	}))
	t.Cleanup(server.Close)
	return server
}

func TestReadAuthored(t *testing.T) {
	server := newAuthoredServer(t)
	connections := map[string]func(settings *memoryStore, secrets *memoryStore){
		ProviderGitHub: func(settings *memoryStore, secrets *memoryStore) {
			settings.values[gitHubEnterpriseKey], secrets.values[accountTokenName(ProviderGitHub)] = server.URL, "secret"
		},
		ProviderGitLab: func(settings *memoryStore, secrets *memoryStore) {
			settings.values[gitLabSiteKey], secrets.values[accountTokenName(ProviderGitLab)] = server.URL, "secret"
		},
		ProviderGitea: func(settings *memoryStore, secrets *memoryStore) {
			settings.values[giteaSiteKey], secrets.values[accountTokenName(ProviderGitea)] = server.URL, "secret"
		},
	}
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for provider, connect := range connections {
		t.Run(provider, func(t *testing.T) {
			settings, secrets := newMemoryStore(), newMemoryStore()
			connect(settings, secrets)
			service := newTestService(settings, secrets, projects{}, eventbus.New())
			readings := ReadAuthored(service, func(forge string) time.Time {
				if !strings.HasPrefix(forge, provider+":") {
					t.Errorf("forge = %q", forge)
				}
				return since
			})
			if len(readings) != 1 || readings[0].Err != nil || len(readings[0].PullRequests) != 2 {
				t.Fatalf("readings = %+v", readings)
			}
			first, second := readings[0].PullRequests[0], readings[0].PullRequests[1]
			if !first.MergedAt.Equal(since.Add(34*time.Hour)) || !second.MergedAt.IsZero() || !second.CreatedAt.Equal(since.Add(58*time.Hour)) {
				t.Errorf("pull requests = %+v", readings[0].PullRequests)
			}
		})
	}
}
