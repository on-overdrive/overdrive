package sourcecontrol

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestCommitDetailsListTheChangedFiles(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "old.txt", "one\ntwo\nthree\nfour\n")
	gittest.WriteFile(t, repository, "edited.txt", "a\n")
	gittest.Run(t, repository, "add", ".")
	gittest.Run(t, repository, "commit", "--message", "add files")
	gittest.Run(t, repository, "mv", "old.txt", "new name.txt")
	gittest.WriteFile(t, repository, "edited.txt", "a\nb\n")
	gittest.Run(t, repository, "add", ".")
	gittest.Run(t, repository, "commit", "--message", "rename and edit\n\nWith a body.")
	hash := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD"))

	details, err := NewService(nil).CommitDetails(repository, hash)
	if err != nil {
		t.Fatal(err)
	}
	if details.Subject != "rename and edit" || details.Message != "rename and edit\n\nWith a body." || details.AuthorEmail == "" {
		t.Fatalf("details = %+v", details)
	}
	want := map[string]CommitFile{
		"edited.txt":   {Path: "edited.txt", Status: "M", Additions: 1},
		"new name.txt": {Path: "new name.txt", PreviousPath: "old.txt", Status: "R"},
	}
	if len(details.Files) != len(want) {
		t.Fatalf("files = %+v", details.Files)
	}
	for _, file := range details.Files {
		if file != want[file.Path] {
			t.Fatalf("file = %+v, want %+v", file, want[file.Path])
		}
	}
}

func TestCommitActionsTagAndBranch(t *testing.T) {
	repository := gittest.NewRepository(t)
	hash := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD"))
	service := NewService(nil)

	if err := service.CreateTag(CommitActionRequest{WorktreePath: repository, Hash: hash, Name: "v1.0"}); err != nil {
		t.Fatal(err)
	}
	if err := service.CreateBranch(CommitActionRequest{WorktreePath: repository, Hash: hash, Name: "feature/x"}); err != nil {
		t.Fatal(err)
	}
	commits, err := service.History(HistoryRequest{WorktreePath: repository, AllBranches: true})
	if err != nil || len(commits) != 1 || len(commits[0].References) != 3 {
		t.Fatalf("commits = %+v, %v", commits, err)
	}
	if err := service.CreateTag(CommitActionRequest{WorktreePath: repository, Hash: hash, Name: "bad name"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("invalid tag name: %v", err)
	}
	if err := service.CreateBranch(CommitActionRequest{WorktreePath: repository, Hash: hash, Name: "feature/x"}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("existing branch: %v", err)
	}
	if err := service.DeleteTag(repository, "v1.0"); err != nil {
		t.Fatal(err)
	}
	if err := service.CheckoutCommit(CommitActionRequest{WorktreePath: repository, Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if status, _ := service.Status(repository); status.Branch != "" || status.CanPush {
		t.Fatalf("status after a detached checkout = %+v", status)
	}
}

func TestSwitchToABranchOnlyOnTheRemote(t *testing.T) {
	mine, theirs := twoClones(t)
	gittest.Run(t, theirs, "switch", "--quiet", "--create", "feature")
	gittest.Run(t, theirs, "push", "--quiet", "origin", "feature")
	gittest.Run(t, mine, "branch", "elsewhere")
	gittest.Run(t, mine, "worktree", "add", "--quiet", filepath.Join(t.TempDir(), "other"), "elsewhere")
	service := NewService(nil)
	if err := service.Fetch(mine); err != nil {
		t.Fatal(err)
	}
	current := strings.TrimSpace(gittest.Run(t, mine, "branch", "--show-current"))

	branches, err := service.Branches(mine)
	if err != nil {
		t.Fatal(err)
	}
	want := []Branch{
		{Name: "elsewhere", CheckedOutElsewhere: true},
		{Name: current, Current: true},
		{Name: "feature", Remote: "origin/feature"},
	}
	if len(branches) != len(want) {
		t.Fatalf("branches = %+v", branches)
	}
	for index := range want {
		if branches[index] != want[index] {
			t.Fatalf("branches = %+v, want %+v", branches, want)
		}
	}

	if err := service.CheckoutBranch(mine, "feature"); err != nil {
		t.Fatal(err)
	}
	if status, _ := service.Status(mine); status.Branch != "feature" || status.Upstream != "origin/feature" {
		t.Fatalf("status after the switch = %+v", status)
	}
}

func TestPushNeedsAnOrigin(t *testing.T) {
	repository := gittest.NewRepository(t)
	service := NewService(nil)
	status, err := service.Status(repository)
	if err != nil || status.Branch == "" || status.CanPush {
		t.Fatalf("status without a remote = %+v, %v", status, err)
	}
	if err := service.Push(repository); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("push without a remote: %v", err)
	}
	gittest.Run(t, repository, "remote", "add", "origin", t.TempDir())
	if status, _ := service.Status(repository); !status.CanPush {
		t.Fatalf("status with an origin = %+v", status)
	}
}

func TestRenameBranchDropsTheUpstreamOfTheOldName(t *testing.T) {
	origin := gittest.NewRepository(t)
	clone := filepath.Join(t.TempDir(), "clone")
	gittest.Run(t, filepath.Dir(clone), "clone", "--quiet", origin, clone)
	gittest.Run(t, clone, "switch", "--create", "feat/plugin")
	gittest.Run(t, clone, "push", "--quiet", "--set-upstream", "origin", "feat/plugin")
	service := NewService(nil)

	renamed, err := service.RenameBranch(RenameBranchRequest{WorktreePath: clone, Name: "feat/plugins"})
	if err != nil {
		t.Fatal(err)
	}
	if renamed != (RenamedBranch{PreviousName: "feat/plugin", Name: "feat/plugins", DroppedUpstream: true}) {
		t.Fatalf("renamed = %+v", renamed)
	}
	status, _ := service.Status(clone)
	if status.Branch != "feat/plugins" || status.Upstream != "" || !status.CanPush {
		t.Fatalf("status after the rename = %+v", status)
	}
	if _, err := service.RenameBranch(RenameBranchRequest{WorktreePath: clone, Name: "bad name"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("invalid name: %v", err)
	}
	gittest.Run(t, clone, "switch", "--detach", "HEAD")
	if _, err := service.RenameBranch(RenameBranchRequest{WorktreePath: clone, Name: "other"}); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("detached HEAD: %v", err)
	}
}

func TestRenameBranchCanRenameTheRemoteToo(t *testing.T) {
	origin := gittest.NewRepository(t)
	clone := filepath.Join(t.TempDir(), "clone")
	gittest.Run(t, filepath.Dir(clone), "clone", "--quiet", origin, clone)
	gittest.Run(t, clone, "switch", "--create", "feat/plugin")
	gittest.Run(t, clone, "push", "--quiet", "--set-upstream", "origin", "feat/plugin")

	renamed, err := NewService(nil).RenameBranch(RenameBranchRequest{WorktreePath: clone, Name: "feat/plugins", RenameRemote: true})
	if err != nil {
		t.Fatal(err)
	}
	if !renamed.RenamedRemote || renamed.DroppedUpstream {
		t.Fatalf("renamed = %+v", renamed)
	}
	remoteBranches := gittest.Run(t, origin, "branch", "--list")
	if !strings.Contains(remoteBranches, "feat/plugins") || strings.Contains(remoteBranches, "feat/plugin\n") {
		t.Fatalf("remote branches:\n%s", remoteBranches)
	}
	if status, _ := NewService(nil).Status(clone); status.Upstream != "origin/feat/plugins" {
		t.Fatalf("upstream = %q", status.Upstream)
	}
}
