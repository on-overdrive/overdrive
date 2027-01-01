package gitcommand_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// advance adds a commit to the branch of the planted worktree.
func advance(t *testing.T, planted *gittest.Planted) string {
	t.Helper()
	commit := strings.TrimSpace(gittest.Run(t, planted.Repository, "commit-tree", "-p", gittest.PlantedBranch, "-m", "more", gittest.PlantedBranch+"^{tree}"))
	gittest.WriteFile(t, planted.Repository, ".git/refs/heads/"+gittest.PlantedBranch, commit+"\n")
	return commit
}

func TestThePrePushHookRunsInTheSandboxBeforeThePush(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	remote := plantRemote(t, planted)
	told := filepath.Join(t.TempDir(), "told")
	planted.PlantHook(t, "pre-push", `{ echo "$@"; cat; pwd; } > '`+told+`'`)
	confine(t, gittest.Sandbox{})
	tip := func() string { return strings.TrimSpace(gittest.Run(t, remote, "rev-parse", gittest.PlantedBranch)) }
	before, after := tip(), advance(t, planted)

	run(t, filepath.Join(planted.Worktree, "nested", ".."), "push")
	if got := tip(); got != after {
		t.Errorf("the remote is at %s, want %s", got, after)
	}
	ran := planted.Ran(t)
	if !slices.Equal(ran, []string{gittest.Confined("pre-push")}) {
		t.Errorf("git ran %v", ran)
	}
	// What git itself tells the hook.
	content, err := os.ReadFile(told)
	worktree, _ := filepath.EvalSymlinks(planted.Worktree)
	reference := "refs/heads/" + gittest.PlantedBranch
	want := "origin " + remote + "\n" + reference + " " + after + " " + reference + " " + before + "\n" + worktree + "\n"
	if err != nil || string(content) != want {
		t.Errorf("the hook was told %q, want %q, %v", content, want, err)
	}

	// Nothing to push, nothing to check.
	run(t, planted.Worktree, "push")
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("git ran %v", ran)
	}

	run(t, planted.Worktree, "push", "origin", "--delete", gittest.PlantedBranch)
	nothing := strings.Repeat("0", 40)
	if content, err := os.ReadFile(told); err != nil || !strings.Contains(string(content), "(delete) "+nothing+" "+reference+" "+after+"\n") {
		t.Errorf("the hook was told %q, %v", content, err)
	}
}

func TestAPrePushHookThatFailsStopsThePush(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	remote := plantRemote(t, planted)
	planted.PlantHook(t, "pre-push", "echo 'the tests failed'; exit 1")
	before := strings.TrimSpace(gittest.Run(t, remote, "rev-parse", gittest.PlantedBranch))
	advance(t, planted)
	runner := gitcommand.NewRunner(planted.Worktree)

	confine(t, gittest.Sandbox{})
	_, err := runner.Run(context.Background(), "push")
	var failure *gitcommand.HookError
	if !errors.As(err, &failure) || failure.Hook != "pre-push" || !strings.Contains(failure.Output(), "the tests failed") {
		t.Errorf("error = %#v", err)
	}
	confine(t, gittest.Sandbox{Unavailable: errors.New("no sandbox here")})
	_, err = runner.Run(context.Background(), "push")
	var unavailable *gitcommand.SandboxError
	if !errors.As(err, &unavailable) {
		t.Errorf("error = %#v", err)
	}
	if got := strings.TrimSpace(gittest.Run(t, remote, "rev-parse", gittest.PlantedBranch)); got != before {
		t.Error("the branch was pushed")
	}
	confine(t, gittest.Sandbox{})
	planted.Ran(t)

	if _, err := runner.WithoutHooks().Run(context.Background(), "push"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(gittest.Run(t, remote, "rev-parse", gittest.PlantedBranch)); got == before {
		t.Error("the branch was not pushed without its hook")
	}
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("git ran %v", ran)
	}
}

// The repository could not note such a push: it stops before the remote changes.
func TestNoPushWithoutSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	remote := plantRemote(t, planted)
	commit := advance(t, planted)
	confine(t, gittest.Sandbox{Unavailable: errors.New("no sandbox here")})
	for _, runner := range []*gitcommand.Runner{gitcommand.NewRunner(planted.Worktree), gitcommand.NewRunner(planted.Worktree).WithoutHooks()} {
		_, err := runner.Run(context.Background(), "push")
		var unavailable *gitcommand.SandboxError
		if !errors.As(err, &unavailable) {
			t.Errorf("the push gave %v", err)
		}
	}
	if got := strings.TrimSpace(gittest.Run(t, remote, "rev-parse", gittest.PlantedBranch)); got == commit {
		t.Error("the branch was pushed")
	}
}
