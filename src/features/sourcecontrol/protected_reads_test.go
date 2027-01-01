package sourcecontrol

import (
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
		service := NewService(nil)
		if _, err := service.Status(planted.Worktree); err != nil {
			t.Fatal(err)
		}
		commits, err := service.History(HistoryRequest{WorktreePath: planted.Worktree, BaseBranch: "main"})
		if err != nil || len(commits) == 0 {
			t.Fatalf("history = %v, %v", commits, err)
		}
		if _, err := service.CommitDetails(planted.Worktree, commits[0].Hash); err != nil {
			t.Fatal(err)
		}
		if _, err := service.Branches(planted.Worktree); err != nil {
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
