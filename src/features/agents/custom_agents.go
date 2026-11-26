package agents

import (
	"encoding/json"

	"github.com/overdrive-app/overdrive/src/domain"
)

// customAgentsSettingKey stores the custom agents the user declared.
const customAgentsSettingKey = "agents.custom"

// SettingsStore keeps the custom agents of the user.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// CustomProviderFactory turns a definition into a provider; the
// customcommand package provides it, wired in src/app.
type CustomProviderFactory func(definition domain.CustomAgentDefinition) Provider

// SetSourceAgents replaces the custom agents declared by a source, such as
// the settings or a plugin.
func (registry *Registry) SetSourceAgents(source string, definitions []domain.CustomAgentDefinition, factory CustomProviderFactory) {
	registry.RemoveSource(source)
	for _, definition := range definitions {
		if definition.Validate() != nil {
			continue
		}
		definition.Source = source
		registry.Register(factory(definition))
	}
}

func loadCustomAgents(settings SettingsStore) []domain.CustomAgentDefinition {
	value, found, err := settings.Get(customAgentsSettingKey)
	definitions := []domain.CustomAgentDefinition{}
	if err != nil || !found {
		return definitions
	}
	_ = json.Unmarshal([]byte(value), &definitions)
	return definitions
}
