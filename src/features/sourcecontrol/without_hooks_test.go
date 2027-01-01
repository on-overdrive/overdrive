package sourcecontrol

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func plantHook(t *testing.T, repository string, name string, script string) {
	t.Helper()
	gittest.WriteFile(t, repository, ".git/hooks/"+name, "#!/bin/sh\n"+script+"\n")
	if err := os.Chmod(filepath.Join(repository, ".git", "hooks", name), 0o755); err != nil {
		t.Fatal(err)
	}
}

// stateOf tells everything a command that was given up must leave as it was.
func stateOf(t *testing.T, repository string) string {
	t.Helper()
	state := []string{}
	for _, arguments := range [][]string{
		{"rev-parse", "HEAD"}, {"symbolic-ref", "HEAD"}, {"status", "--porcelain=v2", "--branch"}, {"diff"}, {"diff", "--cached"},
		{"stash", "list"}, {"for-each-ref", "refs/heads"}, {"config", "--local", "--list"},
	} {
		state = append(state, gittest.Run(t, repository, arguments...))
	}
	return strings.Join(state, "---\n")
}

func expectHookFailure(t *testing.T, err error) {
	t.Helper()
	var failure *failures.Failure
	if !errors.As(err, &failure) || failure.Kind != failures.KindHookFailed || !strings.Contains(failure.Details, "the hook says no") {
		t.Errorf("error = %#v", err)
	}
}

// A hook that stops what brings branches together leaves the repository as it
// was, staged changes included, and the user may go on without it.
func TestTheUserMayBringBranchesTogetherWithoutTheHookThatFailed(t *testing.T) {
	type action func(service *Service, worktree string, withoutHooks bool) error
	integrate := func(with func(*Service, CommitActionRequest) error) action {
		return func(service *Service, worktree string, withoutHooks bool) error {
			hash := strings.TrimSpace(gittest.Run(t, worktree, "rev-parse", "origin/main"))
			return with(service, CommitActionRequest{WorktreePath: worktree, Hash: hash, Name: "origin/main", WithoutHooks: withoutHooks})
		}
	}
	rebase := action(func(service *Service, worktree string, withoutHooks bool) error {
		if withoutHooks {
			return service.PullRebaseWithoutHooks(worktree)
		}
		return service.PullRebase(worktree)
	})
	pull := action(func(service *Service, worktree string, withoutHooks bool) error {
		if withoutHooks {
			return service.PullWithoutHooks(worktree)
		}
		return service.Pull(worktree)
	})
	for name, step := range map[string]struct {
		hook   string
		behind bool
		act    action
	}{
		"merge before the commit":  {"pre-merge-commit", false, integrate((*Service).Merge)},
		"merge with its message":   {"commit-msg", false, integrate((*Service).Merge)},
		"rebase before it starts":  {"pre-rebase", false, integrate((*Service).Rebase)},
		"rebase with its messages": {"prepare-commit-msg", false, integrate((*Service).Rebase)},
		"rebase of its branch":     {"reference-transaction", false, integrate((*Service).Rebase)},
		"pull and rebase":          {"pre-rebase", false, rebase},
		"pull":                     {"reference-transaction", true, pull},
	} {
		t.Run(name, func(t *testing.T) {
			mine, theirs := twoClones(t)
			commitFile(t, theirs, "theirs.txt", "theirs\n")
			gittest.Run(t, theirs, "push", "--quiet")
			gittest.Run(t, mine, "fetch", "--quiet")
			commitFile(t, mine, "edited.txt", "one\n")
			commitFile(t, mine, "staged.txt", "one\n")
			if step.behind {
				gittest.Run(t, mine, "reset", "--quiet", "--hard", "HEAD~2")
				gittest.WriteFile(t, mine, "new.txt", "new\n")
				gittest.Run(t, mine, "add", "new.txt")
			} else {
				gittest.WriteFile(t, mine, "edited.txt", "two\n")
				gittest.WriteFile(t, mine, "staged.txt", "two\n")
				gittest.Run(t, mine, "add", "staged.txt")
			}
			script := "echo 'the hook says no'; exit 1"
			if step.hook == "reference-transaction" {
				script = `[ "$1" = prepared ] && grep -q refs/heads/main && { echo 'the hook says no' >&2; exit 1; }; exit 0`
			}
			plantHook(t, mine, step.hook, script)
			before := stateOf(t, mine)
			protectWrites(t, gittest.Sandbox{})
			service := NewService(nil)
			expectHookFailure(t, step.act(service, mine, false))
			if after := stateOf(t, mine); after != before {
				t.Errorf("the repository became\n%s\nfrom\n%s", after, before)
			}
			if err := step.act(service, mine, true); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(mine, "theirs.txt")); err != nil {
				t.Error("without the hook, the branches did not come together")
			}
		})
	}
}

