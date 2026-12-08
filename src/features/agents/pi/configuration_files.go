package pi

import (
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// agentDirectory is where pi keeps the configuration of the user:
// $PI_CODING_AGENT_DIR, or ~/.pi/agent.
func agentDirectory() string {
	if directory := os.Getenv("PI_CODING_AGENT_DIR"); directory != "" {
		return directory
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, ".pi", "agent")
}

// ConfigurationFiles returns the instructions and the MCP servers of the
// user, which apply to every project.
func (provider *Provider) ConfigurationFiles() []agents.ConfigurationFile {
	directory := agentDirectory()
	return []agents.ConfigurationFile{
		agents.NewConfigurationFile("AGENTS.md", "Instructions for every project", filepath.Join(directory, "AGENTS.md"), ""),
		agents.NewConfigurationFile("mcp.json", "MCP servers", filepath.Join(directory, "mcp.json"), "{\n  \"mcpServers\": {}\n}\n"),
	}
}
