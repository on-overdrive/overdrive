package reviews

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// folderProjects are projects with their folders.
type folderProjects map[string]string

func (folders folderProjects) ProjectIDs() []string { return nil }

func (folders folderProjects) ProjectFolders() map[string]string { return folders }

// newSharedGitea is a site with several accounts, whose token is their login
// followed by -token. Each may push to the repositories listed for it, and
// reads every other one but those named private.
func newSharedGitea(t *testing.T, writable map[string][]string, answer func(login string, writer http.ResponseWriter, request *http.Request)) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		login, valid := strings.CutSuffix(strings.TrimPrefix(request.Header.Get("Authorization"), "token "), "-token")
		path := strings.TrimPrefix(request.URL.Path, "/api/v1")
		repository, reading := strings.CutPrefix(path, "/repos/")
		switch {
		case !valid || login == "expired":
			writer.WriteHeader(http.StatusUnauthorized)
		case path == "/user":
			writeJSON(writer, object{"login": login})
		case answer != nil:
			answer(login, writer, request)
		case reading && slices.Contains(writable[login], repository):
			writeJSON(writer, object{"permissions": object{"push": true}})
		case reading && !strings.Contains(repository, "private"):
			writeJSON(writer, object{"permissions": object{"push": false}})
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

// connectGitea adds an account of the shared site and returns its ID.
func connectGitea(t *testing.T, service *Service, server *httptest.Server, login string) string {
	t.Helper()
	account, err := service.SaveAccount(AccountRequest{Provider: ProviderGitea, SiteURL: server.URL, Token: login + "-token"})
	if err != nil {
		t.Fatal(err)
	}
	return account.ID
}

func TestFindsTheAccountOfARepository(t *testing.T) {
	server := newSharedGitea(t, map[string][]string{"work": {"acme/api", "acme/both"}, "home": {"acme/both", "club/site"}}, nil)
	cases := []struct {
		name       string
		repository string
		chosen     string
		want       string
	}{
		{name: "the owner", repository: "home/notes", want: "home"},
		{name: "the owner, whatever the case", repository: "Home/notes", want: "home"},
		{name: "the only one that may push", repository: "club/site", want: "home"},
		{name: "the first of those that may push", repository: "acme/both", want: "work"},
		{name: "the first when none may push", repository: "other/lib", want: "work"},
		{name: "the first when none may read", repository: "other/private", want: "work"},
		{name: "the chosen one", repository: "acme/api", chosen: "home", want: "home"},
		{name: "a removed choice is ignored", repository: "club/site", chosen: "gone", want: "home"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
			identifiers := map[string]string{"gone": "gone", "work": connectGitea(t, service, server, "work"), "home": connectGitea(t, service, server, "home")}
			if err := service.SetProjectAccount("project", identifiers[testCase.chosen]); err != nil {
				t.Fatal(err)
			}
			owner, name, _ := strings.Cut(testCase.repository, "/")
			account, err := service.accountFor("project", Repository{Host: "127.0.0.1", Owner: owner, Name: name})
			if err != nil || account == nil || account.ID != identifiers[testCase.want] {
				t.Fatalf("account = %+v, %v; want %s", account, err, testCase.want)
			}
			if login := account.loginAmongSeveral(); login != testCase.want {
				t.Errorf("login = %q", login)
			}
		})
	}
}

