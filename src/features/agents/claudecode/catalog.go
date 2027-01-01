package claudecode

import "github.com/overdrive-app/overdrive/src/features/agents"

// Catalog lists the permission modes, models and flags of Claude Code.
func (provider *Provider) Catalog() agents.Catalog {
	return agents.Catalog{
		Modes: []agents.Mode{
			{Identifier: "default", Label: "Default", Description: "Asks before editing files and running commands"},
			{Identifier: "acceptEdits", Label: "Accept edits", Description: "Edits files freely, asks before commands", Arguments: []string{"--permission-mode", "acceptEdits"}},
			{Identifier: "auto", Label: "Auto", Description: "A classifier approves the safe actions and asks for the rest", Arguments: []string{"--permission-mode", "auto"}},
			{Identifier: "plan", Label: "Plan", Description: "Explores and proposes a plan without changing anything", Arguments: []string{"--permission-mode", "plan"}},
			{Identifier: "yolo", Label: "YOLO", Description: "Never asks: edits and runs anything", Arguments: []string{"--dangerously-skip-permissions"}, Dangerous: true},
		},
		ModelFlag: "--model",
		// By family, then the newest generation first; an alias, which follows
		// the latest version, opens its family.
		Models: []string{
			"claude-fable-5-2", "claude-fable-5-1", "claude-fable-5",
			"opus", "claude-opus-5-6", "claude-opus-5-5", "claude-opus-5",
			"claude-opus-4-8", "claude-opus-4-7", "claude-opus-4-6",
			"sonnet", "claude-sonnet-5-6", "claude-sonnet-5-5", "claude-sonnet-5", "claude-sonnet-4-6",
			"haiku", "claude-haiku-5-5", "claude-haiku-4-5",
		},
		Efforts:         []string{"low", "medium", "high", "xhigh", "max"},
		EffortArguments: []string{"--effort", agents.EffortPlaceholder},
		Flags: []agents.Flag{
			{Name: "--add-dir", Value: "directory", Description: "Lets the agent read and edit another directory"},
			{Name: "--allowedTools", Value: "tools", Description: "Tools allowed without asking, such as \"Bash(npm test)\""},
			{Name: "--disallowedTools", Value: "tools", Description: "Tools the agent may not use"},
			{Name: "--mcp-config", Value: "file", Description: "Loads MCP servers from a JSON file"},
			{Name: "--strict-mcp-config", Description: "Uses only the MCP servers of --mcp-config"},
			{Name: "--fallback-model", Value: "model", Description: "Model used when the main one is overloaded"},
			{Name: "--agents", Value: "json", Description: "Defines subagents as JSON"},
			{Name: "--ide", Description: "Connects to the open IDE"},
			{Name: "--verbose", Description: "Shows every step in full"},
			{Name: "--debug", Description: "Prints debugging output"},
		},
		Sandboxable:          true,
		SandboxConfinesAgent: provider.confinesAgent(),
	}
}
