package reviews

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// object is a JSON object of a fake answer.
type object = map[string]any

func nodes(values ...object) object {
	if values == nil {
		values = []object{}
	}
	return object{"nodes": values}
}

func gitLabSystemNote(login string, body string, createdAt string) object {
	return object{"id": "gid://gitlab/Note/1", "system": true, "body": body, "createdAt": createdAt, "author": object{"username": login}}
}

func gitLabSummary(number string, title string, state string, draft bool, sourceProject int) object {
	return object{
		"iid": number, "title": title, "state": state, "draft": draft, "webUrl": "https://gitlab.test/mr/" + number,
		"sourceBranch": "feature", "targetBranch": "main", "sourceProjectId": sourceProject, "projectId": 1,
		"author": object{"username": "ada"},
	}
}

// gitLabReviewed is an open merge request approved by grace, before the
// latest push, and by linus after it.
func gitLabReviewed() object {
	request := gitLabSummary("7", "Pagination", "opened", false, 1)
	request["createdAt"], request["updatedAt"] = "2026-12-01T08:00:00Z", "2026-12-02T08:00:00Z"
	request["diffHeadSha"], request["conflicts"], request["userNotesCount"] = "head", true, 2
	request["project"] = object{"fullPath": "acme/team/api", "webUrl": "https://gitlab.test/acme/team/api"}
	request["diffStatsSummary"] = object{"additions": 10, "deletions": 2, "fileCount": 3}
	request["approvedBy"] = nodes(object{"username": "grace"}, object{"username": "linus"})
	request["reviewers"] = nodes(
		object{"username": "grace", "mergeRequestInteraction": object{"reviewState": "APPROVED"}},
		object{"username": "margaret", "mergeRequestInteraction": object{"reviewState": "REQUESTED_CHANGES"}},
		object{"username": "barbara", "mergeRequestInteraction": object{"reviewState": "UNREVIEWED"}},
	)
	request["headPipeline"] = object{"status": "FAILED", "sha": "head", "path": "/acme/team/api/-/pipelines/5", "jobs": nodes(
		object{"name": "build", "status": "SUCCESS", "webPath": "/jobs/1"},
		object{"name": "test", "status": "FAILED", "webPath": "/jobs/2"},
		object{"name": "audit", "status": "FAILED", "allowFailure": true, "webPath": "/jobs/3"},
		object{"name": "deploy", "status": "MANUAL", "webPath": "/jobs/4"},
	)}
	request["notes"] = nodes(
		gitLabSystemNote("grace", "approved this merge request", "2026-12-01T09:00:00Z"),
		gitLabSystemNote("ada", "added 2 commits\n\n<ul><li>abc</li></ul>", "2026-12-01T10:00:00Z"),
		gitLabSystemNote("linus", "approved this merge request", "2026-12-01T11:00:00Z"),
		gitLabSystemNote("margaret", "requested changes", "2026-12-01T12:00:00Z"),
		object{"id": "gid://gitlab/DiffNote/21", "body": "Rename this", "createdAt": "2026-12-01T12:30:00Z", "url": "u21", "author": object{"username": "margaret"}, "position": object{"newPath": "main.go", "oldPath": "main.go", "newLine": 12}},
		object{"id": "gid://gitlab/DiffNote/22", "body": "Done already", "resolved": true, "createdAt": "2026-12-01T12:31:00Z", "author": object{"username": "margaret"}},
		object{"id": "gid://gitlab/Note/23", "body": "my own note", "createdAt": "2026-12-01T12:32:00Z", "author": object{"username": "ada"}},
	)
	return request
}

// fakeGitLab answers the queries about one project with the given merge
// request, and keeps the bodies sent to the REST API.
type fakeGitLab struct {
	summaries      []object
	branchPipeline []object
	reviewed       object
	older          object
	mergeMethod    string
	parents        []string
	mergeFails     bool
	sent           map[string]object
}

