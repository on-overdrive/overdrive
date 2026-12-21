package reviews

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

type memoryStore struct {
	mutex  sync.Mutex
	values map[string]string
}

func newMemoryStore() *memoryStore { return &memoryStore{values: map[string]string{}} }

func (store *memoryStore) Get(key string) (string, bool, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	value, found := store.values[key]
	return value, found, nil
}

func (store *memoryStore) Set(key string, value string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.values[key] = value
	return nil
}

func (store *memoryStore) Delete(key string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	delete(store.values, key)
	return nil
}

// newTestService is the service without the GitHub and GitLab CLIs of the machine
// running the tests, which would lend its real login.
func newTestService(settings SettingsStore, secrets SecretStore, projects ProjectLister, publisher eventbus.Publisher) *Service {
	service := NewService(settings, secrets, projects, publisher)
	service.store.cliToken = func(string) string { return "" }
	service.store.gitLabCLIToken = func(string) string { return "" }
	return service
}

type projects []string

func (list projects) ProjectIDs() []string { return list }

func (list projects) ProjectFolders() map[string]string { return nil }

// newWorkspace is a repository on branch feature whose origin points at the
// fake server, with the branch pushed.
func newWorkspace(t *testing.T, serverURL string) string {
	t.Helper()
	return newWorkspaceOf(t, serverURL+"/acme/api.git")
}

// newWorkspaceOf is the same with the whole address of the origin.
func newWorkspaceOf(t *testing.T, origin string) string {
	t.Helper()
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "switch", "--create", "feature")
	gittest.Run(t, repository, "remote", "add", "origin", origin)
	gittest.Run(t, repository, "update-ref", "refs/remotes/origin/feature", "HEAD")
	return repository
}

func writeJSON(writer http.ResponseWriter, value any) {
	_ = json.NewEncoder(writer).Encode(value)
}

func TestParseRemote(t *testing.T) {
	cases := map[string]Repository{
		"git@github.com:acme/api.git":               {Host: "github.com", Owner: "acme", Name: "api", URL: "https://github.com/acme/api"},
		"https://github.com/acme/api":               {Host: "github.com", Owner: "acme", Name: "api", URL: "https://github.com/acme/api"},
		"ssh://git@gitea.acme.io:2222/team/lib.git": {Host: "gitea.acme.io", Owner: "team", Name: "lib", URL: "https://gitea.acme.io/team/lib"},
		"https://gitlab.com/group/sub/project.git":  {Host: "gitlab.com", Owner: "group/sub", Name: "project", URL: "https://gitlab.com/group/sub/project"},
	}
	for remote, want := range cases {
		if got, err := parseRemote(remote); err != nil || got != want {
			t.Errorf("parseRemote(%q) = %+v, %v; want %+v", remote, got, err, want)
		}
	}
	if _, err := parseRemote("not a remote"); err == nil {
		t.Error("a nonsense remote was read")
	}
}

func TestSumsUpChecksFromTheWorst(t *testing.T) {
	status, summary := sumUp([]string{BuildPassing, checkRunState("in_progress", ""), checkRunState("completed", "failure")}, "check")
	if status != BuildFailing || summary != "1 of 3 checks passed" {
		t.Fatalf("status = %s, summary = %s", status, summary)
	}
	if status, _ := sumUp([]string{checkRunState("completed", "skipped"), commitStatusState("success")}, "check"); status != BuildPassing {
		t.Fatalf("status = %s", status)
	}
}

