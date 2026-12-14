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

// Keys of the settings and of the secrets.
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
	gitHubTokenName          = "reviews.github.token"
	gitLabTokenName          = "reviews.gitlab.token"
	giteaTokenName           = "reviews.gitea.token"
	jenkinsTokenName         = "reviews.jenkins.token"
	cliTokenLifetime         = 5 * time.Minute
)

// Configuration is the connection to each service, without the tokens.
type Configuration struct {
	GitHub  GitHubConfiguration  `json:"github"`
	GitLab  GitLabConfiguration  `json:"gitlab"`
	Gitea   GiteaConfiguration   `json:"gitea"`
	Jenkins JenkinsConfiguration `json:"jenkins"`
	Sonar   SonarConfiguration   `json:"sonar"`
}

// GitHubConfiguration connects github.com and, optionally, an Enterprise
// server. Without a token, the login of the GitHub CLI is used.
type GitHubConfiguration struct {
	EnterpriseURL string `json:"enterpriseUrl"`
	HasToken      bool   `json:"hasToken"`
	// CLIInstalled tells that gh can lend its login when there is no token.
	CLIInstalled bool `json:"cliInstalled"`
}

// GitLabConfiguration connects gitlab.com, or a self-managed site when
// SiteURL is set. Without a token, the login of the GitLab CLI is used.
type GitLabConfiguration struct {
	SiteURL  string `json:"siteUrl"`
	HasToken bool   `json:"hasToken"`
	// CLIInstalled tells that glab can lend its login when there is no token.
	CLIInstalled bool `json:"cliInstalled"`
}

// GiteaConfiguration connects a Gitea or Forgejo site.
type GiteaConfiguration struct {
	SiteURL  string `json:"siteUrl"`
	HasToken bool   `json:"hasToken"`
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

// ConnectionRequest saves the connection of one service: github, gitlab,
// gitea, jenkins or sonar. An empty token keeps the saved one.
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
	mutex          sync.Mutex
	cliTokens      map[string]cliToken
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
	_, cliError := executablelookup.Find("gh")
	_, gitLabCLIError := executablelookup.Find("glab")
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
		GitHub: GitHubConfiguration{
			EnterpriseURL: store.setting(gitHubEnterpriseKey),
			HasToken:      store.secret(gitHubTokenName) != "",
			CLIInstalled:  cliError == nil,
		},
		GitLab: GitLabConfiguration{
			SiteURL:      store.setting(gitLabSiteKey),
			HasToken:     store.secret(gitLabTokenName) != "",
			CLIInstalled: gitLabCLIError == nil,
		},
		Gitea: GiteaConfiguration{SiteURL: store.setting(giteaSiteKey), HasToken: store.secret(giteaTokenName) != ""},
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
	case ProviderGitHub:
		siteKey, tokenName = gitHubEnterpriseKey, gitHubTokenName
	case ProviderGitLab:
		siteKey, tokenName = gitLabSiteKey, gitLabTokenName
	case ProviderGitea:
		if siteURL == "" {
			return failures.New(failures.KindInvalidInput, "enter the address of the Gitea site")
		}
		siteKey, tokenName = giteaSiteKey, giteaTokenName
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
	case ProviderGitHub:
		_ = store.settings.Set(gitHubEnterpriseKey, "")
		return store.secrets.Delete(gitHubTokenName)
	case ProviderGitLab:
		_ = store.settings.Set(gitLabSiteKey, "")
		return store.secrets.Delete(gitLabTokenName)
	case ProviderGitea:
		_ = store.settings.Set(giteaSiteKey, "")
		return store.secrets.Delete(giteaTokenName)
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

// gitHubHost tells whether a host is github.com or the Enterprise server.
func (store *credentialStore) isGitHubHost(host string) bool {
	if host == gitHubPublicHost {
		return true
	}
	enterprise, err := url.Parse(store.setting(gitHubEnterpriseKey))
	return err == nil && enterprise.Host != "" && strings.EqualFold(enterprise.Hostname(), host)
}

// gitLabSite is the address of the self-managed site, else gitlab.com.
func (store *credentialStore) gitLabSite() string {
	if site := store.setting(gitLabSiteKey); site != "" {
		return site
	}
	return gitLabPublicSite
}

func (store *credentialStore) isGitLabHost(host string) bool {
	return strings.EqualFold(hostNameOf(store.gitLabSite()), host)
}

func (store *credentialStore) isGiteaHost(host string) bool {
	site, err := url.Parse(store.setting(giteaSiteKey))
	return err == nil && site.Host != "" && strings.EqualFold(site.Hostname(), host)
}

// gitHubToken is the saved token, else the login of the GitHub CLI for the
// host.
func (store *credentialStore) gitHubToken(host string) string {
	if token := store.secret(gitHubTokenName); token != "" {
		return token
	}
	return store.lentToken(host, store.cliToken)
}

// gitLabToken is the saved token, else the login of the GitLab CLI for the
// site.
func (store *credentialStore) gitLabToken() string {
	if token := store.secret(gitLabTokenName); token != "" {
		return token
	}
	return store.lentToken(store.gitLabSite(), store.gitLabCLIToken)
}

// lentToken is the token a command line tool lends for an address, kept a
// few minutes.
func (store *credentialStore) lentToken(address string, read func(address string) string) string {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if cached, found := store.cliTokens[address]; found && time.Now().Before(cached.expiresAt) {
		return cached.token
	}
	token := read(address)
	if token == "" {
		return ""
	}
	if store.cliTokens == nil {
		store.cliTokens = map[string]cliToken{}
	}
	store.cliTokens[address] = cliToken{token: token, expiresAt: time.Now().Add(cliTokenLifetime)}
	return token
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