func (fake *fakeGitLab) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Header.Get("Authorization") != "Bearer secret" {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}
	var body object
	_ = json.NewDecoder(request.Body).Decode(&body)
	const project = "/api/v4/projects/acme%2Fteam%2Fapi"
	path := request.URL.EscapedPath()
	switch {
	case path == "/api/graphql":
		fake.answerQuery(writer, body)
	case path == "/api/v4/user":
		writeJSON(writer, object{"username": "ada"})
	case path == project:
		writeJSON(writer, object{"merge_method": fake.mergeMethod})
	case path == project+"/repository/commits/merged":
		writeJSON(writer, object{"parent_ids": fake.parents})
	case path == project+"/merge_requests/7" && request.Method == http.MethodGet:
		writeJSON(writer, object{"detailed_merge_status": "need_rebase"})
	case path == project+"/merge_requests/7/merge" && fake.mergeFails:
		writer.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(writer, object{"message": "405 Method Not Allowed"})
	case path == project+"/merge_requests/7/merge" && request.Method == http.MethodPut:
		fake.sent["merge"] = body
		writeJSON(writer, object{"state": "merged"})
	case path == project+"/merge_requests" && request.Method == http.MethodPost:
		fake.sent["create"] = body
		if body["target_branch"] == "taken" {
			writer.WriteHeader(http.StatusConflict)
			writeJSON(writer, object{"message": []string{"Another open merge request already exists for this source branch: !7"}})
			return
		}
		writer.WriteHeader(http.StatusCreated)
		writeJSON(writer, object{"iid": 8, "title": body["title"], "draft": true, "state": "opened", "web_url": "u8", "target_branch": body["target_branch"], "author": object{"username": "ada"}})
	default:
		writer.WriteHeader(http.StatusNotFound)
	}
}

func (fake *fakeGitLab) answerQuery(writer http.ResponseWriter, body object) {
	query, _ := body["query"].(string)
	variables, _ := body["variables"].(object)
	answer := func(data object) { writeJSON(writer, object{"data": data}) }
	found := object{"pageInfo": object{"hasNextPage": false}, "nodes": []object{}}
	switch {
	case strings.Contains(query, "currentUser"):
		// The same merge request is found twice: written, and assigned.
		if !strings.Contains(query, "reviewRequestedMergeRequests") {
			found["nodes"] = []object{fake.reviewed}
		}
		answer(object{"currentUser": object{"found": found}})
	case variables["project"] != "acme/team/api":
		answer(object{"project": nil})
	case strings.HasPrefix(query, "query Branch"):
		answer(object{"project": object{"mergeRequests": nodes(fake.summaries...), "pipelines": nodes(fake.branchPipeline...)}})
	case strings.HasPrefix(query, "query Notes"):
		answer(object{"project": object{"mergeRequest": object{"iid": "7", "notes": fake.older}}})
	default:
		answer(object{"project": object{"mergeRequest": fake.reviewed}})
	}
}

