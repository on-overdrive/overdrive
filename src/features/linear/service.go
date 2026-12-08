package linear

import (
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Keys of the connection in the settings and in the secret store.
const (
	organizationSettingKey    = "linear.organization"
	organizationKeySettingKey = "linear.organizationKey"
	teamKeysSettingKey        = "linear.teamKeys"
	apiKeySecretName          = "linear.apiKey"
)

// issueKeyPattern matches an identifier such as ENG-123.
var issueKeyPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*-[0-9]+$`)

// Service connects to Linear and reads its issues.
type Service struct {
	settings SettingsStore
	secrets  SecretStore
	client   *http.Client
	endpoint string
}

// NewService returns the Linear service, talking to the API at endpoint.
func NewService(settings SettingsStore, secrets SecretStore, endpoint string) *Service {
	return &Service{settings: settings, secrets: secrets, client: &http.Client{}, endpoint: endpoint}
}

// Configuration returns the connection, without the key.
func (service *Service) Configuration() (Configuration, error) {
	_, hasKey, err := service.secrets.Get(apiKeySecretName)
	if err != nil {
		return Configuration{}, err
	}
	organization, _, err := service.settings.Get(organizationSettingKey)
	if err != nil {
		return Configuration{}, err
	}
	organizationKey, _, err := service.settings.Get(organizationKeySettingKey)
	if err != nil {
		return Configuration{}, err
	}
	encodedTeamKeys, _, err := service.settings.Get(teamKeysSettingKey)
	if err != nil {
		return Configuration{}, err
	}
	teamKeys := []string{}
	if encodedTeamKeys != "" {
		_ = json.Unmarshal([]byte(encodedTeamKeys), &teamKeys)
	}
	return Configuration{HasKey: hasKey, Organization: organization, OrganizationKey: organizationKey, TeamKeys: teamKeys}, nil
}

// Save checks the key against Linear, then stores it with the workspace it
// belongs to. An empty key keeps the saved one and reads the workspace again.
func (service *Service) Save(request SaveRequest) error {
	apiKey := strings.TrimSpace(request.APIKey)
	if apiKey == "" {
		_, err := service.TestConnection()
		return err
	}
	if _, err := service.readWorkspace(apiKey); err != nil {
		return err
	}
	return service.secrets.Set(apiKeySecretName, apiKey)
}

// Disconnect forgets the key and the workspace.
func (service *Service) Disconnect() error {
	for _, key := range []string{organizationSettingKey, organizationKeySettingKey, teamKeysSettingKey} {
		if err := service.settings.Set(key, ""); err != nil {
			return err
		}
	}
	return service.secrets.Delete(apiKeySecretName)
}

// TestConnection returns the account the saved key belongs to, and reads
// the teams of the workspace again.
func (service *Service) TestConnection() (Account, error) {
	apiKey, err := service.apiKey()
	if err != nil {
		return Account{}, err
	}
	return service.readWorkspace(apiKey)
}

// Handles reports whether an issue key belongs to a team of the workspace.
func (service *Service) Handles(key string) bool {
	configuration, err := service.Configuration()
	if err != nil || !configuration.Connected() {
		return false
	}
	prefix, _, found := strings.Cut(strings.ToUpper(key), "-")
	return found && slices.Contains(configuration.TeamKeys, prefix)
}

const workspaceQuery = `query Workspace {
  viewer { name displayName }
  organization { name urlKey }
  teams(first: 250) { nodes { key } }
}`

// readWorkspace asks Linear who the key belongs to, and remembers the
// workspace and its team keys.
func (service *Service) readWorkspace(apiKey string) (Account, error) {
	var response struct {
		Viewer struct {
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
		} `json:"viewer"`
		Organization struct {
			Name   string `json:"name"`
			URLKey string `json:"urlKey"`
		} `json:"organization"`
		Teams struct {
			Nodes []struct {
				Key string `json:"key"`
			} `json:"nodes"`
		} `json:"teams"`
	}
	if err := query(service.client, service.endpoint, apiKey, workspaceQuery, nil, &response); err != nil {
		return Account{}, err
	}
	teamKeys := make([]string, 0, len(response.Teams.Nodes))
	for _, team := range response.Teams.Nodes {
		teamKeys = append(teamKeys, strings.ToUpper(team.Key))
	}
	encodedTeamKeys, _ := json.Marshal(teamKeys)
	for key, value := range map[string]string{
		organizationSettingKey:    response.Organization.Name,
		organizationKeySettingKey: response.Organization.URLKey,
		teamKeysSettingKey:        string(encodedTeamKeys),
	} {
		if err := service.settings.Set(key, value); err != nil {
			return Account{}, err
		}
	}
	name := response.Viewer.DisplayName
	if name == "" {
		name = response.Viewer.Name
	}
	return Account{DisplayName: name, Organization: response.Organization.Name}, nil
}

func (service *Service) apiKey() (string, error) {
	apiKey, found, err := service.secrets.Get(apiKeySecretName)
	if err != nil {
		return "", err
	}
	if !found || apiKey == "" {
		return "", failures.New(failures.KindInvalidInput, "connect Linear in the settings first")
	}
	return apiKey, nil
}
