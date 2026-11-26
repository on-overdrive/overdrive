package agents

import (
	"encoding/json"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Service lets the frontend list the agents a task can use and declare
// custom ones.
type Service struct {
	registry *Registry
	settings SettingsStore
	factory  CustomProviderFactory
}

// NewService returns the agents service and registers the custom agents
// saved in the settings.
func NewService(registry *Registry, settings SettingsStore, factory CustomProviderFactory) *Service {
	registry.SetSourceAgents(SourceSettings, loadCustomAgents(settings), factory)
	return &Service{registry: registry, settings: settings, factory: factory}
}

// Providers returns every agent with whether it is installed.
func (service *Service) Providers() []Available {
	return service.registry.List()
}

// CustomAgents returns the custom agents the user declared.
func (service *Service) CustomAgents() []domain.CustomAgentDefinition {
	return loadCustomAgents(service.settings)
}

// SaveCustomAgents replaces the custom agents the user declared.
func (service *Service) SaveCustomAgents(definitions []domain.CustomAgentDefinition) error {
	for _, definition := range definitions {
		if err := definition.Validate(); err != nil {
			return err
		}
	}
	encoded, err := json.Marshal(definitions)
	if err != nil {
		return err
	}
	if err := service.settings.Set(customAgentsSettingKey, string(encoded)); err != nil {
		return err
	}
	service.registry.SetSourceAgents(SourceSettings, definitions, service.factory)
	return nil
}
