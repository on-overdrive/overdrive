package opencode

import "github.com/overdrive-app/overdrive/src/features/agents"

// Catalog lists the agents, models and flags of OpenCode.
func (provider *Provider) Catalog() agents.Catalog {
	return agents.Catalog{
		Modes: []agents.Mode{
			{Identifier: "build", Label: "Build", Description: "The default agent: edits files and runs commands"},
			{Identifier: "plan", Label: "Plan", Description: "Analyses and plans without changing anything", Arguments: []string{"--agent", "plan"}},
		},
		ModelFlag: "--model",
		Models: []string{
			"anthropic/claude-opus-5-6", "anthropic/claude-opus-5-5", "anthropic/claude-opus-4-8",
			"anthropic/claude-sonnet-5-6", "anthropic/claude-sonnet-5-5",
			"openai/gpt-5",
		},
		Flags: []agents.Flag{
			{Name: "--agent", Value: "name", Description: "Starts with another agent"},
			{Name: "--log-level", Value: "debug | info | warn | error", Description: "How much OpenCode logs"},
			{Name: "--print-logs", Description: "Prints the logs to the terminal"},
		},
	}
}
