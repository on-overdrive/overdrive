package reviews

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// gitAccountsKey keeps the list of the accounts, without their tokens.
	gitAccountsKey = "reviews.accounts"
	// projectAccountKeyPrefix keeps the account chosen for a project.
	projectAccountKeyPrefix = "reviews.account.project."
)

// Accounts lent by the command line tools, on the public sites. They are
// never saved.
const (
	gitHubCLIAccountID = "github.cli"
	gitLabCLIAccountID = "gitlab.cli"
)

// GitAccount is an account on a server hosting repositories, without its
// token.
type GitAccount struct {
	ID string `json:"id"`
	// Provider is github, gitlab or gitea.
	Provider string `json:"provider"`
	// SiteURL is empty for github.com and gitlab.com.
	SiteURL string `json:"siteUrl"`
	// Login is the name of the account, empty until it was read once.
	Login string `json:"login"`
	// HasToken is false for an account whose token a command line tool lends.
	HasToken bool `json:"hasToken"`
	// Identity is who the projects using the account commit as.
	Identity CommitIdentity `json:"identity"`
}

// AccountRequest adds an account, or changes the one named by ID. An empty
// token keeps the saved one.
type AccountRequest struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	SiteURL  string `json:"siteUrl"`
	Token    string `json:"token"`
}

// savedAccount is an account as the settings keep it.
type savedAccount struct {
	ID       string         `json:"id"`
	Provider string         `json:"provider"`
	SiteURL  string         `json:"siteUrl"`
	Login    string         `json:"login"`
	Identity CommitIdentity `json:"identity,omitzero"`
}

// connection is an account with the token that opens it.
type connection struct {
	savedAccount
	token string
	// borrowed tells that a command line tool lent the token: the account
	// behind it may change at any time.
	borrowed bool
}

// host is the lower case host name of the server of the account.
func (account savedAccount) host() string {
	return hostNameOf(account.address())
}

// address is the site of the account, the public one when none is set.
func (account savedAccount) address() string {
	switch {
	case account.SiteURL != "":
		return account.SiteURL
	case account.Provider == ProviderGitHub:
		return "https://" + gitHubPublicHost
	case account.Provider == ProviderGitLab:
		return gitLabPublicSite
	}
	return ""
}

// lendsToken tells the providers whose command line tool can lend a token.
func lendsToken(provider string) bool {
	return provider == ProviderGitHub || provider == ProviderGitLab
}

// accountTokenName names the secret of an account. The connections saved when
// each service had only one take the name of their provider as ID, so their
// token stays where it was.
func accountTokenName(accountID string) string {
	return "reviews." + accountID + ".token"
}

// savedAccounts lists the saved accounts. Until the list is written, it is
// made of the single connection each service used to have.
func (store *credentialStore) savedAccounts() ([]savedAccount, error) {
	raw, found, err := store.settings.Get(gitAccountsKey)
	if err != nil {
		return nil, fmt.Errorf("reading the accounts: %w", err)
	}
	if !found {
		return store.formerAccounts(), nil
	}
	accounts := []savedAccount{}
	if err := json.Unmarshal([]byte(raw), &accounts); err != nil {
		return nil, fmt.Errorf("reading the accounts: %w", err)
	}
	return accounts, nil
}

// formerAccounts are the connections saved when each service had only one.
func (store *credentialStore) formerAccounts() []savedAccount {
	accounts := []savedAccount{}
	for _, former := range []struct{ provider, siteKey string }{
		{ProviderGitHub, gitHubEnterpriseKey},
		{ProviderGitLab, gitLabSiteKey},
		{ProviderGitea, giteaSiteKey},
	} {
		siteURL := store.setting(former.siteKey)
		if siteURL == "" && (former.provider == ProviderGitea || store.secret(accountTokenName(former.provider)) == "") {
			continue
		}
		accounts = append(accounts, savedAccount{ID: former.provider, Provider: former.provider, SiteURL: siteURL})
	}
	return accounts
}

