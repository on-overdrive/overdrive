package agents

// startAgentOnBranchSettingKey stores whether clicking the branch of a
// project starts an agent.
const startAgentOnBranchSettingKey = "agents.startOnBranch"

// StartAgentOnBranch reports whether clicking the branch of a project starts
// an agent when none runs there. It is off by default.
func (service *Service) StartAgentOnBranch() bool {
	value, found, err := service.settings.Get(startAgentOnBranchSettingKey)
	return err == nil && found && value == "true"
}

// SetStartAgentOnBranch turns the agent started from the branch of a project
// on or off.
func (service *Service) SetStartAgentOnBranch(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return service.settings.Set(startAgentOnBranchSettingKey, value)
}
