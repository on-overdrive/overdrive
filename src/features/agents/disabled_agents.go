package agents

import (
	"encoding/json"
	"slices"
	"strings"
)

// disabledAgentsSettingKey stores the agents the user turned off.
const disabledAgentsSettingKey = "agents.disabled"

// SetAgentEnabled turns an agent on or off. An agent turned off stays
// installed and its conversations still resume, but new tasks, new agents and
// transfers no longer offer it, nor does Overdrive announce its updates.
func (service *Service) SetAgentEnabled(identifier string, enabled bool) error {
	identifier = strings.TrimSpace(identifier)
	if _, err := service.registry.Find(identifier); err != nil {
		return err
	}
	disabled := slices.DeleteFunc(service.disabledAgents(), func(candidate string) bool {
		return candidate == identifier
	})
	if !enabled {
		disabled = append(disabled, identifier)
	}
	encoded, err := json.Marshal(disabled)
	if err != nil {
		return err
	}
	return service.settings.Set(disabledAgentsSettingKey, string(encoded))
}

// disabledAgents returns the agents the user turned off.
func (service *Service) disabledAgents() []string {
	value, found, err := service.settings.Get(disabledAgentsSettingKey)
	disabled := []string{}
	if err != nil || !found {
		return disabled
	}
	_ = json.Unmarshal([]byte(value), &disabled)
	return disabled
}
