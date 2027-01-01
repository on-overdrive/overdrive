package app

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

// systemTemporaryFolder is another temporary folder than that of the user, on
// macOS.
const systemTemporaryFolder = "/tmp"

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

// exposes reports whether an agent in a sandbox may have written to a path: a
// repository there may have hooks of the agent. Besides their repositories, all
// of them write to the temporary folders and to the package caches.
func (adapter sandboxedRepositories) exposes(path string) bool {
	folders, err := adapter.folders.SandboxedFolders()
	if err != nil {
		slog.Error("reading the folders of the sandboxed agents", "error", err)
		return true
	}
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		slog.Error("finding the package caches", "error", err)
		return true
	}
	writable := slices.Concat(folders, []string{os.TempDir(), systemTemporaryFolder}, agents.NewSandbox("", homeDirectory).CacheFolders)
	for _, folder := range folders {
		writable = append(writable, gitcommand.SharedDirectory(folder))
	}
	// The path as it is written counts too: a link on the way may change.
	return isInsideAny(path, writable) || isInsideAny(followLinks(path), writable)
}

// isInsideAny compares the folders rather than their names, which some disks
// take in any case.
func isInsideAny(path string, folders []string) bool {
	known := []os.FileInfo{}
	for _, folder := range folders {
		if information, err := os.Stat(folder); folder != "" && err == nil {
			known = append(known, information)
		}
	}
	for current := filepath.Clean(path); ; current = filepath.Dir(current) {
		information, err := os.Stat(current)
		if err == nil && slices.ContainsFunc(known, func(folder os.FileInfo) bool { return os.SameFile(folder, information) }) {
			return true
		}
		if current == filepath.Dir(current) {
			return false
		}
	}
}

// gitSandbox confines what git runs of a repository as the agents that could
// write it.
type gitSandbox struct {
	paths   applicationpaths.Paths
	exposes func(path string) bool
}

func (source gitSandbox) confine(workplace gitcommand.Workplace) (gitcommand.Sandbox, error) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("finding the credentials to hide from git: %w", err)
	}
	confined := checksSandbox{paths: source.paths}.confinementOf(runtime.GOOS, workplace.Directory, homeDirectory)
	if workplace.Administers {
		return source.administering(confined, workplace), nil
	}
	if workplace.Target != "" {
		// The checkout the command starts from is not its to write, but the git
		// folder they share is.
		confined.WritableFolders = slices.DeleteFunc(confined.WritableFolders, func(folder string) bool { return folder == workplace.Directory })
		confined.WritableFolders = append(confined.WritableFolders, source.placeOf(workplace.Target))
		if _, common := agents.GitDirectories(workplace.Directory); common != "" {
			if !slices.Contains(confined.WritableFolders, common) {
				confined.WritableFolders = append(confined.WritableFolders, common)
			}
			// The list of worktrees is what the command changes.
			confined.ProtectedPaths = slices.DeleteFunc(confined.ProtectedPaths, func(path string) bool { return path == filepath.Join(common, otherWorktrees) })
		}
	}
	confined.TemporaryFolder = workplace.TemporaryFolder
	return confined, nil
}

// administering opens the git folder alone, with the configuration and the list
// of worktrees. On Windows a protection is that of the file itself, for the
// agents that run too: the configuration keeps its own there.
func (source gitSandbox) administering(confined confinement.Command, workplace gitcommand.Workplace) confinement.Command {
	confined.TemporaryFolder = workplace.TemporaryFolder
	own, common := agents.GitDirectories(workplace.Directory)
	if common == "" {
		return confined
	}
	confined.WritableFolders = slices.Compact([]string{common, own})
	opened := []string{filepath.Join(common, otherWorktrees)}
	if runtime.GOOS != "windows" {
		opened = append(opened, filepath.Join(common, "config"), filepath.Join(own, "config.worktree"))
	}
	confined.ProtectedPaths = slices.DeleteFunc(confined.ProtectedPaths, func(path string) bool { return slices.Contains(opened, path) })
	return confined
}

// placeOf is the folder to open for a worktree: its own, unless an agent may
// have left a link on the way. It is then the outermost one the agents write,
// which they cannot replace, and git makes the worktree in the sandbox.
func (source gitSandbox) placeOf(worktree string) string {
	place := worktree
	for parent := filepath.Dir(place); parent != place && source.exposes(parent); parent = filepath.Dir(place) {
		place = parent
	}
	return place
}

// followLinks leaves a path that leads nowhere as it is.
func followLinks(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
