package agents

import "strings"

// defaultAgentSettingKey stores the agent new tasks start with.
const defaultAgentSettingKey = "agents.default"

// DefaultAgent returns the agent the user chose for new tasks, or an empty
// identifier when new tasks keep the agent used last.
func (service *Service) DefaultAgent() string {
	value, found, err := service.settings.Get(defaultAgentSettingKey)
	if err != nil || !found {
		return ""
	}
	return value
}

// SetDefaultAgent makes an agent the one new tasks start with; an empty
// identifier goes back to the agent used last.
func (service *Service) SetDefaultAgent(identifier string) error {
	identifier = strings.TrimSpace(identifier)
	if identifier != "" {
		if _, err := service.registry.Find(identifier); err != nil {
			return err
		}
	}
	return service.settings.Set(defaultAgentSettingKey, identifier)
}
