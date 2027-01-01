package sourcecontrol

import (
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
		Folder: t.TempDir(), Applies: func(string) bool { return true },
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
