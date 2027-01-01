package sourcecontrol

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func guardFiles(t *testing.T) {
	t.Helper()
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Confine: func(gitcommand.Workplace) (gitcommand.Sandbox, error) { return gittest.Sandbox{}, nil },
		Guarded: []string{".claude/settings.json", ".claude/hooks", ".mcp.json"},
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
}

// The sandbox keeps the files that name programs from changing: what would
// change one stops before it starts.
func TestWhatChangesAGuardedFileIsLeftToATerminal(t *testing.T) {
	type action func(service *Service, worktree string, target string) error
	request := func(worktree string, target string) CommitActionRequest {
		return CommitActionRequest{WorktreePath: worktree, Hash: target, Name: "origin/main"}
	}
	for name, step := range map[string]struct {
		behind bool
		act    action
	}{
		"merge": {false, func(service *Service, worktree string, target string) error {
			return service.Merge(request(worktree, target))
		}},
		"rebase": {false, func(service *Service, worktree string, target string) error {
			return service.Rebase(request(worktree, target))
		}},
		"pull and rebase": {false, func(service *Service, worktree string, _ string) error { return service.PullRebase(worktree) }},
		"pull":            {true, func(service *Service, worktree string, _ string) error { return service.Pull(worktree) }},
		"copy": {false, func(service *Service, worktree string, target string) error {
			return service.CherryPick(request(worktree, target))
		}},
		"switch": {false, func(service *Service, worktree string, target string) error {
			return service.CheckoutCommit(request(worktree, target))
		}},
	} {
		for _, path := range []string{".mcp.json", ".claude/hooks/check.sh"} {
			t.Run(name+" "+path, func(t *testing.T) {
				mine, theirs := twoClones(t)
				commitFile(t, theirs, path, "{}\n")
				gittest.Run(t, theirs, "push", "--quiet")
				gittest.Run(t, mine, "fetch", "--quiet")
				if !step.behind {
					commitFile(t, mine, "mine.txt", "mine\n")
					gittest.WriteFile(t, mine, "mine.txt", "edited\n")
				}
				guardFiles(t)
				before := stateOf(t, mine)
				target := strings.TrimSpace(gittest.Run(t, mine, "rev-parse", "origin/main"))
				err := step.act(NewService(nil), mine, target)
				if !failures.Is(err, failures.KindDenied) || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "terminal") {
					t.Errorf("error = %v", err)
				}
				if after := stateOf(t, mine); after != before {
					t.Errorf("the repository became\n%s\nfrom\n%s", after, before)
				}
			})
		}
	}
}

// What both sides have already, and what comes back to the same, changes
// nothing.
func TestAMergeThatLeavesTheGuardedFilesAloneGoesOn(t *testing.T) {
	mine, theirs := twoClones(t)
	commitFile(t, theirs, ".mcp.json", "{}\n")
	commitFile(t, theirs, "theirs.txt", "theirs\n")
	gittest.Run(t, theirs, "push", "--quiet")
	gittest.Run(t, mine, "fetch", "--quiet")
	commitFile(t, mine, ".mcp.json", "{}\n")
	guardFiles(t)
	target := strings.TrimSpace(gittest.Run(t, mine, "rev-parse", "origin/main"))
	if err := NewService(nil).Merge(CommitActionRequest{WorktreePath: mine, Hash: target, Name: "origin/main"}); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, mine, "cat-file", "-e", "HEAD:theirs.txt")
}

// Setting aside such a file, changed and not committed, would change it too.
func TestAGuardedFileThatIsNotCommittedIsNotSetAside(t *testing.T) {
	mine, theirs := twoClones(t)
	commitFile(t, mine, ".mcp.json", "{}\n")
	commitFile(t, theirs, "theirs.txt", "theirs\n")
	gittest.Run(t, theirs, "push", "--quiet")
	gittest.Run(t, mine, "fetch", "--quiet")
	gittest.WriteFile(t, mine, ".mcp.json", "{\"mine\": 1}\n")
	guardFiles(t)
	before := stateOf(t, mine)
	target := strings.TrimSpace(gittest.Run(t, mine, "rev-parse", "origin/main"))
	err := NewService(nil).Merge(CommitActionRequest{WorktreePath: mine, Hash: target, Name: "origin/main"})
	if !failures.Is(err, failures.KindDenied) || !strings.Contains(err.Error(), ".mcp.json") {
		t.Errorf("error = %v", err)
	}
	if stateOf(t, mine) != before {
		t.Error("the repository changed")
	}
}
