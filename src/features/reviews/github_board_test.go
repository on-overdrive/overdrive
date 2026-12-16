package reviews

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// gitHubNode is a pull request as the GraphQL search answers it.
func gitHubNode(number int, author string, fields map[string]any) map[string]any {
	node := map[string]any{
		"number": number, "title": "Change", "url": "https://github.acme.com/acme/api/pull/" + string(rune('0'+number)),
		"isDraft": false, "createdAt": "2026-11-01T10:00:00Z", "updatedAt": "2026-11-0" + string(rune('0'+number)) + "T10:00:00Z",
		"author":      map[string]string{"login": author},
		"repository":  map[string]any{"name": "api", "url": "https://github.acme.com/acme/api", "owner": map[string]string{"login": "acme"}},
		"headRefName": "feature", "baseRefName": "main", "headRefOid": "head",
		"mergeable": "MERGEABLE", "additions": 10, "deletions": 2, "changedFiles": 3,
		"reviewRequests": map[string]any{"nodes": []any{}},
		"reviews":        map[string]any{"nodes": []any{}},
		"comments":       map[string]any{"totalCount": 0, "nodes": []any{}},
		"commits":        map[string]any{"nodes": []any{}},
	}
	for key, value := range fields {
		node[key] = value
	}
	return node
}

func searchAnswer(nodes ...any) map[string]any {
	return map[string]any{"data": map[string]any{"search": map[string]any{
		"pageInfo": map[string]any{"hasNextPage": false, "endCursor": ""},
		"nodes":    nodes,
	}}}
}

func gitHubCommit(rollupState string, contexts ...any) map[string]any {
	return map[string]any{"nodes": []any{map[string]any{"commit": map[string]any{"statusCheckRollup": map[string]any{
		"state": rollupState, "contexts": map[string]any{"nodes": contexts},
	}}}}}
}

// newGitHubBoardServer answers the GraphQL searches of the board on an
// Enterprise server, each search by its qualifier.
func newGitHubBoardServer(t *testing.T, answers map[string]any) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/v3/user":
			writeJSON(writer, map[string]string{"login": "me"})
		case "/api/graphql":
			var body struct {
				Variables struct {
					Search string `json:"search"`
				} `json:"variables"`
			}
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Errorf("GraphQL body: %v", err)
			}
			for qualifier, answer := range answers {
				if strings.HasSuffix(body.Variables.Search, qualifier) {
					writeJSON(writer, answer)
					return
				}
			}
			writeJSON(writer, searchAnswer())
		default:
			http.NotFound(writer, request)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func gitHubBoardService(serverURL string) *Service {
	settings, secrets := newMemoryStore(), newMemoryStore()
	settings.values[gitHubEnterpriseKey] = serverURL
	secrets.values[accountTokenName(ProviderGitHub)] = "secret"
	return newTestService(settings, secrets, projects{}, eventbus.New())
}

func TestGitHubBoardSortsThePullRequestsOfTheAccount(t *testing.T) {
	mine := gitHubNode(1, "me", map[string]any{
		"mergeable": "CONFLICTING",
		"reviews": map[string]any{"nodes": []any{
			map[string]any{"author": map[string]string{"login": "alice"}, "state": "CHANGES_REQUESTED", "body": "", "submittedAt": "2026-11-03T10:00:00Z", "commit": map[string]string{"oid": "older"}},
		}},
		"commits": gitHubCommit("FAILURE",
			map[string]any{"__typename": "CheckRun", "name": "lint", "status": "COMPLETED", "conclusion": "FAILURE", "detailsUrl": "https://ci/lint"},
			map[string]any{"__typename": "CheckRun", "name": "test", "status": "COMPLETED", "conclusion": "SUCCESS"},
		),
	})
	toReview := gitHubNode(2, "alice", map[string]any{
		"reviewRequests": map[string]any{"nodes": []any{map[string]any{"requestedReviewer": map[string]string{"login": "me"}}}},
		"comments": map[string]any{"totalCount": 1, "nodes": []any{
			map[string]any{"author": map[string]string{"login": "claude-bot"}, "body": "Looks fine", "createdAt": "2026-11-02T11:00:00Z"},
		}},
	})
	server := newGitHubBoardServer(t, map[string]any{
		"author:@me":           searchAnswer(mine),
		"review-requested:@me": searchAnswer(toReview, mine),
		"assignee:@me":         searchAnswer(toReview),
	})

	board, err := gitHubBoardService(server.URL).Board()
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Problems) != 0 || len(board.Authored) != 1 || len(board.ToReview) != 1 {
		t.Fatalf("board = %+v", board)
	}
	if want := (BoardAccount{Provider: ProviderGitHub, Host: "127.0.0.1", Login: "me"}); len(board.Accounts) != 1 || board.Accounts[0] != want {
		t.Errorf("accounts = %+v", board.Accounts)
	}

	authored := board.Authored[0]
	if authored.Repository.Provider != ProviderGitHub || authored.Decision != DecisionChangesRequested || !authored.HasConflicts {
		t.Errorf("authored pull request = %+v", authored)
	}
	if !authored.Reviewers[0].Outdated {
		t.Error("a review of an older commit is not outdated")
	}
	if authored.Checks != BuildFailing || authored.ChecksSummary != "1 of 2 checks passed" || authored.ChecksURL != "https://ci/lint" || !slices.Equal(authored.FailingChecks, []string{"lint"}) {
		t.Errorf("checks = %s %q %q %v", authored.Checks, authored.ChecksSummary, authored.ChecksURL, authored.FailingChecks)
	}

	reviewed := board.ToReview[0]
	if reviewed.Number != 2 || reviewed.MyReview != ReviewerNone || reviewed.Decision != DecisionWaiting || !reviewed.ReviewedByClaude {
		t.Errorf("pull request to review = %+v", reviewed)
	}
	if reviewed.Checks != BuildNone || reviewed.LatestFeedback == nil || reviewed.LatestFeedback.Author != "claude-bot" {
		t.Errorf("pull request to review = %+v", reviewed)
	}
}