func TestAnAccountAloneOnItsHostAsksNothing(t *testing.T) {
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	if _, err := service.SaveAccount(AccountRequest{Provider: ProviderGitea, SiteURL: "http://127.0.0.1:1", Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	account, err := service.accountFor("", Repository{Host: "127.0.0.1", Owner: "acme", Name: "api"})
	if err != nil || account == nil || account.loginAmongSeveral() != "" {
		t.Fatalf("account = %+v, %v", account, err)
	}
	if other, err := service.accountFor("", Repository{Host: "example.com"}); other != nil || err != nil {
		t.Fatalf("account of another host = %+v, %v", other, err)
	}
}

func TestKeepsTheConnectionsSavedBeforeAccounts(t *testing.T) {
	settings, secrets := newMemoryStore(), newMemoryStore()
	settings.values[gitHubEnterpriseKey] = "https://github.acme.io"
	settings.values[giteaSiteKey] = "https://gitea.acme.io"
	secrets.values["reviews.github.token"], secrets.values["reviews.gitea.token"] = "hub", "tea"
	service := newTestService(settings, secrets, projects{}, eventbus.New())
	tokenOn := func(host string) string {
		account, err := service.accountFor("", Repository{Host: host})
		if err != nil || account == nil {
			return ""
		}
		return account.token
	}
	check := func() {
		t.Helper()
		if tokenOn("github.acme.io") != "hub" || tokenOn("gitea.acme.io") != "tea" {
			t.Fatalf("tokens = %q, %q", tokenOn("github.acme.io"), tokenOn("gitea.acme.io"))
		}
		// The token of the Enterprise server must not reach github.com.
		if token := tokenOn("github.com"); token != "" {
			t.Fatalf("token on github.com = %q", token)
		}
	}
	check()
	added, err := service.SaveAccount(AccountRequest{Provider: ProviderGitHub, SiteURL: "https://github.com/", Token: "public"})
	if err != nil || added.SiteURL != "" {
		t.Fatalf("added = %+v, %v", added, err)
	}
	if token := tokenOn("github.com"); token != "public" {
		t.Fatalf("token on github.com = %q", token)
	}
	if err := service.RemoveAccount(added.ID); err != nil {
		t.Fatal(err)
	}
	check()
	if err := service.RemoveAccount(ProviderGitea); err != nil {
		t.Fatal(err)
	}
	if _, kept := secrets.values["reviews.gitea.token"]; kept || tokenOn("gitea.acme.io") != "" || len(service.Configuration().Accounts) != 1 {
		t.Fatalf("the Gitea account is still there: %+v", service.Configuration().Accounts)
	}
}

func TestATokenIsNotSentToAnotherServer(t *testing.T) {
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	account, err := service.SaveAccount(AccountRequest{Provider: ProviderGitea, SiteURL: "https://gitea.acme.io", Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAccount(AccountRequest{ID: account.ID, Provider: ProviderGitea, SiteURL: "https://elsewhere.io"}); err == nil {
		t.Fatal("the token was kept for another server")
	}
	if _, err := service.SaveAccount(AccountRequest{ID: account.ID, Provider: ProviderGitea, SiteURL: "http://gitea.acme.io/git"}); err != nil {
		t.Fatalf("the path of the site cannot change: %v", err)
	}
	if _, err := service.SaveAccount(AccountRequest{Provider: ProviderGitHub}); err == nil {
		t.Fatal("an account without a token was added")
	}
}

func TestAddsTheLoginOfTheCommandLineToolOnce(t *testing.T) {
	// github.com cannot be answered by a test server: the logins are known.
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	service.store.cliToken = func(string) string { return "lent" }
	saved, err := service.SaveAccount(AccountRequest{Provider: ProviderGitHub, Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	signIn := func(lentLogin string) []signedInAccount {
		t.Helper()
		accounts, err := service.store.connections("github.com")
		if err != nil || len(accounts) != 2 {
			t.Fatalf("accounts = %+v, %v", accounts, err)
		}
		for position, login := range []string{"ada", lentLogin} {
			if err := service.store.keepLogin(accounts[position], login); err != nil {
				t.Fatal(err)
			}
		}
		accounts, _ = service.store.connections("github.com")
		return service.signIn(accounts)
	}
	if accounts := signIn("Ada"); len(accounts) != 1 || accounts[0].ID != saved.ID {
		t.Fatalf("the same login twice = %+v", accounts)
	}
	if accounts := signIn("ada-at-work"); len(accounts) != 2 || accounts[1].ID != gitHubCLIAccountID {
		t.Fatalf("two logins = %+v", accounts)
	}
}

func TestProjectAccounts(t *testing.T) {
	server := newSharedGitea(t, map[string][]string{"home": {"acme/api"}}, nil)
	service := newTestService(newMemoryStore(), newMemoryStore(), folderProjects{
		"api":   newWorkspace(t, server.URL),
		"other": newWorkspaceOf(t, "https://example.com/acme/api.git"),
	}, eventbus.New())
	work := connectGitea(t, service, server, "work")
	if accounts := service.ProjectAccounts(); len(accounts) != 0 {
		t.Fatalf("a choice with one account = %+v", accounts)
	}
	home := connectGitea(t, service, server, "home")
	accounts := service.ProjectAccounts()
	if len(accounts) != 1 || accounts[0].ProjectID != "api" || accounts[0].ChosenID != "" || len(accounts[0].Options) != 2 {
		t.Fatalf("accounts = %+v", accounts)
	}
	if want := (AccountOption{ID: home, Login: "home"}); accounts[0].Used != want {
		t.Errorf("used = %+v", accounts[0].Used)
	}
	if err := service.SetProjectAccount("api", work); err != nil {
		t.Fatal(err)
	}
	if accounts := service.ProjectAccounts(); accounts[0].ChosenID != work || accounts[0].Used.Login != "work" {
		t.Errorf("chosen = %+v", accounts[0])
	}
}

func TestOpensAPullRequestWithTheChosenAccount(t *testing.T) {
	author := ""
	server := newSharedGitea(t, nil, func(login string, writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			author = login
			writeJSON(writer, object{"number": 1, "state": "open"})
			return
		}
		writeJSON(writer, object{"permissions": object{"push": true}})
	})
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	connectGitea(t, service, server, "work")
	if err := service.SetProjectAccount("api", connectGitea(t, service, server, "home")); err != nil {
		t.Fatal(err)
	}
	workspace := newWorkspace(t, server.URL)
	for projectID, want := range map[string]string{"api": "home", "other": "work"} {
		if _, err := service.OpenPullRequest(PullRequestRequest{ProjectID: projectID, WorktreePath: workspace, Branch: "feature", BaseBranch: "main", Title: "Change"}); err != nil {
			t.Fatal(err)
		}
		if author != want {
			t.Errorf("project %s used %q; want %q", projectID, author, want)
		}
	}
}

// answerBoard gives work as the author of the only pull request, and home as
// its reviewer.
func answerBoard(login string, writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	switch {
	case strings.HasSuffix(request.URL.Path, "/repos/issues/search"):
		if (login == "work" && query.Get("created") == "true") || (login == "home" && query.Get("review_requested") == "true") {
			writeJSON(writer, []object{{
				"number": 1, "title": "Change", "state": "open", "user": object{"login": "work"},
				"updated_at": "2026-12-01T10:00:00Z", "created_at": "2026-12-01T10:00:00Z",
				"repository": object{"owner": "acme", "name": "api"}, "pull_request": object{"merged_at": nil},
			}})
			return
		}
		writeJSON(writer, []any{})
	case strings.Contains(request.URL.Path, "/reviews"), strings.Contains(request.URL.Path, "/comments"):
		writeJSON(writer, []any{})
	case strings.Contains(request.URL.Path, "/status"):
		writeJSON(writer, object{"state": "success", "total_count": 0})
	default:
		writeJSON(writer, object{"mergeable": true, "head": object{"ref": "feature", "sha": "abc"}, "base": object{"ref": "main"}})
	}
}

func TestBoardReadsEveryAccountAndShowsAPullRequestOnce(t *testing.T) {
	server := newSharedGitea(t, nil, answerBoard)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	// The reviewer is read first: the author still wins.
	for _, login := range []string{"home", "work", "expired"} {
		connectGitea(t, service, server, login)
	}
	board, err := service.Board()
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Accounts) != 2 || board.Accounts[0].Login != "home" || board.Accounts[1].Login != "work" {
		t.Errorf("accounts = %+v", board.Accounts)
	}
	if len(board.Authored) != 1 || len(board.ToReview) != 0 {
		t.Errorf("authored = %+v, to review = %+v", board.Authored, board.ToReview)
	}
	if len(board.Problems) != 1 || !strings.Contains(board.Problems[0], "refused the token") {
		t.Errorf("problems = %v", board.Problems)
	}
}

func TestCountsThePullRequestsOfEachAccountApart(t *testing.T) {
	server := newSharedGitea(t, nil, answerBoard)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	first := connectGitea(t, service, server, "work")
	forges := func() []string {
		names := []string{}
		for _, reading := range ReadAuthored(service, func(string) time.Time { return time.Now() }) {
			if reading.Err != nil {
				t.Fatal(reading.Err)
			}
			names = append(names, reading.Forge)
		}
		return names
	}
	if names := forges(); !slices.Equal(names, []string{"gitea:127.0.0.1"}) {
		t.Fatalf("one account = %v", names)
	}
	connectGitea(t, service, server, "home")
	if names := forges(); !slices.Equal(names, []string{"gitea:127.0.0.1", "gitea:127.0.0.1:home"}) {
		t.Fatalf("two accounts = %v", names)
	}
	// The name stays with its account once the first one is gone.
	if err := service.RemoveAccount(first); err != nil {
		t.Fatal(err)
	}
	if names := forges(); !slices.Equal(names, []string{"gitea:127.0.0.1:home"}) {
		t.Fatalf("the second account alone = %v", names)
	}
}
