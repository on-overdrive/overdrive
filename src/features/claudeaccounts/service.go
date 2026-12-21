// Package claudeaccounts keeps the Claude accounts the user signs Claude Code
// in with, such as a personal and a work subscription. Each account is a
// configuration folder of Claude Code, which it reads from CLAUDE_CONFIG_DIR:
// its sign-in, settings and transcripts stay apart from the others. One of
// them is the default account, that of the projects which chose none.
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
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// HomeAccount is the account of the folder Claude Code uses on its own,
// without CLAUDE_CONFIG_DIR, such as ~/.claude. A session recorded with no
// account ran with it.
const HomeAccount = "home"

const (
	// accountsSettingKey stores the accounts the user added.
	accountsSettingKey = "claude.accounts"
	// homeNameSettingKey stores the name the user gave the home account.
	homeNameSettingKey = "claude.accounts.defaultName"
	// homeBrowserSettingKey stores the browser the home account signs in from.
	homeBrowserSettingKey = "claude.accounts.defaultBrowser"
	// homeRemovedSettingKey tells that the user removed the home account.
	homeRemovedSettingKey = "claude.accounts.homeRemoved"
	// defaultSettingKey stores the default account.
	defaultSettingKey = "claude.accounts.default"
	// homeName names the home account until the user renames it.
	homeName = "Default"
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

// Account is a Claude account: a configuration folder of Claude Code.
type Account struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	// Directory is the configuration folder of Claude Code for the account.
	Directory string `json:"directory"`
	// Browser is the browser the account signs in from, such as the one
	// signed in to its Claude account; empty for the default browser.
	Browser string `json:"browser"`
	// Default tells the account of the projects which chose none.
	Default bool `json:"default"`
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
	// homeDirectory is the folder Claude Code uses without CLAUDE_CONFIG_DIR.
	homeDirectory string
	// home is where the folders of new accounts are made.
	home      string
	terminals LoginTerminals
}

// NewService keeps the accounts in the settings. The home account is the
// folder given, the one Claude Code reads without CLAUDE_CONFIG_DIR.
func NewService(settings SettingsStore, homeDirectory string) *Service {
	home, _ := os.UserHomeDir()
	return &Service{settings: settings, homeDirectory: homeDirectory, home: home}
}

// UseLoginTerminals gives the service the terminals sign-ins run in.
//
//wails:ignore
func (service *Service) UseLoginTerminals(terminals LoginTerminals) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.terminals = terminals
}

// List returns the accounts, the home one first unless removed, with the
// default one marked.
func (service *Service) List() ([]Account, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.list()
}

// Configured reports whether there is more than one account: only then is
// there a choice to show.
func (service *Service) Configured() bool {
	accounts, err := service.List()
	return err == nil && len(accounts) > 1
}

// Default returns the account of the projects which chose none.
func (service *Service) Default() string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.defaultIdentifier()
}

// SetDefault makes an account that of the projects which chose none.
func (service *Service) SetDefault(identifier string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if _, found := service.find(identifier); !found {
		return failures.New(failures.KindNotFound, "this account no longer exists")
	}
	return service.settings.Set(defaultSettingKey, identifier)
}

// Resolve returns the account a new session runs with when the given one is
// asked for: the default account in place of none, or of one that no longer
// exists.
func (service *Service) Resolve(identifier string) string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if _, found := service.find(identifier); found {
		return identifier
	}
	return service.defaultIdentifier()
}

// IsDefault reports whether a session recorded with the account given runs
// with the default account. A session recorded with none ran with the home
// account.
func (service *Service) IsDefault(sessionAccount string) bool {
	if sessionAccount == "" {
		sessionAccount = HomeAccount
	}
	return sessionAccount == service.Default()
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
	if service.nameTaken(name, "") {
		return Account{}, failures.New(failures.KindConflict, "an account already has this name")
	}
	added, err := service.added()
	if err != nil {
		return Account{}, err
	}
	directory := service.freeDirectory(added, name)
	if err := os.MkdirAll(directory, folderMode); err != nil {
		return Account{}, fmt.Errorf("making the folder of the account: %w", err)
	}
	account := Account{Identifier: domain.NewIdentifier(), Name: name, Directory: directory}
	return account, service.save(append(added, account))
}

