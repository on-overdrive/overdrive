package app

import (
	"log/slog"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

// sandboxedRepositories tells the repositories an agent in a sandbox could
// write to, where git must not run what it finds.
type sandboxedRepositories struct {
	folders interface {
		SandboxedFolders() ([]string, error)
	}
}

// holds reports whether a folder belongs to one of them, and also when nobody
// can tell. A folder of a task counts wherever its .git file leads, which the
// agent may have changed.
func (adapter sandboxedRepositories) holds(directory string) bool {
	folders, err := adapter.folders.SandboxedFolders()
	if err != nil {
		slog.Error("reading the folders of the sandboxed agents", "error", err)
		return true
	}
	if len(folders) == 0 {
		return false
	}
	directory = followLinks(directory)
	for _, folder := range folders {
		if pathidentity.Contains(followLinks(folder), directory) {
			return true
		}
	}
	shared := gitcommand.SharedDirectory(directory)
	if shared == "" {
		return false
	}
	for _, folder := range folders {
		if pathidentity.Same(followLinks(gitcommand.SharedDirectory(folder)), followLinks(shared)) {
			return true
		}
	}
	return false
}

// followLinks leaves a path that leads nowhere as it is.
func followLinks(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
