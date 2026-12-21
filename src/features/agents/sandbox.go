package agents

import (
	"os"
	"path/filepath"
	"strings"
)

// Sandbox confines an agent: what it runs may write only to its working
// directory, the temporary folders and the folders listed here.
type Sandbox struct {
	// WritableFolders are the absolute folders the agent may write to besides
	// its working directory.
	WritableFolders []string
	// CacheFolders are the caches of package managers, writable too.
	CacheFolders []string
}

const (
	gitEntryName       = ".git"
	gitDirectoryPrefix = "gitdir:"
	commonDirectory    = "commondir"
)

// packageCaches are the folders under the home folder where package managers
// and build tools keep what they download, so that installs and builds work
// inside the sandbox. Each is allowed only when it exists.
var packageCaches = []string{
	".npm",
	".yarn",
	".pnpm-store",
	".bun/install/cache",
	".cache",
	"Library/Caches",
	"go/pkg/mod",
	".cargo/registry",
	".cargo/git",
	".gradle/caches",
	".m2/repository",
	".nuget/packages",
	"AppData/Local/go-build",
	"AppData/Local/npm-cache",
	"AppData/Local/pip/Cache",
	"AppData/Local/pnpm/store",
	"AppData/Local/pnpm-cache",
	"AppData/Local/Yarn/Cache",
}

// NewSandbox returns the sandbox of an agent working in a directory: it may
// also write to the git folder its worktree shares with the repository, so
// that commits work, and to the package caches.
func NewSandbox(workingDirectory string, homeDirectory string) *Sandbox {
	sandbox := &Sandbox{}
	if gitDirectory := CommonGitDirectory(workingDirectory); gitDirectory != "" && !isInside(gitDirectory, workingDirectory) {
		sandbox.WritableFolders = append(sandbox.WritableFolders, gitDirectory)
	}
	if homeDirectory == "" {
		return sandbox
	}
	for _, cache := range packageCaches {
		folder := filepath.Join(homeDirectory, filepath.FromSlash(cache))
		if information, err := os.Stat(folder); err == nil && information.IsDir() {
			sandbox.CacheFolders = append(sandbox.CacheFolders, folder)
		}
	}
	return sandbox
}

// CommonGitDirectory returns the git folder shared by every worktree of the
// repository checked out in a directory, empty when there is none. It reads
// the files git leaves instead of running git.
func CommonGitDirectory(workingDirectory string) string {
	gitPath := filepath.Join(workingDirectory, gitEntryName)
	information, err := os.Stat(gitPath)
	if err != nil {
		return ""
	}
	if information.IsDir() {
		return gitPath
	}
	content, err := os.ReadFile(gitPath)
	if err != nil {
		return ""
	}
	gitDirectory, found := strings.CutPrefix(strings.TrimSpace(string(content)), gitDirectoryPrefix)
	if !found {
		return ""
	}
	gitDirectory = absoluteFrom(workingDirectory, strings.TrimSpace(gitDirectory))
	common, err := os.ReadFile(filepath.Join(gitDirectory, commonDirectory))
	if err != nil {
		// A submodule's git folder belongs to it alone.
		return gitDirectory
	}
	return absoluteFrom(gitDirectory, strings.TrimSpace(string(common)))
}

func absoluteFrom(base string, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}

// isInside reports whether a path is a folder or a file of another folder.
func isInside(path string, folder string) bool {
	relative, err := filepath.Rel(folder, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
