package codex

import (
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// configurationDirectory is where Codex keeps the configuration of the user:
// CODEX_HOME, or ~/.codex.
func configurationDirectory() string {
	if codexHome := os.Getenv("CODEX_HOME"); codexHome != "" {
		return codexHome
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, ".codex")
}

// ConfigurationFiles returns the instructions and the settings of the user,
// which apply to every project.
func (provider *Provider) ConfigurationFiles() []agents.ConfigurationFile {
	directory := configurationDirectory()
	return []agents.ConfigurationFile{
		agents.NewConfigurationFile("AGENTS.md", "Instructions for every project", filepath.Join(directory, "AGENTS.md"), ""),
		agents.NewConfigurationFile("config.toml", "Model, approvals, sandbox and MCP servers", filepath.Join(directory, "config.toml"), ""),
	}
}