func TestTheUserMayChangeTheRemoteWithoutTheHookThatFailed(t *testing.T) {
	published := func(t *testing.T) (mine string, remote string) {
		mine, _ = twoClones(t)
		gittest.Run(t, mine, "switch", "--quiet", "-c", "work")
		commitFile(t, mine, "work.txt", "work\n")
		gittest.Run(t, mine, "push", "--quiet", "--set-upstream", "origin", "work")
		plantHook(t, mine, "pre-push", "echo 'the hook says no'; exit 1")
		protectWrites(t, gittest.Sandbox{})
		return mine, strings.TrimSpace(gittest.Run(t, mine, "remote", "get-url", "origin"))
	}
	branches := func(t *testing.T, remote string) string {
		return strings.Join(strings.Fields(gittest.Run(t, remote, "for-each-ref", "--format=%(refname:short)", "refs/heads")), " ")
	}
	service := NewService(nil)
	t.Run("rename", func(t *testing.T) {
		mine, remote := published(t)
		before := stateOf(t, mine)
		request := RenameBranchRequest{WorktreePath: mine, Name: "renamed", RenameRemote: true}
		_, err := service.RenameBranch(request)
		expectHookFailure(t, err)
		if after := stateOf(t, mine); after != before {
			t.Errorf("the repository became\n%s\nfrom\n%s", after, before)
		}
		if got := branches(t, remote); got != "main work" {
			t.Errorf("the remote has %s", got)
		}
		request.WithoutHooks = true
		renamed, err := service.RenameBranch(request)
		if err != nil || !renamed.RenamedRemote || branches(t, remote) != "main renamed" {
			t.Errorf("renamed = %+v, %v, and the remote has %s", renamed, err, branches(t, remote))
		}
		if status, err := service.Status(mine); err != nil || status.Branch != "renamed" || status.Upstream != "origin/renamed" {
			t.Errorf("status = %+v, %v", status, err)
		}
	})
	t.Run("delete then restore", func(t *testing.T) {
		mine, remote := published(t)
		commit := strings.TrimSpace(gittest.Run(t, mine, "rev-parse", "work"))
		deletion := DeleteBranchRequest{RepositoryPath: mine, Name: "work", Remote: "origin", Commit: commit, BaseBranch: "main"}
		expectHookFailure(t, service.DeleteBranch(deletion))
		if got := branches(t, remote); got != "main work" {
			t.Errorf("the remote has %s", got)
		}
		deletion.WithoutHooks = true
		if err := service.DeleteBranch(deletion); err != nil || branches(t, remote) != "main" {
			t.Errorf("%v, and the remote has %s", err, branches(t, remote))
		}
		restoration := RestoreBranchRequest{RepositoryPath: mine, Name: "work", Remote: "origin", Commit: commit}
		expectHookFailure(t, service.RestoreBranch(restoration))
		if got := branches(t, remote); got != "main" {
			t.Errorf("the remote has %s", got)
		}
		restoration.WithoutHooks = true
		if err := service.RestoreBranch(restoration); err != nil || branches(t, remote) != "main work" {
			t.Errorf("%v, and the remote has %s", err, branches(t, remote))
		}
	})
}
