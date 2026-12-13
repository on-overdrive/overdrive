package kimi

import (
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// dataDirectory is where Kimi Code keeps the configuration and the sessions
// of the user: $KIMI_CODE_HOME, or ~/.kimi-code.
func dataDirectory() string {
	if directory := os.Getenv("KIMI_CODE_HOME"); directory != "" {
		return directory
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, ".kimi-code")
}

// ConfigurationFiles returns the instructions, the settings and the MCP
// servers of the user, which apply to every project.
func (provider *Provider) ConfigurationFiles() []agents.ConfigurationFile {
	directory := provider.dataDirectory
	return []agents.ConfigurationFile{
		agents.NewConfigurationFile("AGENTS.md", "Instructions for every project", filepath.Join(directory, "AGENTS.md"), ""),
		agents.NewConfigurationFile("config.toml", "Model, permissions and hooks", filepath.Join(directory, "config.toml"), ""),
		agents.NewConfigurationFile("mcp.json", "MCP servers", filepath.Join(directory, "mcp.json"), "{\n  \"mcpServers\": {}\n}\n"),
	}
}