// newGitLab is the service connected to a fake GitLab, and a workspace of
// its project.
func newGitLab(t *testing.T, fake *fakeGitLab) (*Service, string) {
	t.Helper()
	fake.sent = map[string]object{}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	if _, err := service.SaveAccount(AccountRequest{Provider: ProviderGitLab, SiteURL: server.URL, Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	return service, newWorkspaceOf(t, server.URL+"/acme/team/api.git")
}

func openGitLab() *fakeGitLab {
	return &fakeGitLab{
		summaries: []object{
			gitLabSummary("9", "Same branch name in a fork", "opened", false, 2),
			gitLabSummary("7", "Pagination", "opened", false, 1),
			gitLabSummary("3", "Old", "merged", false, 1),
		},
		reviewed: gitLabReviewed(),
	}
}

func TestReviewsABranchOnGitLab(t *testing.T) {
	service, workspace := newGitLab(t, openGitLab())
	review, err := service.Review(ReviewRequest{WorktreePath: workspace, Branch: "feature"})
	if err != nil {
		t.Fatal(err)
	}
	if review.Repository.Provider != ProviderGitLab || !review.CanOpenPullRequest || len(review.Problems) != 0 {
		t.Fatalf("review = %+v", review)
	}
	if pull := review.PullRequest; pull == nil || pull.Number != 7 || pull.State != PullRequestOpen || pull.BaseBranch != "main" || pull.Author != "ada" {
		t.Fatalf("pull request = %+v", review.PullRequest)
	}
	// The manual job is no check, and the job that may fail does not pass.
	if len(review.Builds) != 1 || review.Builds[0].Status != BuildFailing || review.Builds[0].Summary != "1 of 3 checks passed" || !strings.HasSuffix(review.Builds[0].URL, "/-/pipelines/5") {
		t.Fatalf("builds = %+v", review.Builds)
	}
	if account, err := service.TestAccount(service.Configuration().Accounts[0].ID); err != nil || account != "ada" {
		t.Fatalf("account = %q, %v", account, err)
	}
}

func TestReadsThePipelineOfAGitLabBranchWithoutMergeRequest(t *testing.T) {
	service, workspace := newGitLab(t, &fakeGitLab{branchPipeline: []object{{"status": "RUNNING", "path": "/p/1", "jobs": nodes()}}})
	review, err := service.Review(ReviewRequest{WorktreePath: workspace, Branch: "feature"})
	if err != nil || review.PullRequest != nil || len(review.Builds) != 1 || review.Builds[0].Status != BuildRunning {
		t.Fatalf("review = %+v, %v", review, err)
	}
}

func TestOpensAMergeRequestOnGitLab(t *testing.T) {
	fake := openGitLab()
	service, workspace := newGitLab(t, fake)
	request := PullRequestRequest{WorktreePath: workspace, Branch: "feature", BaseBranch: "main", Title: "Add pagination", Body: "Why", Draft: true}
	pull, err := service.OpenPullRequest(request)
	if err != nil || pull.Number != 8 || pull.State != PullRequestDraft || pull.BaseBranch != "main" {
		t.Fatalf("created = %+v, %v", pull, err)
	}
	want := object{"title": "Draft: Add pagination", "source_branch": "feature", "target_branch": "main", "description": "Why"}
	if !reflect.DeepEqual(fake.sent["create"], want) {
		t.Fatalf("sent %v, want %v", fake.sent["create"], want)
	}
	request.BaseBranch = "taken"
	if _, err := service.OpenPullRequest(request); err == nil || !strings.Contains(err.Error(), "already exists for this source branch") {
		t.Fatalf("the reason of the refusal is lost: %v", err)
	}
}

func TestReadsWhatAMergeRequestAsksOnGitLab(t *testing.T) {
	service, workspace := newGitLab(t, openGitLab())
	activity, err := ReadActivity(service, "", workspace, "feature")
	if err != nil {
		t.Fatal(err)
	}
	if activity.PullRequest == nil || activity.HeadSHA != "head" || !activity.HasConflicts || activity.Checks != BuildFailing {
		t.Fatalf("activity = %+v", activity)
	}
	if len(activity.FailingChecks) != 1 || activity.FailingChecks[0].Name != "test" || !strings.HasSuffix(activity.FailingChecks[0].URL, "/jobs/2") {
		t.Fatalf("failing checks = %+v", activity.FailingChecks)
	}
	// Notes of GitLab itself, resolved threads and the account's own
	// comments ask for nothing.
	if len(activity.Feedback) != 1 || activity.Feedback[0].ID != "note:21" || activity.Feedback[0].Path != "main.go" || activity.Feedback[0].Line != 12 {
		t.Fatalf("feedback = %+v", activity.Feedback)
	}
}

func TestGitLabMergeState(t *testing.T) {
	passing := func(sha string) object {
		return object{"status": "SUCCESS", "sha": sha, "jobs": nodes(object{"name": "audit", "status": "FAILED", "allowFailure": true})}
	}
	cases := []struct {
		name      string
		change    func(fake *fakeGitLab)
		checks    string
		approvals int
	}{
		{"an approval before the latest push does not count", func(*fakeGitLab) {}, BuildFailing, 1},
		{"a job that may fail lets the pipeline pass", func(fake *fakeGitLab) {
			fake.reviewed["headPipeline"] = passing("head")
		}, BuildPassing, 1},
		{"the pipeline of an older commit does not count", func(fake *fakeGitLab) {
			fake.reviewed["headPipeline"], fake.parents = passing("merged"), []string{"target", "previous"}
		}, BuildPending, 1},
		{"a merged results pipeline of the latest commit counts", func(fake *fakeGitLab) {
			fake.reviewed["headPipeline"], fake.parents = passing("merged"), []string{"target", "head"}
		}, BuildPassing, 1},
		{"no pipeline, no checks", func(fake *fakeGitLab) { fake.reviewed["headPipeline"] = nil }, BuildNone, 1},
		{"a push told by an older page of notes outdates the approvals", func(fake *fakeGitLab) {
			fake.reviewed["notes"] = object{"pageInfo": object{"hasPreviousPage": true, "startCursor": "c"}, "nodes": []object{}}
			fake.older = nodes(
				gitLabSystemNote("grace", "approved this merge request", "2026-12-01T09:00:00Z"),
				gitLabSystemNote("linus", "approved this merge request", "2026-12-01T09:00:00Z"),
				gitLabSystemNote("ada", "added 1 commit", "2026-12-01T10:00:00Z"),
			)
		}, BuildFailing, 0},
		{"an approval whose moment is unknown does not count", func(fake *fakeGitLab) {
			endless := object{"pageInfo": object{"hasPreviousPage": true, "startCursor": "c"}, "nodes": []object{}}
			fake.reviewed["notes"], fake.older = endless, endless
		}, BuildFailing, 0},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := openGitLab()
			testCase.change(fake)
			service, workspace := newGitLab(t, fake)
			state, err := ReadMergeState(service, "", workspace, "feature")
			if err != nil {
				t.Fatal(err)
			}
			if state.HeadSHA != "head" || !state.HasConflicts || state.Checks != testCase.checks || state.Approvals != testCase.approvals || state.ChangesRequested != 1 {
				t.Fatalf("state = %+v", state)
			}
		})
	}
}

