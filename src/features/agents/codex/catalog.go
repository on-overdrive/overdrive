package codex

import "github.com/overdrive-app/overdrive/src/features/agents"

// Catalog lists the sandbox modes, models and flags of Codex.
func (provider *Provider) Catalog() agents.Catalog {
	return agents.Catalog{
		Modes: []agents.Mode{
			{Identifier: "default", Label: "Default", Description: "Asks before leaving the sandbox."},
			{Identifier: "readOnly", Label: "Read only", Description: "Reads the code but changes nothing.", Arguments: []string{"--sandbox", "read-only"}},
			{Identifier: "fullAuto", Label: "Full auto", Description: "Edits the workspace and runs commands in the sandbox without asking.", Arguments: []string{"--full-auto"}},
			{Identifier: "yolo", Label: "YOLO", Description: "No sandbox and no approvals.", Arguments: []string{"--dangerously-bypass-approvals-and-sandbox"}, Dangerous: true},
		},
		ModelFlag:       "--model",
		Models:          []string{"gpt-5-codex", "gpt-5"},
		Efforts:         []string{"low", "medium", "high"},
		EffortArguments: []string{"--config", "model_reasoning_effort=" + agents.EffortPlaceholder},
		Flags: []agents.Flag{
			{Name: "--search", Description: "Lets the agent search the web."},
			{Name: "--sandbox", Value: "read-only | workspace-write | danger-full-access", Description: "Where commands may write."},
			{Name: "--ask-for-approval", Value: "untrusted | on-failure | on-request | never", Description: "When to ask before running a command."},
			{Name: "--config", Value: "key=value", Description: "Overrides a setting of config.toml."},
			{Name: "--profile", Value: "name", Description: "Uses a profile of config.toml."},
			{Name: "--add-dir", Value: "directory", Description: "Lets the agent write in another directory."},
			{Name: "--oss", Description: "Uses a local open source model."},
		},
	}
}
