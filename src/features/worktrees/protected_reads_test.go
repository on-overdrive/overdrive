package worktrees

import (
	"context"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// The reads of a repository a sandboxed agent wrote in run none of its programs.
func TestReadsRunNoProgramOfASandboxedAgent(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	readEverything := func() {
		t.Helper()
		planted.Edit(t)
		manager, request := NewManager(), RemoveRequest{RepositoryPath: planted.Repository, WorktreePath: planted.Worktree, Branch: gittest.PlantedBranch, BaseBranch: gittest.RivalBranch}
		if risks := manager.RemovalRisks(context.Background(), request); risks.UncommittedFiles == 0 || risks.LostCommits != 1 {
			t.Fatalf("risks = %+v", risks)
		}
		onlySharedFilesChanged(context.Background(), planted.Worktree, nil)
		if _, err := manager.Branches(context.Background(), planted.Repository); err != nil {
			t.Fatal(err)
		}
	}
	readEverything()
	if ran := planted.Ran(t); len(ran) == 0 {
		t.Error("nothing ran without protection: the test proves nothing")
	}

	gitcommand.ProtectReads(&gitcommand.ReadProtection{Folder: t.TempDir(), Applies: func(string) bool { return true }})
	t.Cleanup(func() { gitcommand.ProtectReads(nil) })
	readEverything()
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("git ran %v", ran)
	}
}
