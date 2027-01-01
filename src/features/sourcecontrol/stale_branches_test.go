package sourcecontrol

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestParseStaleBranches(t *testing.T) {
	threshold := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	type ref struct {
		reference, short, date, worktree, symref, upstream, track string
	}
	line := func(branch ref) string {
		return strings.Join([]string{branch.reference, branch.short, branch.date, branch.worktree, branch.symref, "abc1234", branch.upstream, branch.track, "Ada", "fix\tthe build"}, "\t")
	}
	old := "2026-09-01T10:00:00Z"
	output := strings.Join([]string{
		line(ref{reference: "refs/heads/recent", short: "recent", date: "2026-12-10T10:00:00+01:00"}),
		line(ref{reference: "refs/heads/old", short: "old", date: "2026-10-01T10:00:00+02:00"}),
		line(ref{reference: "refs/heads/older", short: "older", date: old}),
		line(ref{reference: "refs/heads/pushed", short: "pushed", date: old, upstream: "refs/remotes/origin/pushed"}),
		line(ref{reference: "refs/heads/ahead", short: "ahead", date: old, upstream: "refs/remotes/origin/ahead", track: "[ahead 2]"}),
		line(ref{reference: "refs/heads/checked-out", short: "checked-out", date: old, worktree: "/worktrees/checked-out"}),
		line(ref{reference: "refs/heads/main", short: "main", date: old}),
		line(ref{reference: "refs/heads/release/1.0", short: "release/1.0", date: old}),
		line(ref{reference: "refs/remotes/origin/HEAD", short: "origin/HEAD", date: old, symref: "refs/remotes/origin/main"}),
		line(ref{reference: "refs/remotes/origin/develop", short: "origin/develop", date: old}),
		line(ref{reference: "refs/remotes/origin/trunk", short: "origin/trunk", date: old}),
		line(ref{reference: "refs/remotes/origin/pushed", short: "origin/pushed", date: "2026-11-01T10:00:00Z"}),
		line(ref{reference: "refs/remotes/origin/feature/old", short: "origin/feature/old", date: "2026-11-02T10:00:00Z"}),
		"",
	}, "\n")
	merged := map[string]bool{"refs/heads/old": true}

	got := parseStaleBranches(output, merged, protection{baseBranch: "origin/trunk", kept: []string{"release/*"}}, threshold)
	branch := func(name string, remote string, at string, merged bool, onlyHere bool) StaleBranch {
		return StaleBranch{Name: name, Remote: remote, LastCommitAt: at, Commit: "abc1234", Author: "Ada", Subject: "fix\tthe build", Merged: merged, OnlyHere: onlyHere}
	}
	want := []StaleBranch{
		branch("older", "", old, false, true),
		branch("pushed", "", old, false, false),
		branch("ahead", "", old, false, true),
		branch("old", "", "2026-10-01T08:00:00Z", true, false),
		branch("pushed", "origin", "2026-11-01T10:00:00Z", false, false),
		branch("feature/old", "origin", "2026-11-02T10:00:00Z", false, true),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestMatchesBranchPattern(t *testing.T) {
	tests := []struct {
		pattern, name string
		want          bool
	}{
		{"release/*", "release/1.0", true},
		{"release/*", "release/2026/q4", true},
		{"release/*", "prerelease/1.0", false},
		{"staging", "staging", true},
		{"staging", "staging-old", false},
		{"*-keep", "spike-keep", true},
		{"a.b", "axb", false},
		{"  ", "anything", false},
	}
	for _, test := range tests {
		if got := matchesBranchPattern(test.pattern, test.name); got != test.want {
			t.Errorf("matchesBranchPattern(%q, %q) = %v, want %v", test.pattern, test.name, got, test.want)
		}
	}
}

func TestFindsDeletesAndRestoresAStaleBranch(t *testing.T) {
	repository := gittest.NewRepository(t)
	t.Setenv("GIT_COMMITTER_DATE", "2026-01-01T10:00:00Z")
	gittest.Run(t, repository, "switch", "--create", "abandoned")
	gittest.WriteFile(t, repository, "abandoned.txt", "abandoned\n")
	gittest.Run(t, repository, "add", "abandoned.txt")
	gittest.Run(t, repository, "commit", "--message", "abandoned work")
	gittest.Run(t, repository, "switch", "main")

	service := NewService(nil)
	branches, err := service.StaleBranches(StaleBranchesRequest{RepositoryPath: repository, BaseBranch: "main", OlderThanDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(branches) != 1 || branches[0].Name != "abandoned" || branches[0].Merged || !branches[0].OnlyHere || branches[0].Subject != "abandoned work" {
		t.Fatalf("stale branches %+v, want abandoned, not merged, only here", branches)
	}
	commit := branches[0].Commit

	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "abandoned", Commit: commit}); err != nil {
		t.Fatal(err)
	}
	if output := gittest.Run(t, repository, "branch", "--list", "abandoned"); strings.TrimSpace(output) != "" {
		t.Fatalf("abandoned is still there: %q", output)
	}
	if err := service.RestoreBranch(RestoreBranchRequest{RepositoryPath: repository, Name: "abandoned", Commit: commit}); err != nil {
		t.Fatal(err)
	}
	if output := gittest.Run(t, repository, "rev-parse", "abandoned"); strings.TrimSpace(output) != commit {
		t.Fatalf("abandoned restored on %q, want %s", output, commit)
	}
}

func TestRefusesToDeleteABranchThatMoved(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "branch", "feature")
	seen := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "feature"))
	gittest.Run(t, repository, "switch", "--quiet", "feature")
	gittest.WriteFile(t, repository, "new.txt", "new\n")
	gittest.Run(t, repository, "add", "new.txt")
	gittest.Run(t, repository, "commit", "--quiet", "--message", "new work")
	gittest.Run(t, repository, "switch", "--quiet", "main")

	service := NewService(nil)
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "feature", Commit: seen}); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("deleted a branch that moved: %v", err)
	}
}