func TestReviewsABranchOnGitHubEnterprise(t *testing.T) {
	var created map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer secret" {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/v3/repos/acme/api/pulls":
			if request.URL.Query().Get("head") != "acme:feature" {
				writeJSON(writer, []any{})
				return
			}
			writeJSON(writer, []map[string]any{
				{"number": 3, "title": "Old", "state": "closed", "merged_at": "2026-11-01T00:00:00Z", "html_url": "u3", "base": map[string]any{"ref": "main"}},
				{"number": 7, "title": "Pagination", "state": "open", "draft": true, "html_url": "u7", "base": map[string]any{"ref": "develop"}, "user": map[string]any{"login": "ada"}},
			})
		case request.URL.Path == "/api/v3/repos/acme/api/commits/feature/check-runs":
			writeJSON(writer, map[string]any{"check_runs": []map[string]any{
				{"name": "build", "status": "completed", "conclusion": "success"},
				{"name": "test", "status": "in_progress"},
			}})
		case request.URL.Path == "/api/v3/repos/acme/api/commits/feature/status":
			writeJSON(writer, map[string]any{"statuses": []any{}})
		case request.Method == http.MethodPost && request.URL.Path == "/api/v3/repos/acme/api/pulls":
			_ = json.NewDecoder(request.Body).Decode(&created)
			writer.WriteHeader(http.StatusCreated)
			writeJSON(writer, map[string]any{"number": 8, "title": created["title"], "state": "open", "html_url": "u8", "base": map[string]any{"ref": created["base"]}})
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	if _, err := service.SaveAccount(AccountRequest{Provider: ProviderGitHub, SiteURL: server.URL, Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	workspace := newWorkspace(t, server.URL)

	review, err := service.Review(ReviewRequest{WorktreePath: workspace, Branch: "feature"})
	if err != nil {
		t.Fatal(err)
	}
	if review.Repository.Provider != ProviderGitHub || !review.CanOpenPullRequest || len(review.Problems) != 0 {
		t.Fatalf("review = %+v", review)
	}
	if pull := review.PullRequest; pull == nil || pull.Number != 7 || pull.State != PullRequestDraft || pull.BaseBranch != "develop" {
		t.Fatalf("pull request = %+v", review.PullRequest)
	}
	if len(review.Builds) != 1 || review.Builds[0].Status != BuildRunning || review.Builds[0].Summary != "1 of 2 checks passed" {
		t.Fatalf("builds = %+v", review.Builds)
	}

	pull, err := service.OpenPullRequest(PullRequestRequest{WorktreePath: workspace, Branch: "feature", BaseBranch: "main", Title: "Add pagination", Draft: true})
	if err != nil || pull.Number != 8 || created["head"] != "feature" || created["draft"] != true {
		t.Fatalf("created = %+v, %v (sent %v)", pull, err, created)
	}
	if _, err := service.OpenPullRequest(PullRequestRequest{WorktreePath: workspace, Branch: "unpushed", BaseBranch: "main", Title: "x"}); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("unpushed branch: %v", err)
	}
}

func TestAGitHubRepositoryWithoutTokenHasNoForge(t *testing.T) {
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	workspace := newWorkspace(t, "https://github.com")

	review, err := service.Review(ReviewRequest{WorktreePath: workspace, Branch: "feature"})
	if err != nil {
		t.Fatal(err)
	}
	if review.Repository.Host != "github.com" || review.Repository.Provider != "" || review.CanOpenPullRequest || len(review.Problems) != 0 {
		t.Fatalf("review = %+v", review)
	}
}

func TestReviewsABranchOnGitea(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "token secret" || request.URL.Path != "/api/v1/repos/acme/api/pulls" {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(writer, []map[string]any{
			{"number": 1, "title": "Other", "state": "open", "head": map[string]any{"ref": "other"}},
			{"number": 2, "title": "WIP: Pagination", "state": "open", "html_url": "u2", "head": map[string]any{"ref": "feature"}, "base": map[string]any{"ref": "main"}},
		})
	}))
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	if _, err := service.SaveAccount(AccountRequest{Provider: ProviderGitea, SiteURL: server.URL, Token: "secret"}); err != nil {
		t.Fatal(err)
	}

	review, err := service.Review(ReviewRequest{WorktreePath: newWorkspace(t, server.URL), Branch: "feature"})
	if err != nil {
		t.Fatal(err)
	}
	if review.Repository.Provider != ProviderGitea || review.PullRequest == nil || review.PullRequest.Number != 2 || review.PullRequest.State != PullRequestDraft {
		t.Fatalf("review = %+v, pull request = %+v", review, review.PullRequest)
	}
}

