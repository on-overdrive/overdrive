package diffs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSubmoduleEditsAreHiddenOnlyWhereReadsAreProtected(t *testing.T) {
	service := NewService(nil)
	plain := t.TempDir()
	withSubmodules := t.TempDir()
	if err := os.WriteFile(filepath.Join(withSubmodules, ".gitmodules"), []byte("[submodule \"library\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if service.HidesSubmoduleEdits(withSubmodules) {
		t.Error("submodule edits are hidden without protection")
	}
	protectReads(t)
	if !service.HidesSubmoduleEdits(withSubmodules) {
		t.Error("nothing tells that the submodule edits are hidden")
	}
	if service.HidesSubmoduleEdits(plain) {
		t.Error("a worktree without submodules hides nothing")
	}
}
