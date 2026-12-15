package sourcecontrol

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestParseStaleBranches(t *testing.T) {
	threshold := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	line := func(reference string, short string, date string, worktree string, symref string) string {
		return strings.Join([]string{reference, short, date, worktree, symref}, "\t")
	}
	output := strings.Join([]string{
		line("refs/heads/recent", "recent", "2026-12-10T10:00:00+01:00", "", ""),
		line("refs/heads/old", "old", "2026-10-01T10:00:00+02:00", "", ""),
		line("refs/heads/older", "older", "2026-09-01T10:00:00Z", "", ""),
		line("refs/heads/checked-out", "checked-out", "2026-09-01T10:00:00Z", "/worktrees/checked-out", ""),
		line("refs/heads/main", "main", "2026-01-01T10:00:00Z", "", ""),
		line("refs/heads/trunk", "trunk", "2026-01-01T10:00:00Z", "", ""),
		line("refs/remotes/origin/HEAD", "origin/HEAD", "2026-01-01T10:00:00Z", "", "refs/remotes/origin/main"),
		line("refs/remotes/origin/develop", "origin/develop", "2026-01-01T10:00:00Z", "", ""),
		line("refs/remotes/origin/trunk", "origin/trunk", "2026-01-01T10:00:00Z", "", ""),
		line("refs/remotes/origin/feature/old", "origin/feature/old", "2026-11-01T10:00:00Z", "", ""),
		"",
	}, "\n")
	merged := map[string]bool{"refs/heads/old": true}

	got := parseStaleBranches(output, merged, "origin/trunk", threshold)
	want := []StaleBranch{
		{Name: "older", LastCommitAt: "2026-09-01T10:00:00Z"},
		{Name: "old", LastCommitAt: "2026-10-01T08:00:00Z", Merged: true},
		{Name: "feature/old", Remote: "origin", LastCommitAt: "2026-11-01T10:00:00Z"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestFindsAndDeletesAStaleBranch(t *testing.T) {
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
	if len(branches) != 1 || branches[0].Name != "abandoned" || branches[0].Merged {
		t.Fatalf("stale branches %+v, want abandoned, not merged", branches)
	}

	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "abandoned"}); err != nil {
		t.Fatal(err)
	}
	if output := gittest.Run(t, repository, "branch", "--list", "abandoned"); strings.TrimSpace(output) != "" {
		t.Fatalf("abandoned is still there: %q", output)
	}
}

func TestRefusesToDeleteAProtectedBranchOrAnUnknownRemote(t *testing.T) {
	repository := gittest.NewRepository(t)
	service := NewService(nil)
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "main"}); err == nil {
		t.Fatal("deleted main")
	}
	if err := service.DeleteBranch(DeleteBranchRequest{RepositoryPath: repository, Name: "feature", Remote: "--upload-pack=evil"}); err == nil {
		t.Fatal("pushed to an unknown remote")
	}
}
