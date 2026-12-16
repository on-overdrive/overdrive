package claudecode

import "github.com/overdrive-app/overdrive/src/features/agents"

// OneShot answers with only the tools that read files. The settings of the
// repository are left out, so their hooks do not run.
func (provider *Provider) OneShot(model string, additional ...string) agents.OneShot {
	arguments := []string{
		executable, "--print", "--tools=Read,Glob,Grep", "--strict-mcp-config",
		"--setting-sources=user", "--no-session-persistence",
	}
	if model != "" {
		arguments = append(arguments, "--model", model)
	}
	return agents.OneShot{Arguments: append(arguments, additional...)}
}
