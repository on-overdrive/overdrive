package gitcommand

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	gitEntryName       = ".git"
	gitDirectoryPrefix = "gitdir:"
	// commonDirectoryFile, in the git folder of a linked worktree, leads to the
	// one all the worktrees of the repository share.
	commonDirectoryFile = "commondir"
)

// repositoryLayout is where git keeps what it knows of a checkout.
type repositoryLayout struct {
	// gitDirectory is the folder of the checkout alone, commonDirectory the one
	// it shares; they are the same outside a linked worktree.
	gitDirectory    string
	commonDirectory string
	// worktree is the root of the checkout, empty for a bare repository.
	worktree string
}

// locateRepository finds the repository of a folder as git does, from the
// folder up, without running it.
func locateRepository(directory string) (repositoryLayout, bool) {
	folder, err := filepath.Abs(directory)
	if err != nil {
		return repositoryLayout{}, false
	}
	for {
		if layout, found := layoutAt(folder); found {
			return layout, true
		}
		parent := filepath.Dir(folder)
		if parent == folder {
			return repositoryLayout{}, false
		}
		folder = parent
	}
}

func layoutAt(folder string) (repositoryLayout, bool) {
	entry := filepath.Join(folder, gitEntryName)
	information, err := os.Stat(entry)
	if err != nil {
		common, found := commonDirectoryOf(folder)
		return repositoryLayout{gitDirectory: folder, commonDirectory: common}, found
	}
	gitDirectory := entry
	if !information.IsDir() {
		content, err := os.ReadFile(entry)
		if err != nil {
			return repositoryLayout{}, false
		}
		named, found := strings.CutPrefix(strings.TrimSpace(string(content)), gitDirectoryPrefix)
		if !found {
			return repositoryLayout{}, false
		}
		gitDirectory = absoluteFrom(folder, strings.TrimSpace(named))
	}
	common, found := commonDirectoryOf(gitDirectory)
	return repositoryLayout{gitDirectory: gitDirectory, commonDirectory: common, worktree: folder}, found
}

// commonDirectoryOf returns the folder a git folder shares, and whether it is
// a git folder at all.
func commonDirectoryOf(gitDirectory string) (string, bool) {
	if _, err := os.Lstat(filepath.Join(gitDirectory, "HEAD")); err != nil {
		return "", false
	}
	common := gitDirectory
	if content, err := os.ReadFile(filepath.Join(gitDirectory, commonDirectoryFile)); err == nil {
		common = absoluteFrom(gitDirectory, strings.TrimSpace(string(content)))
	}
	for _, name := range []string{"objects", "refs"} {
		if information, err := os.Stat(filepath.Join(common, name)); err != nil || !information.IsDir() {
			return "", false
		}
	}
	return common, true
}

func absoluteFrom(base string, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}

// SharedDirectory returns the git folder the worktrees of the repository of a
// folder share, empty outside a repository.
func SharedDirectory(directory string) string {
	layout, _ := locateRepository(directory)
	return layout.commonDirectory
}