func TestGitHubBoardKeepsWhatAPartialAnswerGives(t *testing.T) {
	partial := searchAnswer(gitHubNode(3, "alice", nil), nil)
	partial["errors"] = []any{map[string]string{"message": "Resource protected by organization SAML enforcement."}}
	server := newGitHubBoardServer(t, map[string]any{"review-requested:@me": partial})

	board, err := gitHubBoardService(server.URL).Board()
	if err != nil {
		t.Fatal(err)
	}
	if len(board.ToReview) != 1 || len(board.Problems) != 1 || !strings.Contains(board.Problems[0], "SAML") {
		t.Errorf("board = %+v", board)
	}
}

func TestBoardShowsAForgeWhenTheOtherCannotBeRead(t *testing.T) {
	server := newGitHubBoardServer(t, map[string]any{"review-requested:@me": searchAnswer(gitHubNode(4, "alice", nil))})
	service := gitHubBoardService(server.URL)
	if err := service.store.settings.Set(giteaSiteKey, "http://127.0.0.1:1"); err != nil {
		t.Fatal(err)
	}
	if err := service.store.secrets.Set(accountTokenName(ProviderGitea), "secret"); err != nil {
		t.Fatal(err)
	}

	board, err := service.Board()
	if err != nil {
		t.Fatal(err)
	}
	if len(board.ToReview) != 1 || len(board.Accounts) != 1 || len(board.Problems) != 1 || !strings.Contains(board.Problems[0], "Gitea") {
		t.Errorf("board = %+v", board)
	}
}

func TestBoardNeedsAForge(t *testing.T) {
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	if _, err := service.Board(); err == nil || !strings.Contains(err.Error(), "connect GitHub, GitLab or Gitea") {
		t.Errorf("a board without a forge was read: %v", err)
	}
}

func TestGitHubChecks(t *testing.T) {
	checkRun := func(name string, status string, conclusion string) map[string]any {
		return map[string]any{"__typename": "CheckRun", "name": name, "status": status, "conclusion": conclusion}
	}
	cases := []struct {
		name    string
		commits map[string]any
		state   string
		summary string
	}{
		{name: "no commit", commits: map[string]any{"nodes": []any{}}, state: BuildNone},
		{name: "all passed", commits: gitHubCommit("SUCCESS", checkRun("test", "COMPLETED", "SUCCESS"), checkRun("docs", "COMPLETED", "SKIPPED")), state: BuildPassing, summary: "2 of 2 checks passed"},
		{name: "a job still running", commits: gitHubCommit("PENDING", checkRun("test", "IN_PROGRESS", ""), checkRun("lint", "COMPLETED", "SUCCESS")), state: BuildRunning, summary: "1 of 2 checks passed"},
		{name: "a status still expected", commits: gitHubCommit("PENDING", map[string]any{"__typename": "StatusContext", "context": "jenkins", "state": "EXPECTED"}), state: BuildPending, summary: "0 of 1 checks passed"},
		{name: "a failure past the checks read", commits: gitHubCommit("FAILURE", checkRun("test", "COMPLETED", "SUCCESS")), state: BuildFailing, summary: "1 of 1 checks passed"},
		{name: "only the rollup", commits: gitHubCommit("SUCCESS"), state: BuildPassing},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			encoded, _ := json.Marshal(gitHubNode(1, "me", map[string]any{"commits": testCase.commits}))
			var node gitHubBoardNode
			if err := json.Unmarshal(encoded, &node); err != nil {
				t.Fatal(err)
			}
			checks := node.checks()
			if checks.state != testCase.state || checks.summary != testCase.summary {
				t.Errorf("checks = %s %q; want %s %q", checks.state, checks.summary, testCase.state, testCase.summary)
			}
		})
	}
}

func TestBoardSettingsFallBackOnTheGiteaKeys(t *testing.T) {
	settings := newMemoryStore()
	settings.values[legacyBoardEnabledKey] = "false"
	settings.values[legacyBoardIntervalKey] = "10"
	service := newTestService(settings, newMemoryStore(), projects{}, eventbus.New())
	if watch := service.BoardSettings(); watch.Enabled || watch.IntervalMinutes != 10 || !watch.Notify {
		t.Errorf("settings from the Gitea keys = %+v", watch)
	}
	if err := service.SetBoardSettings(BoardSettings{Enabled: true, IntervalMinutes: 5, Notify: true}); err != nil {
		t.Fatal(err)
	}
	if watch := service.BoardSettings(); !watch.Enabled || watch.IntervalMinutes != 5 {
		t.Errorf("saved settings = %+v", watch)
	}
}
