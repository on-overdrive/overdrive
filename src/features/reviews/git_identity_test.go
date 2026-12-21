package reviews

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// identityFixture is a project whose origin is on a Gitea site where the
// user has a work and a home account.
type identityFixture struct {
	service *Service
	folder  string
	work    string
	home    string
	keyPath string
}

func newIdentityFixture(t *testing.T) identityFixture {
	t.Helper()
	server := newSharedGitea(t, map[string][]string{"work": {"acme/api"}}, nil)
	folder := gittest.NewRepository(t)
	gittest.Run(t, folder, "remote", "add", "origin", server.URL+"/acme/api.git")
	service := newTestService(newMemoryStore(), newMemoryStore(), folderProjects{"project": folder}, eventbus.New())
	keyPath := filepath.Join(t.TempDir(), "id_work")
	if err := os.WriteFile(keyPath, []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	return identityFixture{
		service: service, folder: folder, keyPath: keyPath,
		work: connectGitea(t, service, server, "work"),
		home: connectGitea(t, service, server, "home"),
	}
}

// localValue is a setting of the repository itself, and whether it is set.
func (fixture identityFixture) localValue(t *testing.T, key string) (string, bool) {
	t.Helper()
	settings, err := localGitSettings(context.Background(), fixture.folder)
	if err != nil {
		t.Fatal(err)
	}
	if value := settings[key]; value != nil {
		return *value, true
	}
	return "", false
}

func (fixture identityFixture) expect(t *testing.T, key string, want string, wantSet bool) {
	t.Helper()
	if value, set := fixture.localValue(t, key); value != want || set != wantSet {
		t.Errorf("%s = %q (set %v), want %q (set %v)", key, value, set, want, wantSet)
	}
}

func TestChoosingAnAccountWritesItsIdentityAndAutomaticPutsBackTheFormerOne(t *testing.T) {
	fixture := newIdentityFixture(t)
	gittest.Run(t, fixture.folder, "config", "user.email", "me@home.example")
	if err := fixture.service.SaveAccountIdentity(fixture.work, CommitIdentity{Name: "Ann Work", Email: "ann@acme.example", SSHKey: fixture.keyPath}); err != nil {
		t.Fatal(err)
	}
	changes, err := fixture.service.IdentityChanges("project", fixture.work)
	if err != nil || len(changes) != 1 || changes[0].Key != gitUserEmailKey || changes[0].Current != "me@home.example" {
		t.Fatalf("changes = %+v, %v", changes, err)
	}

	if err := fixture.service.SetProjectAccount("project", fixture.work); err != nil {
		t.Fatal(err)
	}
	fixture.expect(t, gitUserNameKey, "Ann Work", true)
	fixture.expect(t, gitUserEmailKey, "ann@acme.example", true)
	fixture.expect(t, gitSSHCommandKey, "ssh -i '"+filepath.ToSlash(fixture.keyPath)+"' -o IdentitiesOnly=yes", true)
	if changes, _ := fixture.service.IdentityChanges("project", fixture.home); len(changes) != 0 {
		t.Errorf("values Overdrive wrote are listed as the user's: %+v", changes)
	}

	if err := fixture.service.SetProjectAccount("project", ""); err != nil {
		t.Fatal(err)
	}
	fixture.expect(t, gitUserNameKey, "", false)
	fixture.expect(t, gitUserEmailKey, "me@home.example", true)
	fixture.expect(t, gitSSHCommandKey, "", false)
}

func TestAnotherAccountPutsBackWhatItsIdentityLeavesEmpty(t *testing.T) {
	fixture := newIdentityFixture(t)
	if err := fixture.service.SaveAccountIdentity(fixture.work, CommitIdentity{Email: "ann@acme.example", SSHKey: fixture.keyPath}); err != nil {
		t.Fatal(err)
	}
	if err := fixture.service.SaveAccountIdentity(fixture.home, CommitIdentity{Email: "ann@home.example"}); err != nil {
		t.Fatal(err)
	}
	for _, accountID := range []string{fixture.work, fixture.home} {
		if err := fixture.service.SetProjectAccount("project", accountID); err != nil {
			t.Fatal(err)
		}
	}
	fixture.expect(t, gitUserEmailKey, "ann@home.example", true)
	// The key of the work account would push as work.
	fixture.expect(t, gitSSHCommandKey, "", false)
}

func TestChangingAnIdentityRewritesTheProjectsUsingIt(t *testing.T) {
	fixture := newIdentityFixture(t)
	if err := fixture.service.SetProjectAccount("project", fixture.work); err != nil {
		t.Fatal(err)
	}
	fixture.expect(t, gitUserEmailKey, "", false)
	if err := fixture.service.SaveAccountIdentity(fixture.work, CommitIdentity{Email: "ann@acme.example"}); err != nil {
		t.Fatal(err)
	}
	fixture.expect(t, gitUserEmailKey, "ann@acme.example", true)
	if err := fixture.service.SaveAccountIdentity(fixture.work, CommitIdentity{}); err != nil {
		t.Fatal(err)
	}
	fixture.expect(t, gitUserEmailKey, "", false)
}

func TestRemovingAnAccountPutsBackTheFormerIdentity(t *testing.T) {
	fixture := newIdentityFixture(t)
	gittest.Run(t, fixture.folder, "config", "user.name", "Ann")
	if err := fixture.service.SaveAccountIdentity(fixture.work, CommitIdentity{Name: "Ann Work"}); err != nil {
		t.Fatal(err)
	}
	if err := fixture.service.SetProjectAccount("project", fixture.work); err != nil {
		t.Fatal(err)
	}
	if err := fixture.service.RemoveAccount(fixture.work); err != nil {
		t.Fatal(err)
	}
	fixture.expect(t, gitUserNameKey, "Ann", true)
	if chosen := fixture.service.store.setting(projectAccountKeyPrefix + "project"); chosen != "" {
		t.Errorf("the project still chooses %q", chosen)
	}
}

func TestEditingTheConnectionKeepsTheIdentity(t *testing.T) {
	fixture := newIdentityFixture(t)
	identity := CommitIdentity{Name: "Ann Work", Email: "ann@acme.example"}
	if err := fixture.service.SaveAccountIdentity(fixture.work, identity); err != nil {
		t.Fatal(err)
	}
	account, _ := fixture.service.store.savedAccountByID(fixture.work)
	if _, err := fixture.service.SaveAccount(AccountRequest{ID: fixture.work, Provider: ProviderGitea, SiteURL: account.SiteURL, Token: "work-token"}); err != nil {
		t.Fatal(err)
	}
	if account, _ := fixture.service.store.savedAccountByID(fixture.work); account.Identity != identity {
		t.Errorf("identity = %+v", account.Identity)
	}
}

func TestProjectAccountsTellTheCommitEmailOfEachProject(t *testing.T) {
	fixture := newIdentityFixture(t)
	gittest.Run(t, fixture.folder, "config", "user.email", "me@home.example")
	if err := fixture.service.SaveAccountIdentity(fixture.work, CommitIdentity{Email: "ann@acme.example"}); err != nil {
		t.Fatal(err)
	}
	accounts := fixture.service.ProjectAccounts()
	if len(accounts) != 1 || accounts[0].CommitEmail != "me@home.example" || accounts[0].Used.Email != "ann@acme.example" {
		t.Fatalf("accounts = %+v", accounts)
	}
}

func TestCleansTheIdentity(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), "id_ed25519")
	for _, path := range []string{keyPath, keyPath + ".pub"} {
		if err := os.WriteFile(path, []byte("key"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name     string
		identity CommitIdentity
		want     CommitIdentity
		failure  string
	}{
		{name: "trimmed", identity: CommitIdentity{Name: " Ann ", Email: " ann@acme.example "}, want: CommitIdentity{Name: "Ann", Email: "ann@acme.example"}},
		{name: "a key", identity: CommitIdentity{SSHKey: keyPath}, want: CommitIdentity{SSHKey: keyPath}},
		{name: "an email without @", identity: CommitIdentity{Email: "ann"}, failure: "@"},
		{name: "a line break", identity: CommitIdentity{Name: "Ann\nBob"}, failure: "line breaks"},
		{name: "a public key", identity: CommitIdentity{SSHKey: keyPath + ".pub"}, failure: ".pub"},
		{name: "a missing key", identity: CommitIdentity{SSHKey: keyPath + "_missing"}, failure: "does not exist"},
		{name: "a relative key", identity: CommitIdentity{SSHKey: "id_ed25519"}, failure: "full path"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			cleaned, err := cleanIdentity(testCase.identity)
			if testCase.failure != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.failure) {
					t.Fatalf("error = %v, want %q", err, testCase.failure)
				}
				return
			}
			if err != nil || cleaned != testCase.want {
				t.Fatalf("cleaned = %+v, %v", cleaned, err)
			}
		})
	}
}

func TestSuggestsTheIdentityGiteaGives(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, object{"login": "ann", "full_name": "Ann Work", "email": "ann@acme.example"})
	}))
	t.Cleanup(server.Close)
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
	accountID := connectGitea(t, service, server, "ann")
	identity, err := service.SuggestIdentity(accountID)
	if err != nil || identity != (CommitIdentity{Name: "Ann Work", Email: "ann@acme.example"}) {
		t.Fatalf("identity = %+v, %v", identity, err)
	}
}
