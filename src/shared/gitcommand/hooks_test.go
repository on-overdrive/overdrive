package gitcommand_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// Hooks kept in the worktree, as husky does, are written by whoever works there.
func TestARunnerWithoutHooksStartsNothingOfTheWorktree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hooks are scripts of a Unix shell")
	}
	remote := filepath.Join(t.TempDir(), "remote.git")
	directory := gittest.NewRepository(t)
	gittest.Run(t, directory, "clone", "--quiet", "--bare", directory, remote)
	for name, value := range map[string]string{
		"user.name": "Test", "user.email": "test@example.com", "commit.gpgsign": "false", "remote.origin.url": remote,
	} {
		gittest.Run(t, directory, "config", name, value)
	}
	gittest.Run(t, directory, "switch", "--quiet", "-c", "other")
	gittest.WriteFile(t, directory, "other.txt", "other\n")
	gittest.Run(t, directory, "add", ".")
	gittest.Run(t, directory, "commit", "--quiet", "-m", "other")
	gittest.Run(t, directory, "switch", "--quiet", "main")
	gittest.Run(t, directory, "commit", "--quiet", "--allow-empty", "-m", "main")

	started := filepath.Join(t.TempDir(), "started")
	script := "#!/bin/sh\necho \"$(basename \"$0\")\" >> '" + started + "'\n"
	for _, hook := range []string{
		"pre-commit", "pre-merge-commit", "prepare-commit-msg", "commit-msg", "post-commit", "post-merge", "pre-push",
		"reference-transaction", "post-index-change", "fsmonitor",
	} {
		gittest.WriteFile(t, directory, "hooks/"+hook, script)
		if err := os.Chmod(filepath.Join(directory, "hooks", hook), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gittest.WriteFile(t, directory, ".git/info/exclude", "hooks\n")
	gittest.Run(t, directory, "config", "core.hooksPath", "hooks")
	gittest.Run(t, directory, "config", "core.fsmonitor", filepath.Join(directory, "hooks", "fsmonitor"))
	// What the configuration above ran already does not count.
	_ = os.Remove(started)

	work := func(runner *gitcommand.Runner) string {
		t.Helper()
		for _, arguments := range [][]string{
			{"status", "--porcelain"},
			{"commit", "--quiet", "--allow-empty", "-m", "more"},
			{"merge", "--quiet", "-m", "merge", "other"},
			{"push", "--quiet", "--force", "origin", "HEAD:refs/heads/main"},
			{"reset", "--quiet", "--hard", "HEAD^1"},
		} {
			if _, err := runner.Run(context.Background(), arguments...); err != nil {
				t.Fatal(err)
			}
		}
		content, _ := os.ReadFile(started)
		_ = os.Remove(started)
		return string(content)
	}
	runner := gitcommand.NewRunner(directory)
	if ran := work(runner.WithoutHooks()); ran != "" {
		t.Fatalf("started:\n%s", ran)
	}
	ran := work(runner)
	for _, hook := range []string{"pre-merge-commit", "post-merge", "pre-push", "reference-transaction", "fsmonitor"} {
		if !strings.Contains(ran, hook) {
			t.Errorf("%s did not run with the hooks on: the test proves nothing of it", hook)
		}
	}
}
