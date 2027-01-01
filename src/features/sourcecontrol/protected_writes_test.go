package sourcecontrol

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// protectWrites protects every folder, with a sandbox that stands for the real
// one.
func protectWrites(t *testing.T, sandbox gittest.Sandbox) {
	t.Helper()
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Confine: func(gitcommand.Workplace) (gitcommand.Sandbox, error) { return sandbox, nil },
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
}

// A protected pull is a fetch, then a merge or a rebase, and gives the same.
func TestAProtectedPullGivesWhatAPullGives(t *testing.T) {
	mine, theirs := twoClones(t)
	protectWrites(t, gittest.Sandbox{})
	service := NewService(nil)
	commitFile(t, theirs, "theirs.txt", "theirs\n")
	gittest.Run(t, theirs, "push", "--quiet")
	if err := service.Pull(mine); err != nil {
		t.Fatal(err)
	}
	if status, err := service.Status(mine); err != nil || status.Behind != 0 || gittest.Run(t, mine, "rev-parse", "HEAD") != gittest.Run(t, theirs, "rev-parse", "HEAD") {
		t.Errorf("status = %+v, %v", status, err)
	}

	commitFile(t, theirs, "theirs.txt", "again\n")
	gittest.Run(t, theirs, "push", "--quiet")
	commitFile(t, mine, "mine.txt", "mine\n")
	gittest.WriteFile(t, mine, "mine.txt", "not committed\n")
	if err := service.Fetch(mine); err != nil {
		t.Fatal(err)
	}
	if err := service.Pull(mine); !failures.Is(err, failures.KindConflict) {
		t.Errorf("a branch that diverged gave %v", err)
	}
	if err := service.PullRebase(mine); err != nil {
		t.Fatal(err)
	}
	if status, err := service.Status(mine); err != nil || status.Behind != 0 || status.Ahead != 1 {
		t.Errorf("status = %+v, %v", status, err)
	}
	if got := gittest.Run(t, mine, "status", "--porcelain"); got != " M mine.txt\n" {
		t.Errorf("the change not committed became %q", got)
	}

	commitFile(t, theirs, "mine.txt", "theirs\n")
	gittest.Run(t, theirs, "push", "--quiet")
	if err := service.PullRebase(mine); !failures.Is(err, failures.KindConflict) || rebaseInProgress(mine) {
		t.Errorf("a rebase that conflicts gave %v", err)
	}
}

// Every button that writes runs what an agent left in the sandbox only.
func TestTheButtonsRunNothingOutsideTheSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	protectWrites(t, gittest.Sandbox{})
	service := NewService(nil)
	worktree := planted.Worktree
	planted.Ran(t)
	commit := func(message string) error { _, err := service.Commit(worktree, message); return err }
	head := strings.TrimSpace(gittest.Run(t, worktree, "rev-parse", "HEAD"))
	for _, step := range []struct {
		name string
		act  func() error
	}{
		{"stage", func() error { return service.StageFiles(worktree, []string{gittest.EditedFile}) }},
		{"unstage", func() error { return service.UnstageFiles(worktree, []string{gittest.EditedFile}) }},
		{"stage again", func() error { return service.StageFiles(worktree, []string{gittest.EditedFile}) }},
		{"commit", func() error { return commit("more") }},
		{"discard", func() error {
			planted.Edit(t)
			return service.DiscardFiles(worktree, []string{gittest.EditedFile})
		}},
		{"revert", func() error {
			return service.Revert(CommitActionRequest{WorktreePath: worktree, Hash: strings.TrimSpace(gittest.Run(t, worktree, "rev-parse", "HEAD"))})
		}},
		{"branch", func() error {
			return service.CreateBranch(CommitActionRequest{WorktreePath: worktree, Hash: head, Name: "new"})
		}},
		{"switch", func() error { return service.CheckoutBranch(worktree, "new") }},
		{"rename", func() error {
			_, err := service.RenameBranch(RenameBranchRequest{WorktreePath: worktree, Name: "newer"})
			return err
		}},
		{"tag", func() error {
			return service.CreateTag(CommitActionRequest{WorktreePath: worktree, Hash: head, Name: "mark"})
		}},
		{"merge", func() error {
			_ = service.Merge(CommitActionRequest{WorktreePath: worktree, Hash: head, Name: gittest.RivalBranch})
			return nil
		}},
		{"rebase", func() error {
			_ = service.Rebase(CommitActionRequest{WorktreePath: worktree, Hash: head, Name: gittest.RivalBranch})
			return nil
		}},
	} {
		if err := step.act(); err != nil {
			t.Errorf("%s: %v", step.name, err)
		}
		if ran := planted.Ran(t); slices.ContainsFunc(ran, func(name string) bool { return !strings.HasSuffix(name, gittest.Confined("")) }) {
			t.Errorf("%s ran %v", step.name, ran)
		}
	}
}

