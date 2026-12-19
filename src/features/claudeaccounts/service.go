// Package claudeaccounts keeps the Claude accounts the user signs Claude Code
// in with, such as a personal and a work subscription. Each account is a
// configuration folder of Claude Code, which it reads from CLAUDE_CONFIG_DIR:
// its sign-in, settings and transcripts stay apart from the others.
package claudeaccounts

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// accountsSettingKey stores the accounts the user added.
	accountsSettingKey = "claude.accounts"
	// defaultNameSettingKey stores the name the user gave the default account.
	defaultNameSettingKey = "claude.accounts.defaultName"
	// defaultBrowserSettingKey stores the browser the default account signs
	// in from.
	defaultBrowserSettingKey = "claude.accounts.defaultBrowser"
	// defaultName names the default account until the user renames it.
	defaultName = "Default"
	// configurationVariable points Claude Code to the folder of an account.
	configurationVariable = "CLAUDE_CONFIG_DIR"
	// claudeExecutable is the command line of Claude Code.
	claudeExecutable = "claude"
	// statusTimeout bounds how long Claude Code may take to tell its sign-in.
	statusTimeout = 15 * time.Second
	// maximumName bounds the name of an account.
	maximumName = 40
	// folderMode is the mode of the folder made for a new account.
	folderMode = 0o700
)

// folderNameCharacters are those kept from the name of an account to name
// its folder.
var folderNameCharacters = regexp.MustCompile(`[^a-z0-9]+`)

// Account is a Claude account: a configuration folder of Claude Code. The
// default one, whose identifier is empty, is the folder Claude Code uses
// when no account is chosen.
type Account struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	// Directory is the configuration folder of Claude Code for the account.
	Directory string `json:"directory"`
	// Browser is the browser the account signs in from, such as the one
	// signed in to its Claude account; empty for the default browser.
	Browser string `json:"browser"`
}

// Status is where an account stands with Claude Code.
type Status struct {
	SignedIn bool `json:"signedIn"`
	// Email is the address the account signed in with, when Claude Code
	// tells it.
	Email string `json:"email"`
}

// SettingsStore keeps the accounts.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// LoginTerminals start the terminal Claude Code signs an account in from,
// which the user follows.
type LoginTerminals interface {
	StartLogin(terminalID string, title string, command []string, environment map[string]string) error
}

// Service keeps the Claude accounts.
type Service struct {
	mutex    sync.Mutex
	settings SettingsStore
	// defaultDirectory is the folder Claude Code uses with no account chosen.
	defaultDirectory string
	// home is where the folders of new accounts are made.
	home      string
	terminals LoginTerminals
}

// NewService keeps the accounts in the settings. The default account is the
// folder given, the one Claude Code reads without CLAUDE_CONFIG_DIR.
func NewService(settings SettingsStore, defaultDirectory string) *Service {
	home, _ := os.UserHomeDir()
	return &Service{settings: settings, defaultDirectory: defaultDirectory, home: home}
}

// UseLoginTerminals gives the service the terminals sign-ins run in.
func (service *Service) UseLoginTerminals(terminals LoginTerminals) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.terminals = terminals
}

// List returns the default account first, then those the user added.
func (service *Service) List() ([]Account, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	added, err := service.added()
	if err != nil {
		return nil, err
	}
	return append([]Account{service.defaultAccount()}, added...), nil
}

// Configured reports whether the user added an account besides the default
// one: only then is there a choice to show.
func (service *Service) Configured() bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	added, err := service.added()
	return err == nil && len(added) > 0
}