func TestDeletesAndRestoresARemoteBranch(t *testing.T) {
	mine, theirs := twoClones(t)
	gittest.Run(t, theirs, "switch", "--quiet", "--create", "feature")
	gittest.Run(t, theirs, "push", "--quiet", "origin", "feature")
	gittest.Run(t, mine, "fetch", "--quiet")
	commit := strings.TrimSpace(gittest.Run(t, mine, "rev-parse", "origin/feature"))

	service := NewService(nil)
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: mine, Name: "feature", Remote: "origin", Commit: commit}); err != nil {
		t.Fatal(err)
	}
	if output := gittest.Run(t, theirs, "ls-remote", "--heads", "origin", "feature"); strings.TrimSpace(output) != "" {
		t.Fatalf("feature is still on the remote: %q", output)
	}
	if err := service.RestoreBranch(RestoreBranchRequest{RepositoryPath: mine, Name: "feature", Remote: "origin", Commit: commit}); err != nil {
		t.Fatal(err)
	}
	if output := gittest.Run(t, theirs, "ls-remote", "--heads", "origin", "feature"); !strings.HasPrefix(output, commit) {
		t.Fatalf("feature not restored on the remote: %q", output)
	}
}

// A remote that deleted a branch itself, as GitHub does once it is merged,
// leaves only the copy of the last fetch: deleting the branch removes it.
func TestDeletesARemoteBranchTheRemoteDeletedAlready(t *testing.T) {
	mine, theirs := twoClones(t)
	gittest.Run(t, theirs, "switch", "--quiet", "--create", "feature")
	gittest.Run(t, theirs, "push", "--quiet", "origin", "feature")
	gittest.Run(t, mine, "fetch", "--quiet")
	commit := strings.TrimSpace(gittest.Run(t, mine, "rev-parse", "origin/feature"))
	gittest.Run(t, theirs, "push", "--quiet", "origin", "--delete", "feature")

	service := NewService(nil)
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: mine, Name: "feature", Remote: "origin", Commit: commit}); err != nil {
		t.Fatal(err)
	}
	if output := gittest.Run(t, mine, "branch", "--remotes", "--list", "origin/feature"); strings.TrimSpace(output) != "" {
		t.Fatalf("the copy of origin/feature is still there: %q", output)
	}
}

func TestRefusesToDeleteAProtectedOrKeptBranchOrAnUnknownRemote(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "branch", "release/1.0")
	service := NewService(nil)
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "main"}); err == nil {
		t.Fatal("deleted main")
	}
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "release/1.0", Kept: []string{"release/*"}}); err == nil {
		t.Fatal("deleted a kept branch")
	}
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "feature", Remote: "--upload-pack=evil"}); err == nil {
		t.Fatal("pushed to an unknown remote")
	}
}
