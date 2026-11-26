// Package gittest creates throwaway git repositories for tests.
package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// NewRepository creates a repository on branch main with one commit holding
// README.md, and returns its path.
func NewRepository(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	// macOS temporary directories are reached through a symbolic link; git
	// reports the resolved path.
	resolved, err := filepath.EvalSymlinks(directory)
	if err != nil {
		t.Fatal(err)
	}
	Run(t, resolved, "init", "--initial-branch=main")
	WriteFile(t, resolved, "README.md", "# test\n")
	Run(t, resolved, "add", "README.md")
	Run(t, resolved, "commit", "--message", "initial commit")
	return resolved
}

// Run executes git in the directory and fails the test on error.
func Run(t *testing.T, directory string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = directory
	command.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
	)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
	return string(output)
}

// WriteFile writes a file relative to the directory, creating parents.
func WriteFile(t *testing.T, directory string, relativePath string, content string) {
	t.Helper()
	path := filepath.Join(directory, relativePath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
