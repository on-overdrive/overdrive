package reviews

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// accessLifetime is how long what an account may do is kept.
	accessLifetime = 10 * time.Minute
	// parallelAccountReadings bounds the projects whose account is looked for
	// at the same time.
	parallelAccountReadings = 4
)

// ProjectAccount is the account of a project whose server has several.
type ProjectAccount struct {
	ProjectID  string     `json:"projectId"`
	Repository Repository `json:"repository"`
	// ChosenID is the account the user chose, empty when it is automatic.
	ChosenID string `json:"chosenId"`
	// Used is the account in use, chosen or found.
	Used AccountOption `json:"used"`
	// Options are the accounts the project may use.
	Options []AccountOption `json:"options"`
	// CommitEmail is the email git commits with in the project.
	CommitEmail string `json:"commitEmail"`
}

// AccountOption is an account a project may use.
type AccountOption struct {
	ID    string `json:"id"`
	Login string `json:"login"`
	// Email is the email of its identity, empty when it has none.
	Email string `json:"email"`
}

// accountChoice is the account used for a repository.
type accountChoice struct {
	connection
	// chosen tells that the user chose it, rather than Overdrive.
	chosen bool
	// among are the accounts it was taken from.
	among []signedInAccount
}

// signedInAccount is an account with its login, or why it cannot be read.
type signedInAccount struct {
	connection
	login string
	err   error
}

// accessCache keeps what the accounts may do with the repositories.
type accessCache struct {
	mutex   sync.Mutex
	entries map[string]cachedAccess
}

type cachedAccess struct {
	access    repositoryAccess
	expiresAt time.Time
}

// read gives what is kept under a key, else asks. A failure is not kept.
func (cache *accessCache) read(key string, ask func() (repositoryAccess, error)) repositoryAccess {
	cache.mutex.Lock()
	cached, found := cache.entries[key]
	cache.mutex.Unlock()
	if found && time.Now().Before(cached.expiresAt) {
		return cached.access
	}
	access, err := ask()
	if err != nil {
		return accessNone
	}
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	if cache.entries == nil {
		cache.entries = map[string]cachedAccess{}
	}
	cache.entries[key] = cachedAccess{access: access, expiresAt: time.Now().Add(accessLifetime)}
	return access
}

func (cache *accessCache) forget() {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	cache.entries = nil
}

// loginOf is the login of an account, read once.
func (service *Service) loginOf(account connection) (string, error) {
	if login := service.store.knownLogin(account); login != "" {
		return login, nil
	}
	return service.readLogin(account)
}

// readLogin asks the server for the login of an account, and keeps it.
func (service *Service) readLogin(account connection) (string, error) {
	client, err := service.clientOf(account)
	if err != nil {
		return "", err
	}
	login, err := client.account()
	if err != nil {
		return "", err
	}
	return login, service.store.keepLogin(account, login)
}

// signIn reads the login of each account and keeps every login of a server
// once, as a command line tool often lends an account saved with a token. A
// lent login that does not work is left out when its server has a saved
// account: the user did not ask for it.
func (service *Service) signIn(accounts []connection) []signedInAccount {
	signedIn := []signedInAccount{}
	for _, account := range accounts {
		login, err := service.loginOf(account)
		redundant := slices.ContainsFunc(signedIn, func(other signedInAccount) bool {
			if other.host() != account.host() || other.Provider != account.Provider {
				return false
			}
			if err != nil {
				return account.borrowed && !other.borrowed
			}
			return other.err == nil && strings.EqualFold(other.login, login)
		})
		if !redundant {
			signedIn = append(signedIn, signedInAccount{connection: account, login: login, err: err})
		}
	}
	return signedIn
}

// accountFor is the account to use for the repository of a project, nil when
// no account is on its host. With several, it is the one the user chose for
// the project, else the owner of the repository, else the one with the most
// access to it, the first of them when they are equal.
func (service *Service) accountFor(projectID string, repository Repository) (*accountChoice, error) {
	accounts, err := service.store.connections(repository.Host)
	if err != nil || len(accounts) == 0 {
		return nil, err
	}
	if len(accounts) == 1 {
		return &accountChoice{connection: accounts[0]}, nil
	}
	among := service.signIn(accounts)
	if chosenID := service.store.setting(projectAccountKeyPrefix + projectID); projectID != "" && chosenID != "" {
		for _, account := range accounts {
			if account.ID == chosenID {
				return &accountChoice{connection: account, chosen: true, among: among}, nil
			}
		}
	}
	return &accountChoice{connection: service.automaticAccount(among, repository), among: among}, nil
}

