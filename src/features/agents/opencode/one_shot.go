package opencode

import "github.com/overdrive-app/overdrive/src/features/agents"

// OneShot answers with the plan agent, which does not edit files.
func (provider *Provider) OneShot(model string, additional ...string) agents.OneShot {
	arguments := []string{executable, "run", "--agent", "plan"}
	if model != "" {
		arguments = append(arguments, "--model", model)
	}
	return agents.OneShot{Arguments: append(arguments, additional...)}
}
