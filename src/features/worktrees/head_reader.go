package worktrees

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	gitDirectoryName   = ".git"
	gitDirectoryPrefix = "gitdir: "
	symbolicRefPrefix  = "ref: refs/heads/"
	shortHashLength    = 7
)

// CurrentBranch returns the branch checked out in a repository or a
// worktree, or the short hash of a detached HEAD. It reads the HEAD file
// instead of running git, so it is cheap to call often.
func CurrentBranch(worktreePath string) (string, error) {
	headPath, err := headFile(worktreePath)
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(headPath)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", headPath, err)
	}
	head := strings.TrimSpace(string(content))
	if branch, found := strings.CutPrefix(head, symbolicRefPrefix); found {
		return branch, nil
	}
	if len(head) >= shortHashLength && !strings.HasPrefix(head, "ref: ") {
		return head[:shortHashLength], nil
	}
	return "", fmt.Errorf("unexpected HEAD in %s", headPath)
}

// headFile finds HEAD: in the .git directory of a repository, or in the git
// directory a worktree's .git file points to.
func headFile(worktreePath string) (string, error) {
	gitPath := filepath.Join(worktreePath, gitDirectoryName)
	information, err := os.Stat(gitPath)
	if err != nil {
		return "", fmt.Errorf("%s is not a git checkout: %w", worktreePath, err)
	}
	if information.IsDir() {
		return filepath.Join(gitPath, "HEAD"), nil
	}
	content, err := os.ReadFile(gitPath)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", gitPath, err)
	}
	gitDirectory, found := strings.CutPrefix(strings.TrimSpace(string(content)), gitDirectoryPrefix)
	if !found {
		return "", errors.New(gitPath + " does not point to a git directory")
	}
	if !filepath.IsAbs(gitDirectory) {
		gitDirectory = filepath.Join(worktreePath, gitDirectory)
	}
	return filepath.Join(gitDirectory, "HEAD"), nil
}
