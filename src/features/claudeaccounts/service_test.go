package claudeaccounts

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type memorySettings struct{ values map[string]string }

func (settings *memorySettings) Get(key string) (string, bool, error) {
	value, found := settings.values[key]
	return value, found, nil
}

func (settings *memorySettings) Set(key string, value string) error {
	settings.values[key] = value
	return nil
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	service := NewService(&memorySettings{values: map[string]string{}}, filepath.Join(t.TempDir(), ".claude"))
	service.home = t.TempDir()
	return service
}

func TestAnAddedAccountGetsAFolderOfItsOwn(t *testing.T) {
	service := newTestService(t)
	if service.Configured() {
		t.Fatal("configured with one account")
	}
	work, err := service.Add("  Work  ")
	if err != nil {
		t.Fatal(err)
	}
	if work.Name != "Work" || work.Directory != filepath.Join(service.home, ".claude-work") {
		t.Fatalf("account = %+v", work)
	}
	if information, err := os.Stat(work.Directory); err != nil || !information.IsDir() {
		t.Fatalf("folder: %v", err)
	}
	if !service.Configured() || service.Directory(work.Identifier) != work.Directory ||
		service.Directory(HomeAccount) != "" || service.Directory("") != "" {
		t.Fatal("the folders of the accounts are wrong")
	}
	if _, err := service.Add("work"); err == nil {
		t.Fatal("two accounts share a name")
	}
	accounts, _ := service.List()
	if len(accounts) != 2 || accounts[0].Identifier != HomeAccount || accounts[0].Name != "Default" || !accounts[0].Default {
		t.Fatalf("accounts = %+v", accounts)
	}
	if directories := service.Directories(); len(directories) != 2 || directories[1] != work.Directory {
		t.Fatalf("directories = %v", directories)
	}
}

func TestTheDefaultAccountRunsTheProjectsThatChoseNone(t *testing.T) {
	service := newTestService(t)
	work, _ := service.Add("Work")
	if service.Resolve("") != HomeAccount || !service.IsDefault("") {
		t.Fatal("the home account is not the default at first")
	}
	if err := service.SetDefault(work.Identifier); err != nil {
		t.Fatal(err)
	}
	if service.Resolve("") != work.Identifier || service.Resolve("gone") != work.Identifier {
		t.Fatal("a project without an account does not run with the default one")
	}
	if service.Resolve(HomeAccount) != HomeAccount {
		t.Fatal("a project that chose the home account left it")
	}
	if service.IsDefault("") || !service.IsDefault(work.Identifier) {
		t.Fatal("the sessions of the default account are not told")
	}
	accounts, _ := service.List()
	if accounts[0].Default || !accounts[1].Default {
		t.Fatalf("accounts = %+v", accounts)
	}
	if err := service.SetDefault("gone"); err == nil {
		t.Fatal("an account that does not exist became the default")
	}
}

func TestEveryAccountButTheLastIsRemoved(t *testing.T) {
	service := newTestService(t)
	work, _ := service.Add("Work")
	if err := service.Rename(HomeAccount, "Personal"); err != nil {
		t.Fatal(err)
	}
	if err := service.Rename(work.Identifier, "Personal"); err == nil {
		t.Fatal("two accounts share a name")
	}
	if err := service.Remove(HomeAccount); err != nil {
		t.Fatal(err)
	}
	accounts, _ := service.List()
	if len(accounts) != 1 || accounts[0].Identifier != work.Identifier || !accounts[0].Default {
		t.Fatalf("accounts = %+v", accounts)
	}
	// Its conversations still resume.
	if directories := service.Directories(); directories[0] != service.homeDirectory {
		t.Fatalf("directories = %v", directories)
	}
	if service.Resolve("") != work.Identifier {
		t.Fatal("the remaining account is not the default")
	}
	if err := service.Remove(work.Identifier); err == nil {
		t.Fatal("the last account was removed")
	}
	// The folder of a removed account stays: a new one gets another.
	other, _ := service.Add("Other")
	_ = service.Remove(work.Identifier)
	again, _ := service.Add("Work")
	if again.Directory != filepath.Join(service.home, ".claude-work-2") || other.Directory == again.Directory {
		t.Fatalf("directory = %q", again.Directory)
	}
}

func TestEachAccountSignsInFromItsBrowser(t *testing.T) {
	service := newTestService(t)
	work, _ := service.Add("Work")
	if err := service.SetBrowser(work.Identifier, "Google Chrome"); err != nil {
		t.Fatal(err)
	}
	if err := service.SetBrowser(HomeAccount, "Safari"); err != nil {
		t.Fatal(err)
	}
	accounts, _ := service.List()
	if accounts[0].Browser != "Safari" || accounts[1].Browser != "Google Chrome" {
		t.Fatalf("accounts = %+v", accounts)
	}
}

func TestTheSignInOpensItsLinksInTheBrowserChosen(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("the browser cannot be chosen here")
	}
	environment, err := browserEnvironment("Google Chrome")
	if err != nil {
		t.Fatal(err)
	}
	folder := strings.SplitN(environment["PATH"], string(os.PathListSeparator), 2)[0]
	name := "open"
	if runtime.GOOS == "linux" {
		name = "xdg-open"
	}
	script, err := os.ReadFile(filepath.Join(folder, name))
	if err != nil || !strings.Contains(string(script), "'Google Chrome'") {
		t.Fatalf("script = %q, %v", script, err)
	}
	if environment, _ := browserEnvironment(""); environment != nil {
		t.Fatalf("the default browser changed the environment: %v", environment)
	}
}
