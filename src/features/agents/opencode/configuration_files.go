package opencode

import (
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// configurationSchema starts a configuration file Overdrive creates, so that
// editors complete its keys.
const configurationSchema = "{\n  \"$schema\": \"https://opencode.ai/config.json\"\n}\n"

// configurationDirectory is where OpenCode keeps the configuration of the
// user: $XDG_CONFIG_HOME/opencode, or ~/.config/opencode.
func configurationDirectory() string {
	if configurationHome := os.Getenv("XDG_CONFIG_HOME"); configurationHome != "" {
		return filepath.Join(configurationHome, "opencode")
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, ".config", "opencode")
}

// ConfigurationFiles returns the instructions and the settings of the user,
// which apply to every project. The settings may be written with comments,
// as opencode.jsonc.
func (provider *Provider) ConfigurationFiles() []agents.ConfigurationFile {
	directory := configurationDirectory()
	settings := "opencode.json"
	if _, err := os.Stat(filepath.Join(directory, "opencode.jsonc")); err == nil {
		settings = "opencode.jsonc"
	}
	return []agents.ConfigurationFile{
		agents.NewConfigurationFile("AGENTS.md", "Instructions for every project", filepath.Join(directory, "AGENTS.md"), ""),
		agents.NewConfigurationFile(settings, "Model, permissions, agents and MCP servers", filepath.Join(directory, settings), configurationSchema),
	}
}