// changeAccounts writes the list a change gives, one change at a time.
func (store *credentialStore) changeAccounts(change func(accounts []savedAccount) ([]savedAccount, error)) error {
	store.accountsMutex.Lock()
	defer store.accountsMutex.Unlock()
	accounts, err := store.savedAccounts()
	if err != nil {
		return err
	}
	if accounts, err = change(accounts); err != nil {
		return err
	}
	encoded, err := json.Marshal(accounts)
	if err != nil {
		return fmt.Errorf("saving the accounts: %w", err)
	}
	return store.settings.Set(gitAccountsKey, string(encoded))
}

// saveAccount adds or changes an account and returns it.
func (store *credentialStore) saveAccount(request AccountRequest) (savedAccount, error) {
	if !isForge(request.Provider) {
		return savedAccount{}, failures.New(failures.KindInvalidInput, "unknown service "+request.Provider)
	}
	siteURL, err := accountSite(request.Provider, request.SiteURL)
	if err != nil {
		return savedAccount{}, err
	}
	token := strings.TrimSpace(request.Token)
	saved := savedAccount{ID: request.ID, Provider: request.Provider, SiteURL: siteURL}
	err = store.changeAccounts(func(accounts []savedAccount) ([]savedAccount, error) {
		if request.ID == "" {
			// On the public sites, the login of the command line tool is
			// already an account of its own.
			if token == "" && (siteURL == "" || !lendsToken(request.Provider)) {
				return nil, failures.New(failures.KindInvalidInput, "enter the token of the account")
			}
			saved.ID = domain.NewIdentifier()
			accounts = append(accounts, saved)
		} else {
			position := slices.IndexFunc(accounts, func(account savedAccount) bool { return account.ID == request.ID })
			if position < 0 || accounts[position].Provider != request.Provider {
				return nil, failures.New(failures.KindNotFound, "the account was removed")
			}
			previous := accounts[position]
			if token == "" {
				// A token is only ever sent to the server it was entered for.
				if previous.host() != saved.host() && store.secret(accountTokenName(saved.ID)) != "" {
					return nil, failures.New(failures.KindInvalidInput, "enter a token for the new address")
				}
				if previous.host() == saved.host() {
					saved.Login = previous.Login
				}
			}
			saved.Identity = previous.Identity
			accounts[position] = saved
		}
		if token != "" {
			if err := store.secrets.Set(accountTokenName(saved.ID), token); err != nil {
				return nil, err
			}
		}
		return accounts, nil
	})
	return saved, err
}

// accountSite is the address to save, empty for github.com and gitlab.com.
func accountSite(provider string, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		if provider == ProviderGitea {
			return "", failures.New(failures.KindInvalidInput, "enter the address of the Gitea site")
		}
		return "", nil
	}
	siteURL, err := normalizeSiteURL(raw)
	if err != nil {
		return "", err
	}
	if lendsToken(provider) && hostNameOf(siteURL) == (savedAccount{Provider: provider}).host() {
		return "", nil
	}
	return siteURL, nil
}

// removeAccount forgets an account and its token.
func (store *credentialStore) removeAccount(accountID string) error {
	return store.changeAccounts(func(accounts []savedAccount) ([]savedAccount, error) {
		position := slices.IndexFunc(accounts, func(account savedAccount) bool { return account.ID == accountID })
		if position < 0 {
			return accounts, nil
		}
		if err := store.secrets.Delete(accountTokenName(accountID)); err != nil {
			return nil, err
		}
		return slices.Delete(accounts, position, position+1), nil
	})
}