func TestMergesOnGitLab(t *testing.T) {
	fake := openGitLab()
	service, workspace := newGitLab(t, fake)
	request := MergeRequest{WorktreePath: workspace, Branch: "feature", Number: 7, HeadSHA: "head", Method: MergeMethodSquash, DeleteBranch: true}
	if err := MergePullRequest(service, request); err != nil {
		t.Fatal(err)
	}
	if want := (object{"squash": true, "should_remove_source_branch": true, "sha": "head"}); !reflect.DeepEqual(fake.sent["merge"], want) {
		t.Fatalf("sent %v, want %v", fake.sent["merge"], want)
	}

	delete(fake.sent, "merge")
	request.Method, fake.mergeMethod = MergeMethodRebase, "merge"
	if err := MergePullRequest(service, request); !failures.Is(err, failures.KindInvalidInput) || fake.sent["merge"] != nil {
		t.Fatalf("a rebase made a merge commit: %v", err)
	}
	fake.mergeMethod = "ff"
	if err := MergePullRequest(service, request); err != nil || fake.sent["merge"]["squash"] != false {
		t.Fatalf("fast-forward: %v, sent %v", err, fake.sent["merge"])
	}

	fake.mergeFails = true
	if err := MergePullRequest(service, request); err == nil || !strings.Contains(err.Error(), "need rebase") {
		t.Fatalf("the reason of the refusal is lost: %v", err)
	}
}

func TestReadsTheBoardOfGitLab(t *testing.T) {
	service, _ := newGitLab(t, openGitLab())
	board, err := service.Board()
	if err != nil || len(board.Problems) != 0 {
		t.Fatalf("board = %+v, %v", board, err)
	}
	if len(board.Accounts) != 1 || board.Accounts[0].Provider != ProviderGitLab || board.Accounts[0].Login != "ada" {
		t.Fatalf("accounts = %+v", board.Accounts)
	}
	if len(board.Authored) != 1 || len(board.ToReview) != 0 {
		t.Fatalf("authored = %+v, to review = %+v", board.Authored, board.ToReview)
	}
	pull := board.Authored[0]
	if pull.Repository.Owner != "acme/team" || pull.Repository.Name != "api" || pull.Number != 7 || pull.Additions != 10 || pull.ChangedFiles != 3 || pull.Comments != 2 {
		t.Fatalf("pull request = %+v", pull)
	}
	want := []Reviewer{
		{Login: "grace", State: ReviewerApproved, Outdated: true},
		{Login: "linus", State: ReviewerApproved},
		{Login: "margaret", State: ReviewerChangesRequested},
		{Login: "barbara", State: ReviewerRequested},
	}
	if !reflect.DeepEqual(pull.Reviewers, want) || pull.Decision != DecisionChangesRequested {
		t.Fatalf("reviewers = %+v, decision = %s", pull.Reviewers, pull.Decision)
	}
	if pull.Checks != BuildFailing || !reflect.DeepEqual(pull.FailingChecks, []string{"test"}) || pull.LatestFeedback == nil || pull.LatestFeedback.Author != "margaret" {
		t.Fatalf("checks = %s %v, feedback = %+v", pull.Checks, pull.FailingChecks, pull.LatestFeedback)
	}
}