// Rename names an account.
func (service *Service) Rename(identifier string, name string) error {
	name, err := validName(name)
	if err != nil {
		return err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.nameTaken(name, identifier) {
		return failures.New(failures.KindConflict, "an account already has this name")
	}
	return service.change(identifier, homeNameSettingKey, name, func(account *Account) { account.Name = name })
}

// SetBrowser chooses the browser an account signs in from; empty for the
// default browser.
func (service *Service) SetBrowser(identifier string, browser string) error {
	browser = strings.TrimSpace(browser)
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.change(identifier, homeBrowserSettingKey, browser, func(account *Account) { account.Browser = browser })
}

// Remove forgets an account; the last one stays. Its folder stays, with its
// sign-in and its conversations, which resume with it. The projects that
// used it go to the default account.
func (service *Service) Remove(identifier string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	accounts, err := service.list()
	if err != nil {
		return err
	}
	if len(accounts) <= 1 {
		return failures.New(failures.KindInvalidInput, "the last account cannot be removed")
	}
	if identifier == HomeAccount {
		return service.settings.Set(homeRemovedSettingKey, "true")
	}
	added, err := service.added()
	if err != nil {
		return err
	}
	return service.save(slices.DeleteFunc(added, func(account Account) bool { return account.Identifier == identifier }))
}

// Directory returns the folder Claude Code runs with for an account; empty
// for the home account, for a session recorded with none, and for an
// account that no longer exists, which Claude Code then replaces with its
// own folder.
func (service *Service) Directory(identifier string) string {
	if identifier == "" || identifier == HomeAccount {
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

// Directories returns the folders of every account, the home one first,
// even removed: its conversations still resume.
func (service *Service) Directories() []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	directories := []string{service.homeDirectory}
	added, err := service.added()
	if err != nil {
		return directories
	}
	for _, account := range added {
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
	process.HideConsoleWindow(command)
	command.Env = os.Environ()
	if directory := service.Directory(identifier); directory != "" {
		command.Env = append(command.Env, configurationVariable+"="+directory)
	}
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
	service.mutex.Lock()
	account, found := service.find(identifier)
	terminals := service.terminals
	service.mutex.Unlock()
	if !found {
		return failures.New(failures.KindNotFound, "this account no longer exists")
	}
	if terminals == nil {
		return failures.New(failures.KindConflict, "sign-ins cannot run yet")
	}
	environment, err := browserEnvironment(account.Browser)
	if err != nil {
		return err
	}
	if environment == nil {
		environment = map[string]string{}
	}
	if directory := service.Directory(identifier); directory != "" {
		environment[configurationVariable] = directory
	}
	return terminals.StartLogin(terminalID, "Sign in to Claude ("+account.Name+")",
		[]string{executable, "auth", "login"}, environment)
}

// list returns the accounts with the default one marked; the mutex is held.
func (service *Service) list() ([]Account, error) {
	added, err := service.added()
	if err != nil {
		return nil, err
	}
	accounts := []Account{}
	if !service.homeRemoved() {
		accounts = append(accounts, service.homeAccount())
	}
	accounts = append(accounts, added...)
	defaultIdentifier := defaultOf(accounts, service.storedDefault())
	for index := range accounts {
		accounts[index].Default = accounts[index].Identifier == defaultIdentifier
	}
	return accounts, nil
}

// defaultIdentifier returns the default account; the mutex is held.
func (service *Service) defaultIdentifier() string {
	accounts, err := service.list()
	if err != nil {
		return HomeAccount
	}
	return defaultOf(accounts, service.storedDefault())
}

// defaultOf is the account stored as the default when it still exists, else
// the first one.
func defaultOf(accounts []Account, stored string) string {
	for _, account := range accounts {
		if account.Identifier == stored {
			return stored
		}
	}
	if len(accounts) == 0 {
		return HomeAccount
	}
	return accounts[0].Identifier
}

func (service *Service) storedDefault() string {
	stored, found, err := service.settings.Get(defaultSettingKey)
	if err != nil || !found || stored == "" {
		return HomeAccount
	}
	return stored
}

// find returns an account that exists; the mutex is held.
func (service *Service) find(identifier string) (Account, bool) {
	accounts, err := service.list()
	if err != nil {
		return Account{}, false
	}
	for _, account := range accounts {
		if account.Identifier == identifier {
			return account, true
		}
	}
	return Account{}, false
}

// change changes an account: the home one through its setting, the others
// in the list. The mutex is held.
func (service *Service) change(identifier string, homeKey string, homeValue string, change func(*Account)) error {
	if _, found := service.find(identifier); !found {
		return failures.New(failures.KindNotFound, "this account no longer exists")
	}
	if identifier == HomeAccount {
		return service.settings.Set(homeKey, homeValue)
	}
	added, err := service.added()
	if err != nil {
		return err
	}
	for index := range added {
		if added[index].Identifier == identifier {
			change(&added[index])
		}
	}
	return service.save(added)
}

func (service *Service) homeRemoved() bool {
	removed, _, _ := service.settings.Get(homeRemovedSettingKey)
	return removed == "true"
}

func (service *Service) homeAccount() Account {
	name, found, err := service.settings.Get(homeNameSettingKey)
	if err != nil || !found || strings.TrimSpace(name) == "" {
		name = homeName
	}
	browser, _, _ := service.settings.Get(homeBrowserSettingKey)
	return Account{Identifier: HomeAccount, Name: name, Directory: service.homeDirectory, Browser: browser}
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
	for index := range accounts {
		// Default is worked out on each reading, never stored.
		accounts[index].Default = false
	}
	encoded, err := json.Marshal(accounts)
	if err != nil {
		return err
	}
	return service.settings.Set(accountsSettingKey, string(encoded))
}

// nameTaken reports whether another account than the one given has the
// name; the mutex is held.
func (service *Service) nameTaken(name string, except string) bool {
	accounts, err := service.list()
	if err != nil {
		return false
	}
	for _, account := range accounts {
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
		if directory == service.homeDirectory {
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
