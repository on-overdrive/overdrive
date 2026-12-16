package reviews

import (
	"context"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// Keys of the settings and of the secrets. The addresses of GitHub, GitLab and
// Gitea are only read, from when each had a single connection.
const (
	gitHubEnterpriseKey = "reviews.github.enterpriseUrl"
	gitLabSiteKey       = "reviews.gitlab.siteUrl"
	giteaSiteKey        = "reviews.gitea.siteUrl"
	jenkinsSiteKey      = "reviews.jenkins.siteUrl"
	jenkinsUserKey      = "reviews.jenkins.user"
	jenkinsJobKeyPrefix = "reviews.jenkins.job."
	// jenkinsDisabledKeyPrefix marks a project whose builds are not read.
	jenkinsDisabledKeyPrefix = "reviews.jenkins.disabled."
	sonarSiteKey             = "reviews.sonar.siteUrl"
	sonarProjectKeyPrefix    = "reviews.sonar.project."
	sonarTokenName           = "reviews.sonar.token"
	jenkinsTokenName         = "reviews.jenkins.token"
	cliTokenLifetime         = 5 * time.Minute
	missingCLITokenLifetime  = 10 * time.Second
)

// Configuration is the connection to each service, without the tokens.
type Configuration struct {
	// Accounts are the saved accounts on GitHub, GitLab and Gitea.
	Accounts []GitAccount `json:"accounts"`
	// CommandLineTools can lend their login where no account is saved.
	CommandLineTools CommandLineTools     `json:"commandLineTools"`
	Jenkins          JenkinsConfiguration `json:"jenkins"`
	Sonar            SonarConfiguration   `json:"sonar"`
}

// CommandLineTools tells which command line tools are installed: gh for
// GitHub and glab for GitLab. They may be logged out.
type CommandLineTools struct {
	GitHub bool `json:"github"`
	GitLab bool `json:"gitlab"`
}

// JenkinsConfiguration connects a Jenkins server; Jobs maps a project to the
// job chosen for it, such as "team/api", and Disabled lists the projects
// whose builds are not read.
type JenkinsConfiguration struct {
	SiteURL  string            `json:"siteUrl"`
	User     string            `json:"user"`
	HasToken bool              `json:"hasToken"`
	Jobs     map[string]string `json:"jobs"`
	Disabled map[string]bool   `json:"disabled"`
	// Detected is the server the environment names, to connect in one click.
	Detected JenkinsDetection `json:"detected"`
}

// SonarConfiguration connects SonarQube Cloud, or a SonarQube Server when
// SiteURL is set. Projects maps a project to the Sonar project chosen for
// it, Detected to the one its build files name.
type SonarConfiguration struct {
	SiteURL  string            `json:"siteUrl"`
	HasToken bool              `json:"hasToken"`
	Projects map[string]string `json:"projects"`
	Detected map[string]string `json:"detected"`
}

// ConnectionRequest saves the connection of one service: jenkins or sonar. An empty token keeps the saved one.
type ConnectionRequest struct {
	Service string `json:"service"`
	SiteURL string `json:"siteUrl"`
	User    string `json:"user"`
	Token   string `json:"token"`
}

// credentialStore reads and writes the connections.
type credentialStore struct {
	settings SettingsStore
	secrets  SecretStore

	// cliToken asks the GitHub CLI for its token on a host, or gives empty.
	cliToken func(host string) string
	// gitLabCLIToken asks the GitLab CLI for its token on a site.
	gitLabCLIToken func(siteURL string) string
	// mutex guards the lent tokens and the logins behind them.
	mutex          sync.Mutex
	cliTokens      map[string]cliToken
	borrowedLogins map[string]string
	// accountsMutex lets one change of the accounts happen at a time.
	accountsMutex sync.Mutex
}

type cliToken struct {
	token     string
	expiresAt time.Time
}

func (store *credentialStore) setting(key string) string {
	value, _, _ := store.settings.Get(key)
	return value
}

func (store *credentialStore) secret(name string) string {
	value, _, _ := store.secrets.Get(name)
	return value
}

func (store *credentialStore) configuration(projectIDs []string, projectFolders map[string]string, detected JenkinsDetection) Configuration {
	jobs := map[string]string{}
	disabled := map[string]bool{}
	sonarProjects := map[string]string{}
	sonarDetected := map[string]string{}
	for _, projectID := range projectIDs {
		if key := store.setting(sonarProjectKeyPrefix + projectID); key != "" {
			sonarProjects[projectID] = key
		}
		if detected := detectSonarProject(projectFolders[projectID]); detected.key != "" {
			sonarDetected[projectID] = detected.key
		}
		if job := store.setting(jenkinsJobKeyPrefix + projectID); job != "" {
			jobs[projectID] = job
		}
		if store.jenkinsDisabled(projectID) {
			disabled[projectID] = true
		}
	}
	return Configuration{
		Accounts:         store.gitAccounts(),
		CommandLineTools: commandLineTools(),
		Jenkins: JenkinsConfiguration{
			SiteURL:  store.setting(jenkinsSiteKey),
			User:     store.setting(jenkinsUserKey),
			HasToken: store.secret(jenkinsTokenName) != "",
			Jobs:     jobs,
			Disabled: disabled,
			Detected: detected,
		},
		Sonar: SonarConfiguration{
			SiteURL:  store.setting(sonarSiteKey),
			HasToken: store.secret(sonarTokenName) != "",
			Projects: sonarProjects,
			Detected: sonarDetected,
		},
	}
}

// jenkinsDisabled tells whether the builds of a project are not read.
func (store *credentialStore) jenkinsDisabled(projectID string) bool {
	return store.setting(jenkinsDisabledKeyPrefix+projectID) == "true"
}

func (store *credentialStore) save(request ConnectionRequest) error {
	siteURL := ""
	if strings.TrimSpace(request.SiteURL) != "" {
		normalized, err := normalizeSiteURL(request.SiteURL)
		if err != nil {
			return err
		}
		siteURL = normalized
	}
	var siteKey, tokenName string
	switch request.Service {
	case ProviderJenkins:
		if siteURL == "" {
			return failures.New(failures.KindInvalidInput, "enter the address of the Jenkins server")
		}
		siteKey, tokenName = jenkinsSiteKey, jenkinsTokenName
		if err := store.settings.Set(jenkinsUserKey, strings.TrimSpace(request.User)); err != nil {
			return err
		}
	case ProviderSonar:
		siteKey, tokenName = sonarSiteKey, sonarTokenName
	default:
		return failures.New(failures.KindInvalidInput, "unknown service "+request.Service)
	}
	if err := store.settings.Set(siteKey, siteURL); err != nil {
		return err
	}
	if token := strings.TrimSpace(request.Token); token != "" {
		return store.secrets.Set(tokenName, token)
	}
	return nil
}

func (store *credentialStore) disconnect(service string) error {
	switch service {
	case ProviderJenkins:
		_ = store.settings.Set(jenkinsSiteKey, "")
		_ = store.settings.Set(jenkinsUserKey, "")
		return store.secrets.Delete(jenkinsTokenName)
	case ProviderSonar:
		_ = store.settings.Set(sonarSiteKey, "")
		return store.secrets.Delete(sonarTokenName)
	}
	return failures.New(failures.KindInvalidInput, "unknown service "+service)
}

// hostNameOf is the lower case host name of an address, or empty.
func hostNameOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}

// normalizeSiteURL keeps the scheme, host and path of an address, without a
// trailing slash; https is assumed when no scheme is given.
func normalizeSiteURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", failures.New(failures.KindInvalidInput, "enter an address such as https://example.com")
	}
	return parsed.Scheme + "://" + parsed.Host + strings.TrimRight(parsed.Path, "/"), nil
}

// gitHubCLIToken is the token the GitHub CLI holds for a host, or empty when
// it is not installed or not logged in there.
func gitHubCLIToken(host string) string {
	executable, err := executablelookup.Find("gh")
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "auth", "token", "--hostname", host)
	process.HideConsoleWindow(command)
	output, err := command.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}
