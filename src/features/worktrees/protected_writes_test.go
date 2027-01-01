package worktrees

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

func protectWrites(t *testing.T, sandbox gittest.Sandbox) {
	t.Helper()
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Confine: func(gitcommand.Workplace) (gitcommand.Sandbox, error) { return sandbox, nil },
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
}

// The worktrees of the tasks come and go without running, outside a sandbox,
// what an agent left in the repository.
func TestWorktreesComeAndGoInTheSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	planted.PlantHook(t, "post-checkout", "true")
	gittest.Run(t, planted.Repository, "config", "core.hooksPath", filepath.Join(planted.Worktree, "hooks"))
	gittest.Run(t, planted.Repository, "config", "remote.origin.url", planted.Repository)
	gittest.Run(t, planted.Repository, "config", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")
	gittest.Run(t, planted.Repository, "update-ref", "refs/remotes/origin/shared", gittest.PlantedBranch)
	protectWrites(t, gittest.Sandbox{})
	manager, ctx := NewManager(), context.Background()
	planted.Ran(t)
	ranConfined := func(step string, runs string) {
		t.Helper()
		ran := planted.Ran(t)
		if runs != "" && !slices.Contains(ran, gittest.Confined(runs)) {
			t.Errorf("%s ran %v: the test proves nothing", step, ran)
		}
		for _, name := range ran {
			if !strings.HasSuffix(name, gittest.Confined("")) || strings.HasPrefix(name, "post-checkout") || strings.HasPrefix(name, "hook") {
				t.Errorf("%s ran %s", step, name)
			}
		}
	}

	created, err := manager.Create(ctx, CreateRequest{RepositoryPath: planted.Repository, Title: "Fresh work", BaseBranch: gittest.PlantedBranch})
	if err != nil {
		t.Fatal(err)
	}
	ranConfined("the creation", "filter")
	if content, err := os.ReadFile(filepath.Join(created.Path, gittest.EditedFile)); err != nil || string(content) != "feature\n" {
		t.Errorf("the new worktree holds %q, %v", content, err)
	}

	followed, err := manager.Create(ctx, CreateRequest{RepositoryPath: planted.Repository, Title: "Shared", StartPoint: StartPoint{Kind: StartPointKindExistingBranch, Value: "origin/shared"}})
	if err != nil {
		t.Fatal(err)
	}
	ranConfined("the checkout of a remote branch", "filter")
	if got := strings.TrimSpace(gittest.Run(t, followed.Path, "rev-parse", "--abbrev-ref", "@{upstream}")); got != "origin/shared" {
		t.Errorf("the branch follows %q", got)
	}

	if err := os.RemoveAll(created.Path); err != nil {
		t.Fatal(err)
	}
	if err := manager.Restore(ctx, RestoreRequest{RepositoryPath: planted.Repository, WorktreePath: created.Path, Branch: created.Branch}); err != nil {
		t.Fatal(err)
	}
	ranConfined("the return", "filter")
	if err := manager.Remove(ctx, RemoveRequest{RepositoryPath: planted.Repository, WorktreePath: created.Path, Branch: created.Branch, BaseBranch: gittest.PlantedBranch, DeleteBranch: true, Force: true}); err != nil {
		t.Fatal(err)
	}
	ranConfined("the removal", "")
	if _, err := os.Stat(created.Path); err == nil {
		t.Error("the worktree is left")
	}
}

func TestAWorktreeThatCannotBeConfinedLeavesNothing(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	protectWrites(t, gittest.Sandbox{Unavailable: errors.New("no sandbox here")})
	parent := filepath.Join(t.TempDir(), "parent")
	_, err := NewManager().Create(context.Background(), CreateRequest{RepositoryPath: planted.Repository, Title: "Fresh work", BaseBranch: "main", Directory: parent})
	if err == nil || !strings.Contains(err.Error(), "no sandbox here") {
		t.Errorf("error = %v", err)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) > 0 {
		t.Errorf("%v is left, %v", entries, err)
	}
}
