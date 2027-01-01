package agents

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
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
	worktreesDirectory = "worktrees"
	// backlinkFile, in the git folder of a linked worktree, names the .git
	// file of the worktree.
	backlinkFile = "gitdir"
	// configurationFile holds, for a submodule, the work tree it belongs to.
	configurationFile = "config"
	worktreeKey       = "worktree"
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
//
// The agent may write these files, its worktree and the shared git folder
// being writable: a folder is trusted only in the layout git makes, and only
// when it names the directory back, so that an agent cannot widen the sandbox
// of its next start to a folder it could not write.
func CommonGitDirectory(workingDirectory string) string {
	_, common := GitDirectories(workingDirectory)
	return common
}

// GitDirectories returns the git folder of a directory alone and the one
// CommonGitDirectory returns, which are the same but in a linked worktree.
func GitDirectories(workingDirectory string) (own string, common string) {
	gitPath := filepath.Join(workingDirectory, gitEntryName)
	information, err := os.Stat(gitPath)
	if err != nil {
		return "", ""
	}
	if information.IsDir() {
		return gitPath, gitPath
	}
	content, err := os.ReadFile(gitPath)
	if err != nil {
		return "", ""
	}
	gitDirectory, found := strings.CutPrefix(strings.TrimSpace(string(content)), gitDirectoryPrefix)
	if !found {
		return "", ""
	}
	gitDirectory = absoluteFrom(workingDirectory, strings.TrimSpace(gitDirectory))
	if _, err := os.Stat(filepath.Join(gitDirectory, commonDirectory)); err != nil {
		// A submodule's git folder belongs to it alone.
		if !namesBack(gitDirectory, submoduleWorktree(gitDirectory), workingDirectory) {
			return "", ""
		}
		return gitDirectory, gitDirectory
	}
	// git keeps the folder of a linked worktree in the worktrees folder of the
	// repository's own, whatever its commondir file says.
	worktrees := filepath.Dir(gitDirectory)
	if filepath.Base(worktrees) != worktreesDirectory {
		return "", ""
	}
	backlink, err := os.ReadFile(filepath.Join(gitDirectory, backlinkFile))
	if err != nil || !namesBack(gitDirectory, strings.TrimSpace(string(backlink)), gitPath) {
		return "", ""
	}
	return gitDirectory, filepath.Dir(worktrees)
}

// submoduleWorktree is the work tree the configuration of a submodule's git
// folder names, empty for none.
func submoduleWorktree(gitDirectory string) string {
	content, err := os.ReadFile(filepath.Join(gitDirectory, configurationFile))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(content), "\n") {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if found && strings.EqualFold(strings.TrimSpace(key), worktreeKey) {
			return strings.Trim(strings.TrimSpace(value), "\"")
		}
	}
	return ""
}

// namesBack tells whether a path read in a git folder, relative to it or
// absolute, leads to the expected one.
func namesBack(gitDirectory string, named string, expected string) bool {
	if named == "" {
		return false
	}
	return samePath(absoluteFrom(gitDirectory, named), expected)
}

// samePath compares two paths once their links are followed, as the system
// writes through them.
func samePath(left string, right string) bool {
	resolve := func(path string) string {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			return resolved
		}
		return filepath.Clean(path)
	}
	return pathidentity.Key(resolve(left)) == pathidentity.Key(resolve(right))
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
