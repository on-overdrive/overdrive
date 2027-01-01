package babysitter

import (
	"errors"
	"os"
	"path/filepath"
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

// plantHooks adds hooks that note they ran, and refuse.
func plantHooks(t *testing.T, worktree string) (marker string) {
	t.Helper()
	marker = filepath.Join(t.TempDir(), "marker")
	for _, hook := range []string{"pre-rebase", "post-checkout", "post-rewrite", "pre-push", "reference-transaction"} {
		gittest.WriteFile(t, worktree, ".git/planted/"+hook, "#!/bin/sh\necho "+hook+" >> '"+filepath.ToSlash(marker)+"'\nexit 1\n")
		if err := os.Chmod(filepath.Join(worktree, ".git", "planted", hook), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gittest.Run(t, worktree, "config", "core.hooksPath", ".git/planted")
	return marker
}

// The user decided that the babysitter skips the hooks an agent in a sandbox
// could write.
func TestAProtectedRebaseSkipsTheHooks(t *testing.T) {
	setup := newRemoteSetup(t)
	setup.moveMain(t, "main.txt", "main\n")
	marker := plantHooks(t, setup.worktree)
	protectWrites(t, gittest.Sandbox{})
	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	if err != nil || result.outcome != rebaseDone {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if revision(t, setup.origin, "feature") != revision(t, setup.worktree, "HEAD") {
		t.Error("the rebased branch is not pushed")
	}
	if content, err := os.ReadFile(marker); err == nil {
		t.Errorf("the hooks ran: %s", content)
	}
}

// Without a sandbox nothing is rebased, and no agent is asked to resolve
// conflicts there are not.
func TestARebaseThatCannotBeConfinedIsNoConflict(t *testing.T) {
	setup := newRemoteSetup(t)
	setup.moveMain(t, "main.txt", "main\n")
	before := revision(t, setup.worktree, "HEAD")
	protectWrites(t, gittest.Sandbox{Unavailable: errors.New("no sandbox here")})
	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	var unavailable *gitcommand.SandboxError
	if !errors.As(err, &unavailable) {
		t.Errorf("result = %+v, %v", result, err)
	}
	if revision(t, setup.worktree, "HEAD") != before {
		t.Error("the branch moved")
	}
}