func TestAGitLabRepositoryUsesTheLoginOfTheCLI(t *testing.T) {
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	tokenOn := func(host string) string {
		t.Helper()
		account, err := service.accountFor("", Repository{Host: host, Owner: "acme", Name: "api"})
		if err != nil {
			t.Fatal(err)
		}
		if account == nil {
			return ""
		}
		return account.Provider + " " + account.token
	}
	if token := tokenOn("gitlab.com"); token != "" {
		t.Fatalf("account without a token = %q", token)
	}
	asked := ""
	service.store.gitLabCLIToken = func(siteURL string) string { asked = siteURL; return "lent" }
	service.store.forgetLentTokens()
	if token := tokenOn("gitlab.com"); token != "gitlab lent" || asked != "https://gitlab.com" {
		t.Fatalf("account = %q, asked %q", token, asked)
	}
	// The token of a self-managed site never goes to gitlab.com.
	saved, err := service.SaveAccount(AccountRequest{Provider: ProviderGitLab, SiteURL: "gitlab.acme.io", Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if tokenOn("gitlab.com") != "gitlab lent" || tokenOn("gitlab.acme.io") != "gitlab secret" {
		t.Fatal("the site and gitlab.com are mixed up")
	}
	if err := service.RemoveAccount(saved.ID); err != nil || len(service.Configuration().Accounts) != 0 || tokenOn("gitlab.acme.io") != "" {
		t.Fatalf("still connected: %v", err)
	}
}

func TestGitLabProjectPathLeavesOutThePathOfTheSite(t *testing.T) {
	lab := gitLab{siteURL: "https://acme.io/gitlab"}
	for owner, want := range map[string]string{"gitlab/team": "team/api", "team": "team/api"} {
		if path := lab.projectPath(Repository{Owner: owner, Name: "api"}); path != want {
			t.Errorf("projectPath(%s/api) = %q, want %q", owner, path, want)
		}
	}
	if page := lab.pageURL("/gitlab/team/api/-/jobs/1"); page != "https://acme.io/gitlab/team/api/-/jobs/1" {
		t.Errorf("pageURL = %q", page)
	}
}

func TestCredentialPassword(t *testing.T) {
	if password := credentialPassword("capability[]=authtype\nusername=oauth2\n\npassword=a=b\n"); password != "a=b" {
		t.Fatalf("password = %q", password)
	}
	if password := credentialPassword("username=ada\n"); password != "" {
		t.Fatalf("password = %q", password)
	}
}

func TestAPIMessage(t *testing.T) {
	cases := map[string]string{
		`{"message":"Validation Failed","errors":[{"message":"No commits"}]}`: ": No commits",
		`{"message":"Not mergeable"}`:                                         ": Not mergeable",
		`{"message":["One","Two"]}`:                                           ": One, Two",
		`{"message":{"title":["is too long"],"base":["is wrong"]}}`:           ": base is wrong; title is too long",
		`{"message":"Broken","errors":["plain"]}`:                             ": Broken",
		`{"error":"title is missing"}`:                                        ": title is missing",
		`<html>`:                                                              "",
	}
	for body, want := range cases {
		if got := apiMessage(strings.NewReader(body)); got != want {
			t.Errorf("apiMessage(%s) = %q, want %q", body, got, want)
		}
	}
}