// automaticAccount finds the account a repository belongs to, among one or
// more.
func (service *Service) automaticAccount(among []signedInAccount, repository Repository) connection {
	for _, account := range among {
		if account.err == nil && strings.EqualFold(account.login, repository.Owner) {
			return account.connection
		}
	}
	best, bestAccess := among[0].connection, accessNone
	if len(among) == 1 {
		return best
	}
	for _, account := range among {
		access := service.accesses.read(account.token+"\n"+hostedRepositoryKey(repository), func() (repositoryAccess, error) {
			client, err := service.clientOf(account.connection)
			if err != nil {
				return accessNone, err
			}
			return client.access(repository)
		})
		if access > bestAccess {
			best, bestAccess = account.connection, access
		}
	}
	return best
}

// loginAmongSeveral is the login of the account used, empty when the server
// has no other account to mistake it for.
func (choice accountChoice) loginAmongSeveral() string {
	if len(choice.among) < 2 {
		return ""
	}
	return choice.option().Login
}

func (choice accountChoice) option() AccountOption {
	for _, account := range choice.among {
		if account.ID == choice.ID {
			return AccountOption{ID: account.ID, Login: account.login, Email: account.Identity.Email}
		}
	}
	return AccountOption{ID: choice.ID, Login: choice.Login, Email: choice.Identity.Email}
}

// ProjectAccounts tells which account each project uses, for the projects
// whose server has several.
func (service *Service) ProjectAccounts() []ProjectAccount {
	found := []ProjectAccount{}
	var mutex sync.Mutex
	var workers sync.WaitGroup
	slots := make(chan struct{}, parallelAccountReadings)
	for projectID, folder := range service.projects.ProjectFolders() {
		workers.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			if account, several := service.projectAccount(projectID, folder); several {
				mutex.Lock()
				defer mutex.Unlock()
				found = append(found, account)
			}
		})
	}
	workers.Wait()
	slices.SortFunc(found, func(left ProjectAccount, right ProjectAccount) int {
		return strings.Compare(left.ProjectID, right.ProjectID)
	})
	return found
}

func (service *Service) projectAccount(projectID string, folder string) (ProjectAccount, bool) {
	repository, err := remoteRepository(context.Background(), folder)
	if err != nil {
		return ProjectAccount{}, false
	}
	choice, err := service.accountFor(projectID, repository)
	if err != nil || choice == nil || len(choice.among) < 2 {
		return ProjectAccount{}, false
	}
	repository.Provider = choice.Provider
	account := ProjectAccount{
		ProjectID: projectID, Repository: repository, Used: choice.option(), Options: []AccountOption{},
		CommitEmail: effectiveCommitEmail(context.Background(), folder),
	}
	if choice.chosen {
		account.ChosenID = choice.ID
	}
	for _, option := range choice.among {
		account.Options = append(account.Options, AccountOption{ID: option.ID, Login: option.login, Email: option.Identity.Email})
	}
	return account, true
}

// SetProjectAccount chooses the account of a project; empty goes back to the
// one Overdrive finds. The identity of a chosen account is written in the
// repository of the project, and going back to automatic puts back the
// values it replaced.
func (service *Service) SetProjectAccount(projectID string, accountID string) error {
	if projectID == "" {
		return failures.New(failures.KindInvalidInput, "choose a project")
	}
	if err := service.store.settings.Set(projectAccountKeyPrefix+projectID, accountID); err != nil {
		return err
	}
	return service.applyProjectIdentity(projectID)
}

// SaveAccount adds or changes an account on GitHub, GitLab or Gitea.
func (service *Service) SaveAccount(request AccountRequest) (GitAccount, error) {
	saved, err := service.store.saveAccount(request)
	if err != nil {
		return GitAccount{}, err
	}
	service.accountsChanged()
	hasToken := service.store.secret(accountTokenName(saved.ID)) != ""
	return GitAccount{
		ID: saved.ID, Provider: saved.Provider, SiteURL: saved.SiteURL, Login: saved.Login,
		HasToken: hasToken, Identity: saved.Identity,
	}, nil
}

// RemoveAccount forgets an account and its token. The projects that chose it
// go back to the account Overdrive finds, and their repositories get back the
// git settings its identity replaced.
func (service *Service) RemoveAccount(accountID string) error {
	choosing := service.projectsChoosing(accountID)
	if err := service.store.removeAccount(accountID); err != nil {
		return err
	}
	service.accountsChanged()
	var failed []error
	for projectID := range choosing {
		failed = append(failed, service.SetProjectAccount(projectID, ""))
	}
	return errors.Join(failed...)
}

// accountsChanged drops what was read with the previous accounts, and reads
// the board again.
func (service *Service) accountsChanged() {
	service.accesses.forget()
	service.watcher.forget()
	service.watcher.wake()
}

// TestAccount returns the login of an account: a saved one, or the one a
// command line tool lends.
func (service *Service) TestAccount(accountID string) (string, error) {
	service.store.forgetLentTokens()
	accounts, err := service.store.connections("")
	if err != nil {
		return "", err
	}
	for _, account := range accounts {
		if account.ID == accountID {
			return service.readLogin(account)
		}
	}
	return "", failures.New(failures.KindNotFound, "no token is saved for this account, and no command line tool is logged in")
}
