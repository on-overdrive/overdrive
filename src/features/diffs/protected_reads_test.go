package diffs

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func protectReads(t *testing.T) {
	t.Helper()
	gitcommand.ProtectReads(&gitcommand.ReadProtection{Folder: t.TempDir(), Applies: func(string) bool { return true }})
	t.Cleanup(func() { gitcommand.ProtectReads(nil) })
}

// The whole way out of a sandbox: an agent adds a repository whose git folder
// has another name than .git, with a filter, and the changes view reads.
func TestTheChangesViewRunsNoProgramOfASandboxedAgent(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	ctx := context.Background()
	reads := map[string]func() error{
		"poll":         func() error { fingerprint(ctx, planted.Worktree); return nil },
		"against base": func() error { _, err := AgainstBase(ctx, planted.Worktree, "main"); return err },
		"staged":       func() error { _, err := Staged(ctx, planted.Worktree); return err },
		"unstaged":     func() error { _, err := Unstaged(ctx, planted.Worktree); return err },
		"commit": func() error {
			hash := strings.TrimSpace(gittest.Run(t, planted.Worktree, "-c", "core.fsmonitor=false", "rev-parse", "HEAD"))
			_, err := OfCommit(ctx, planted.Worktree, hash, gittest.EditedFile, "")
			return err
		},
		"texts": func() error {
			_, err := ReadTextVersionsAgainstBase(ctx, planted.Worktree, "main", gittest.EditedFile, "")
			return err
		},
	}
	seen := []string{}
	for name, read := range reads {
		planted.Edit(t)
		if err := read(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		seen = append(seen, planted.Ran(t)...)
	}
	for _, program := range []string{"nested-filter", "filter", "file-monitor", "text-conversion", "hook"} {
		if !slices.Contains(seen, program) {
			t.Errorf("without protection, %s did not run: the test proves nothing of it", program)
		}
	}

	protectReads(t)
	for name, read := range reads {
		planted.Edit(t)
		if err := read(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if ran := planted.Ran(t); len(ran) > 0 {
			t.Errorf("%s ran %v", name, ran)
		}
	}
	changes, err := Unstaged(ctx, planted.Worktree)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(changes, func(change domain.FileChange) bool {
		return change.Path == gittest.EditedFile && len(change.Hunks) == 1
	}) {
		t.Errorf("the edited file is missing from %+v", changes)
	}
}
