package jira

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Keys of the connection in the settings and in the secret store.
const (
	siteURLSettingKey = "jira.siteUrl"
	emailSettingKey   = "jira.email"
	tokenSecretName   = "jira.apiToken"
)

// issueKeyPattern matches a key such as ABC-123.
var issueKeyPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]+-[0-9]+$`)

// Service connects to Jira and reads its issues.
type Service struct {
	settings SettingsStore
	secrets  SecretStore
	client   *http.Client
}

// NewService returns the Jira service.
func NewService(settings SettingsStore, secrets SecretStore) *Service {
	return &Service{settings: settings, secrets: secrets, client: &http.Client{}}
}

// Configuration returns the connection, without the token.
func (service *Service) Configuration() (Configuration, error) {
	siteURL, _, err := service.settings.Get(siteURLSettingKey)
	if err != nil {
		return Configuration{}, err
	}
	email, _, err := service.settings.Get(emailSettingKey)
	if err != nil {
		return Configuration{}, err
	}
	_, hasToken, err := service.secrets.Get(tokenSecretName)
	if err != nil {
		return Configuration{}, err
	}
	return Configuration{SiteURL: siteURL, Email: email, HasToken: hasToken}, nil
}

// Save stores the connection. The token goes to the secret store.
func (service *Service) Save(request SaveRequest) error {
	siteURL, err := normalizeSiteURL(request.SiteURL)
	if err != nil {
		return err
	}
	if err := service.settings.Set(siteURLSettingKey, siteURL); err != nil {
		return err
	}
	if err := service.settings.Set(emailSettingKey, strings.TrimSpace(request.Email)); err != nil {
		return err
	}
	if token := strings.TrimSpace(request.Token); token != "" {
		return service.secrets.Set(tokenSecretName, token)
	}
	return nil
}

// Disconnect forgets the connection and its token.
func (service *Service) Disconnect() error {
	if err := service.settings.Set(siteURLSettingKey, ""); err != nil {
		return err
	}
	if err := service.settings.Set(emailSettingKey, ""); err != nil {
		return err
	}
	return service.secrets.Delete(tokenSecretName)
}

// TestConnection returns the account the saved credentials belong to.
func (service *Service) TestConnection() (Account, error) {
	credentials, err := service.credentials()
	if err != nil {
		return Account{}, err
	}
	var account Account
	if err := get(service.client, credentials, apiVersion2+"myself", nil, &account); err != nil {
		return Account{}, err
	}
	return account, nil
}

// issueFields are the fields read for a task brief.
const issueFields = "summary,description,status,issuetype,priority,assignee,labels,comment,parent"

// latestCommentCount is how many of the last comments the brief keeps.
const latestCommentCount = 5

// Issue reads an issue by its key, such as ABC-123, with what an agent needs
// to work on it.
func (service *Service) Issue(key string) (Issue, error) {
	key = strings.ToUpper(strings.TrimSpace(key))
	if !issueKeyPattern.MatchString(key) {
		return Issue{}, failures.New(failures.KindInvalidInput, key+" is not a Jira issue key")
	}
	credentials, err := service.credentials()
	if err != nil {
		return Issue{}, err
	}
	var response issueResponse
	query := url.Values{"fields": {issueFields}}
	if err := get(service.client, credentials, apiVersion2+"issue/"+key, query, &response); err != nil {
		if failures.Is(err, failures.KindNotFound) {
			return Issue{}, failures.Wrap(failures.KindNotFound, "issue "+key+" not found", err)
		}
		return Issue{}, err
	}
	issue := response.issue(credentials.siteURL)
	if assignee := response.Fields.Assignee; assignee != nil {
		// Without an answer, the issue reads as someone else's: better a
		// warning too many than two people on the same issue.
		var account user
		if err := get(service.client, credentials, apiVersion2+"myself", nil, &account); err == nil {
			issue.AssignedToMe = assignee.is(account)
		}
	}
	issue.Brief = brief(issue)
	return issue, nil
}

func (service *Service) credentials() (credentials, error) {
	configuration, err := service.Configuration()
	if err != nil {
		return credentials{}, err
	}
	if !configuration.Connected() {
		return credentials{}, failures.New(failures.KindInvalidInput, "connect Jira in the settings first")
	}
	token, _, err := service.secrets.Get(tokenSecretName)
	if err != nil {
		return credentials{}, err
	}
	return credentials{siteURL: configuration.SiteURL, email: configuration.Email, token: token}, nil
}

// normalizeSiteURL keeps the scheme and the host of a site, and any path
// of a Jira served under one, without a trailing slash.
func normalizeSiteURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", failures.New(failures.KindInvalidInput, "enter the address of the Jira site, such as https://acme.atlassian.net")
	}
	return parsed.Scheme + "://" + parsed.Host + strings.TrimRight(parsed.Path, "/"), nil
}
