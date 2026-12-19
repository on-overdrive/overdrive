package app

import (
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/features/claudeaccounts"
)

// claudeJSONFileName is the file where Claude Code keeps its user-level
// settings, such as its MCP servers.
const claudeJSONFileName = ".claude.json"

// claudeCodeFiles tells the MCP library where Claude Code declares its servers.
type claudeCodeFiles struct {
	accounts *claudeaccounts.Service
}

// ConfigurationFiles returns the .claude.json of each Claude account. That of
// the default configuration folder, ~/.claude, lies beside it in the home
// folder; that of any other account lies inside its folder.
func (files claudeCodeFiles) ConfigurationFiles() []string {
	home, _ := os.UserHomeDir()
	paths := []string{}
	for _, directory := range files.accounts.Directories() {
		if directory == filepath.Join(home, ".claude") {
			paths = append(paths, filepath.Join(home, claudeJSONFileName))
		} else {
			paths = append(paths, filepath.Join(directory, claudeJSONFileName))
		}
	}
	return paths
}
