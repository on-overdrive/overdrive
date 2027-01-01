package claudecode

import "github.com/overdrive-app/overdrive/src/features/agents"

// OneShot answers with only the tools that read files. The settings of the
// repository are left out, so their hooks do not run. It is signed in with the
// default account.
func (provider *Provider) OneShot(model string, additional ...string) agents.OneShot {
	arguments := []string{
		executable, "--print", "--tools=Read,Glob,Grep", "--strict-mcp-config",
		"--setting-sources=user", "--no-session-persistence",
	}
	if model != "" {
		arguments = append(arguments, "--model", model)
	}
	oneShot := agents.OneShot{Arguments: append(arguments, additional...)}
	// Claude Code keeps the sign-in of its own folder elsewhere when it is
	// given that folder: the variable is only for the accounts the user added.
	if directory := provider.addedDefaultAccount(); directory != "" {
		oneShot.Environment = map[string]string{configurationVariable: directory}
	}
	return oneShot
}