// connections are the accounts that can be used on a host, or on every host
// when it is empty: the saved ones, then the logins of the command line tools
// on the public sites. A Gitea account without its token is given too, so
// that the user learns it is missing.
func (store *credentialStore) connections(host string) ([]connection, error) {
	accounts, err := store.savedAccounts()
	if err != nil {
		return nil, err
	}
	found := []connection{}
	add := func(account savedAccount, token string, borrowed bool) {
		found = append(found, connection{savedAccount: account, token: token, borrowed: borrowed})
	}
	for _, account := range accounts {
		if host != "" && account.host() != strings.ToLower(host) {
			continue
		}
		if token := store.secret(accountTokenName(account.ID)); token != "" || !lendsToken(account.Provider) {
			add(account, token, false)
		} else if token := store.lentAccountToken(account); token != "" {
			add(account, token, true)
		}
	}
	for _, account := range []savedAccount{
		{ID: gitHubCLIAccountID, Provider: ProviderGitHub},
		{ID: gitLabCLIAccountID, Provider: ProviderGitLab},
	} {
		if host != "" && account.host() != strings.ToLower(host) {
			continue
		}
		token := store.lentAccountToken(account)
		known := slices.ContainsFunc(found, func(other connection) bool {
			return other.host() == account.host() && other.token == token
		})
		if token != "" && !known {
			add(account, token, true)
		}
	}
	return found, nil
}

// lentAccountToken is the token the command line tool of the provider holds
// for the server of an account.
func (store *credentialStore) lentAccountToken(account savedAccount) string {
	if account.Provider == ProviderGitHub {
		return store.lentToken(account.host(), store.cliToken)
	}
	return store.lentToken(account.address(), store.gitLabCLIToken)
}

// knownLogin is the login of an account when it was read before.
func (store *credentialStore) knownLogin(account connection) string {
	if !account.borrowed {
		return account.Login
	}
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.borrowedLogins[account.token]
}

// keepLogin remembers the login of an account. That of a lent token is kept
// by token and only in memory, as the tool may log in with another account.
func (store *credentialStore) keepLogin(account connection, login string) error {
	if account.borrowed {
		store.mutex.Lock()
		defer store.mutex.Unlock()
		if store.borrowedLogins == nil {
			store.borrowedLogins = map[string]string{}
		}
		store.borrowedLogins[account.token] = login
		return nil
	}
	if account.Login == login {
		return nil
	}
	return store.changeAccounts(func(accounts []savedAccount) ([]savedAccount, error) {
		for position := range accounts {
			// The token may have been replaced while the login was read.
			if accounts[position].ID == account.ID && store.secret(accountTokenName(account.ID)) == account.token {
				accounts[position].Login = login
			}
		}
		return accounts, nil
	})
}

// gitAccounts lists the saved accounts for the settings.
func (store *credentialStore) gitAccounts() []GitAccount {
	saved, _ := store.savedAccounts()
	accounts := make([]GitAccount, 0, len(saved))
	for _, account := range saved {
		accounts = append(accounts, GitAccount{
			ID: account.ID, Provider: account.Provider, SiteURL: account.SiteURL, Login: account.Login,
			HasToken: store.secret(accountTokenName(account.ID)) != "", Identity: account.Identity,
		})
	}
	return accounts
}

// commandLineTools tells which tools are installed to lend their login.
func commandLineTools() CommandLineTools {
	_, gitHubError := executablelookup.Find("gh")
	_, gitLabError := executablelookup.Find("glab")
	return CommandLineTools{GitHub: gitHubError == nil, GitLab: gitLabError == nil}
}

// lentToken is the token a command line tool lends for an address, kept a
// few minutes; that it has none is kept a few seconds.
func (store *credentialStore) lentToken(address string, read func(address string) string) string {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if cached, found := store.cliTokens[address]; found && time.Now().Before(cached.expiresAt) {
		return cached.token
	}
	token, lifetime := read(address), cliTokenLifetime
	if token == "" {
		lifetime = missingCLITokenLifetime
	}
	if store.cliTokens == nil {
		store.cliTokens = map[string]cliToken{}
	}
	store.cliTokens[address] = cliToken{token: token, expiresAt: time.Now().Add(lifetime)}
	return token
}

// forgetLentTokens asks the command line tools again, as the user may have
// just logged in.
func (store *credentialStore) forgetLentTokens() {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.cliTokens = nil
}