// Add makes an account with its own folder, named after it, in the home
// folder. Claude Code signs it in on the first run, or through Login.
func (service *Service) Add(name string) (Account, error) {
	name, err := validName(name)
	if err != nil {
		return Account{}, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	added, err := service.added()
	if err != nil {
		return Account{}, err
	}
	if service.nameTaken(added, name, "") {
		return Account{}, failures.New(failures.KindConflict, "an account already has this name")
	}
	directory := service.freeDirectory(added, name)
	if err := os.MkdirAll(directory, folderMode); err != nil {
		return Account{}, fmt.Errorf("making the folder of the account: %w", err)
	}
	account := Account{Identifier: domain.NewIdentifier(), Name: name, Directory: directory}
	return account, service.save(append(added, account))
}

// Rename names an account; the default one too.
func (service *Service) Rename(identifier string, name string) error {
	name, err := validName(name)
	if err != nil {
		return err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	added, err := service.added()
	if err != nil {
		return err
	}
	if service.nameTaken(added, name, identifier) {
		return failures.New(failures.KindConflict, "an account already has this name")
	}
	if identifier == "" {
		return service.settings.Set(defaultNameSettingKey, name)
	}
	position := slices.IndexFunc(added, func(account Account) bool { return account.Identifier == identifier })
	if position < 0 {
		return failures.New(failures.KindNotFound, "this account no longer exists")
	}
	added[position].Name = name
	return service.save(added)
}

// SetBrowser chooses the browser an account signs in from; empty for the
// default browser.
func (service *Service) SetBrowser(identifier string, browser string) error {
	browser = strings.TrimSpace(browser)
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if identifier == "" {
		return service.settings.Set(defaultBrowserSettingKey, browser)
	}
	added, err := service.added()
	if err != nil {
		return err
	}
	position := slices.IndexFunc(added, func(account Account) bool { return account.Identifier == identifier })
	if position < 0 {
		return failures.New(failures.KindNotFound, "this account no longer exists")
	}
	added[position].Browser = browser
	return service.save(added)
}

// Remove forgets an account. Its folder stays, with its sign-in and its
// conversations; the projects that used it go back to the default account.
func (service *Service) Remove(identifier string) error {
	if identifier == "" {
		return failures.New(failures.KindInvalidInput, "the default account cannot be removed")
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	added, err := service.added()
	if err != nil {
		return err
	}
	return service.save(slices.DeleteFunc(added, func(account Account) bool { return account.Identifier == identifier }))
}

// Directory returns the folder of an account; empty for the default one and
// for an account that no longer exists, which Claude Code then replaces with
// its default folder.
func (service *Service) Directory(identifier string) string {
	if identifier == "" {
		return ""
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	added, err := service.added()
	if err != nil {
		return ""
	}
	for _, account := range added {
		if account.Identifier == identifier {
			return account.Directory
		}
	}
	return ""
}

// Directories returns the folders of every account, the default one first.
func (service *Service) Directories() []string {
	accounts, err := service.List()
	if err != nil {
		return []string{service.defaultDirectory}
	}
	directories := make([]string, 0, len(accounts))
	for _, account := range accounts {
		directories = append(directories, account.Directory)
	}
	return directories
}

// Status asks Claude Code whether an account is signed in, and with which
// address.
func (service *Service) Status(identifier string) (Status, error) {
	executable, err := executablelookup.Find(claudeExecutable)
	if err != nil {
		return Status{}, failures.New(failures.KindExecutableMissing, "Claude Code is not installed on this computer")
	}
	ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "auth", "status", "--json")
	command.Env = append(os.Environ(), service.environment(identifier)...)
	// Claude Code exits with an error when the account is not signed in, yet
	// still tells it.
	output, _ := command.Output()
	var answer struct {
		LoggedIn bool   `json:"loggedIn"`
		Email    string `json:"email"`
	}
	if err := json.Unmarshal(output, &answer); err != nil {
		return Status{}, failures.New(failures.KindConflict, "Claude Code did not tell whether the account is signed in")
	}
	return Status{SignedIn: answer.LoggedIn, Email: answer.Email}, nil
}

// Login signs an account in to Claude Code, in a terminal the user follows.
func (service *Service) Login(identifier string, terminalID string) error {
	executable, err := executablelookup.Find(claudeExecutable)
	if err != nil {
		return failures.New(failures.KindExecutableMissing, "Claude Code is not installed on this computer")
	}
	accounts, err := service.List()
	if err != nil {
		return err
	}
	position := slices.IndexFunc(accounts, func(account Account) bool { return account.Identifier == identifier })
	if position < 0 {
		return failures.New(failures.KindNotFound, "this account no longer exists")
	}
	service.mutex.Lock()
	terminals := service.terminals
	service.mutex.Unlock()
	if terminals == nil {
		return failures.New(failures.KindConflict, "sign-ins cannot run yet")
	}
	environment, err := browserEnvironment(accounts[position].Browser)
	if err != nil {
		return err
	}
	if environment == nil {
		environment = map[string]string{}
	}
	if directory := service.Directory(identifier); directory != "" {
		environment[configurationVariable] = directory
	}
	return terminals.StartLogin(terminalID, "Sign in to Claude ("+accounts[position].Name+")",
		[]string{executable, "auth", "login"}, environment)
}

// environment points Claude Code to the folder of an account; nothing for
// the default one.
func (service *Service) environment(identifier string) []string {
	if directory := service.Directory(identifier); directory != "" {
		return []string{configurationVariable + "=" + directory}
	}
	return nil
}

func (service *Service) defaultAccount() Account {
	name, found, err := service.settings.Get(defaultNameSettingKey)
	if err != nil || !found || strings.TrimSpace(name) == "" {
		name = defaultName
	}
	browser, _, _ := service.settings.Get(defaultBrowserSettingKey)
	return Account{Name: name, Directory: service.defaultDirectory, Browser: browser}
}

func (service *Service) added() ([]Account, error) {
	value, found, err := service.settings.Get(accountsSettingKey)
	if err != nil {
		return nil, err
	}
	accounts := []Account{}
	if found {
		_ = json.Unmarshal([]byte(value), &accounts)
	}
	return accounts, nil
}

func (service *Service) save(accounts []Account) error {
	encoded, err := json.Marshal(accounts)
	if err != nil {
		return err
	}
	return service.settings.Set(accountsSettingKey, string(encoded))
}

// nameTaken reports whether another account than the one given has the name.
func (service *Service) nameTaken(added []Account, name string, except string) bool {
	for _, account := range append([]Account{service.defaultAccount()}, added...) {
		if account.Identifier != except && strings.EqualFold(account.Name, name) {
			return true
		}
	}
	return false
}

// freeDirectory names the folder of a new account after it, such as
// ~/.claude-work, one no account holds yet.
func (service *Service) freeDirectory(added []Account, name string) string {
	slug := strings.Trim(folderNameCharacters.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if slug == "" {
		slug = "account"
	}
	taken := func(directory string) bool {
		if directory == service.defaultDirectory {
			return true
		}
		for _, account := range added {
			if account.Directory == directory {
				return true
			}
		}
		_, err := os.Stat(directory)
		return err == nil
	}
	directory := filepath.Join(service.home, ".claude-"+slug)
	for number := 2; taken(directory); number++ {
		directory = filepath.Join(service.home, fmt.Sprintf(".claude-%s-%d", slug, number))
	}
	return directory
}

func validName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return "", failures.New(failures.KindInvalidInput, "name the account")
	case len([]rune(name)) > maximumName:
		return "", failures.New(failures.KindInvalidInput, "the name of an account holds at most 40 characters")
	}
	return name, nil
}
