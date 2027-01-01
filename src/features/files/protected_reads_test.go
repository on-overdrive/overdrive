package files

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
		found, err := NewService(fakeWorktrees{"task": planted.Worktree}).Search(context.Background(), "task", Query{Text: "edit"})
		if err != nil || len(found.Files) == 0 {
			t.Fatalf("found %+v, %v", found, err)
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
