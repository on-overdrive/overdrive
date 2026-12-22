package claudecode

import (
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// ConfigurationDirectory is where Claude Code keeps the configuration of the
// user: CLAUDE_CONFIG_DIR, or ~/.claude.
func ConfigurationDirectory() string {
	if configurationDirectory := os.Getenv("CLAUDE_CONFIG_DIR"); configurationDirectory != "" {
		return configurationDirectory
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, ".claude")
}

// ConfigurationFiles returns the instructions and the settings of the user,
// which apply to every project that runs with the default Claude account.
func (provider *Provider) ConfigurationFiles() []agents.ConfigurationFile {
	directory := provider.defaultAccountDirectory()
	return []agents.ConfigurationFile{
		agents.NewConfigurationFile("CLAUDE.md", "Instructions for every project", filepath.Join(directory, "CLAUDE.md"), ""),
		agents.NewConfigurationFile("settings.json", "Permissions, hooks and environment", filepath.Join(directory, "settings.json"), "{}\n"),
	}
}