// A hook that fails is told with what it said, and the user may go on without.
func TestTheUserMayCommitWithoutTheHookThatFailed(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	protectWrites(t, gittest.Sandbox{})
	planted.PlantHook(t, "pre-commit", "echo 'line 3: missing semicolon'; exit 1")
	service := NewService(nil)
	if err := service.StageFiles(planted.Worktree, []string{gittest.EditedFile}); err != nil {
		t.Fatal(err)
	}
	head := gittest.Run(t, planted.Worktree, "rev-parse", "HEAD")
	_, err := service.Commit(planted.Worktree, "more")
	var failure *failures.Failure
	if !errors.As(err, &failure) || failure.Kind != failures.KindHookFailed || !strings.Contains(failure.Message, "pre-commit") || !strings.Contains(failure.Details, "missing semicolon") {
		t.Fatalf("error = %#v", err)
	}
	protectWrites(t, gittest.Sandbox{Unavailable: errors.New("no sandbox here")})
	// Without the hooks, the commit still is where an agent may have left links.
	for _, commit := range []func(string, string) (string, error){service.Commit, service.CommitWithoutHooks} {
		_, err = commit(planted.Worktree, "more")
		if !errors.As(err, &failure) || failure.Kind != failures.KindSandboxUnavailable || !strings.Contains(failure.Message, "no sandbox here") {
			t.Errorf("error = %#v", err)
		}
	}
	if gittest.Run(t, planted.Worktree, "rev-parse", "HEAD") != head {
		t.Error("a commit was made")
	}
	protectWrites(t, gittest.Sandbox{})
	hash, err := service.CommitWithoutHooks(planted.Worktree, "more")
	if err != nil || hash != strings.TrimSpace(gittest.Run(t, planted.Worktree, "rev-parse", "HEAD")) || hash == strings.TrimSpace(head) {
		t.Errorf("hash = %q, %v", hash, err)
	}
}

func TestTheUserMayPushWithoutTheHookThatFailed(t *testing.T) {
	mine, _ := twoClones(t)
	commitFile(t, mine, "mine.txt", "mine\n")
	gittest.WriteFile(t, mine, ".git/hooks/pre-push", "#!/bin/sh\necho 'the tests failed'\nexit 1\n")
	if err := os.Chmod(filepath.Join(mine, ".git", "hooks", "pre-push"), 0o755); err != nil {
		t.Fatal(err)
	}
	protectWrites(t, gittest.Sandbox{})
	service := NewService(nil)
	var failure *failures.Failure
	if err := service.Push(mine); !errors.As(err, &failure) || failure.Kind != failures.KindHookFailed || !strings.Contains(failure.Details, "the tests failed") {
		t.Fatalf("error = %#v", err)
	}
	if err := service.PushWithoutHooks(mine); err != nil {
		t.Fatal(err)
	}
	if status, err := service.Status(mine); err != nil || status.Ahead != 0 {
		t.Errorf("status = %+v, %v", status, err)
	}
}

// A merge a hook refused is undone, and blames no conflict.
func TestAMergeAHookRefusedIsNoConflict(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "branch", "work")
	commitFile(t, repository, "main.txt", "main\n")
	gittest.Run(t, repository, "switch", "--quiet", "work")
	commitFile(t, repository, "work.txt", "work\n")
	gittest.WriteFile(t, repository, ".git/hooks/commit-msg", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(repository, ".git", "hooks", "commit-msg"), 0o755); err != nil {
		t.Fatal(err)
	}
	protectWrites(t, gittest.Sandbox{})
	err := NewService(nil).Merge(CommitActionRequest{WorktreePath: repository, Hash: strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "main")), Name: "main"})
	if !failures.Is(err, failures.KindHookFailed) || mergeInProgress(repository) {
		t.Errorf("error = %v", err)
	}
}
