package codex

import "github.com/overdrive-app/overdrive/src/features/agents"

// OneShot answers from a read-only sandbox.
func (provider *Provider) OneShot(model string, additional ...string) agents.OneShot {
	arguments := []string{executable, "exec", "--sandbox", "read-only", "--skip-git-repo-check"}
	if model != "" {
		arguments = append(arguments, "--model", model)
	}
	// "-" reads the question from the standard input.
	return agents.OneShot{Arguments: append(append(arguments, additional...), "-")}
}