func TestReadsAndStartsTheJenkinsBuildOfABranch(t *testing.T) {
	var triggered string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		user, token, _ := request.BasicAuth()
		if user != "ada" || token != "secret" {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case request.URL.EscapedPath() == "/job/team/job/api/api/json":
			writeJSON(writer, map[string]any{"jobs": []any{
				map[string]any{"name": "develop", "lastBuild": map[string]any{"number": 3, "result": "SUCCESS"}},
				map[string]any{"name": "feature%2Fpagination", "lastBuild": map[string]any{"number": 12, "result": "FAILURE", "url": "build-12"}},
			}})
		case strings.Contains(request.URL.EscapedPath(), "%252F") && request.Method == http.MethodGet:
			// A server that redirects the address of the branch forever.
			http.Redirect(writer, request, request.URL.EscapedPath(), http.StatusFound)
		case request.Method == http.MethodPost && strings.HasSuffix(request.URL.EscapedPath(), "/build"):
			if request.Header.Get("Jenkins-Crumb") != "crumb" {
				writer.WriteHeader(http.StatusForbidden)
				return
			}
			triggered = request.URL.EscapedPath()
			writer.WriteHeader(http.StatusCreated)
		case request.URL.Path == "/crumbIssuer/api/json":
			writeJSON(writer, map[string]any{"crumb": "crumb", "crumbRequestField": "Jenkins-Crumb"})
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{"api"}, eventbus.New())
	if err := service.Save(ConnectionRequest{Service: ProviderJenkins, SiteURL: server.URL, User: "ada", Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	if err := service.SetJenkinsJob("api", "/team/api/"); err != nil {
		t.Fatal(err)
	}
	if jobs := service.Configuration().Jenkins.Jobs; jobs["api"] != "team/api" {
		t.Fatalf("jobs = %v", jobs)
	}

	review, err := service.Review(ReviewRequest{ProjectID: "api", WorktreePath: t.TempDir(), Branch: "feature/pagination"})
	if err != nil {
		t.Fatal(err)
	}
	if len(review.Builds) != 1 || review.Builds[0].Status != BuildFailing || review.Builds[0].Summary != "#12 failing" || !review.Builds[0].CanRestart {
		t.Fatalf("builds = %+v, problems = %v", review.Builds, review.Problems)
	}
	if err := service.StartBuild(BuildRequest{ProjectID: "api", Branch: "feature/pagination"}); err != nil {
		t.Fatal(err)
	}
	if triggered != "/job/team/job/api/job/feature%252Fpagination/build" {
		t.Fatalf("triggered %q", triggered)
	}
}

func TestDetectsTheJenkinsJobAndTurnsItOffPerProject(t *testing.T) {
	listings := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.EscapedPath() {
		case "/api/json":
			listings++
			writeJSON(writer, map[string]any{"jobs": []any{
				map[string]any{"_class": "com.cloudbees.hudson.plugins.folder.Folder", "name": "acme", "jobs": []any{
					map[string]any{"_class": "org.jenkinsci.plugins.workflow.multibranch.WorkflowMultiBranchProject", "name": "api", "jobs": []any{
						map[string]any{"_class": "org.jenkinsci.plugins.workflow.job.WorkflowJob", "name": "feature"},
					}},
				}},
				map[string]any{"_class": "hudson.model.FreeStyleProject", "name": "nightly"},
			}})
		case "/job/acme/job/api/job/feature/lastBuild/api/json":
			writeJSON(writer, map[string]any{"number": 7, "result": "SUCCESS"})
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{"api"}, eventbus.New())
	if err := service.Save(ConnectionRequest{Service: ProviderJenkins, SiteURL: server.URL, User: "ada", Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	workspace := newWorkspace(t, "https://forge.example.com")
	read := func() Review {
		t.Helper()
		review, err := service.Review(ReviewRequest{ProjectID: "api", WorktreePath: workspace, Branch: "feature"})
		if err != nil {
			t.Fatal(err)
		}
		return review
	}

	if review := read(); len(review.Builds) != 1 || review.Builds[0].Name != "Jenkins acme/api" || review.Builds[0].Status != BuildPassing {
		t.Fatalf("builds = %+v, problems = %v", review.Builds, review.Problems)
	}
	read()
	if listings != 1 {
		t.Fatalf("the jobs were listed %d times; want once", listings)
	}

	if err := service.SetJenkinsEnabled("api", false); err != nil {
		t.Fatal(err)
	}
	if !service.Configuration().Jenkins.Disabled["api"] {
		t.Fatal("the project is not listed as disabled")
	}
	if review := read(); len(review.Builds) != 0 {
		t.Fatalf("builds of a disabled project = %+v", review.Builds)
	}
	if err := service.StartBuild(BuildRequest{ProjectID: "api", Branch: "feature"}); err == nil {
		t.Fatal("a build of a disabled project started")
	}
}

func TestBuildFinishWatchTellsTheBuildsThatEnded(t *testing.T) {
	watch := newBuildFinishWatch()
	read := func(statuses ...string) []string {
		builds := []Build{}
		for index, status := range statuses {
			builds = append(builds, Build{Provider: "jenkins", Name: string(rune('a' + index)), Status: status})
		}
		finished := []string{}
		for _, event := range watch.observe("task", "feature", builds) {
			finished = append(finished, event.Name+"="+event.Status)
		}
		return finished
	}
	if finished := read(BuildRunning, BuildPassing, BuildPending); len(finished) != 0 {
		t.Fatalf("first reading = %v, want nothing: no build was seen running before", finished)
	}
	if finished := read(BuildFailing, BuildPassing, BuildRunning); !reflect.DeepEqual(finished, []string{"a=failing"}) {
		t.Fatalf("second reading = %v, want a=failing", finished)
	}
	if finished := read(BuildFailing, BuildPassing, BuildPassing); !reflect.DeepEqual(finished, []string{"c=passing"}) {
		t.Fatalf("third reading = %v, want c=passing", finished)
	}
	if finished := read(BuildFailing, BuildPassing, BuildPassing); len(finished) != 0 {
		t.Fatalf("fourth reading = %v, want nothing", finished)
	}
}
