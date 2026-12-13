package kimi

import "github.com/overdrive-app/overdrive/src/features/agents"

// Catalog lists the permission modes, models and flags of Kimi Code. Its
// --yolo still asks when needed; --auto is the mode that never asks.
func (provider *Provider) Catalog() agents.Catalog {
	return agents.Catalog{
		Modes: []agents.Mode{
			{Identifier: "default", Label: "Default", Description: "Asks before editing files and running commands."},
			{Identifier: "plan", Label: "Plan", Description: "Explores and proposes a plan without changing anything.", Arguments: []string{"--plan"}},
			{Identifier: "yolo", Label: "Ask when needed", Description: "Runs routine edits and commands, asks for the rest.", Arguments: []string{"--yolo"}},
			{Identifier: "auto", Label: "Never ask", Description: "Never asks: edits and runs anything.", Arguments: []string{"--auto"}, Dangerous: true},
		},
		ModelFlag: "--model",
		Models:    []string{"kimi-code/kimi-for-coding"},
		Flags: []agents.Flag{
			{Name: agentFlag, Value: "name", Description: "Starts with another agent."},
			{Name: "--add-dir", Value: "directory", Description: "Lets the agent read and edit another directory."},
			{Name: "--skills-dir", Value: "directory", Description: "Loads the skills of this directory instead."},
		},
	}
}
