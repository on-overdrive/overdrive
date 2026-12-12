package worktrees

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestMergedCommitsAreNotLost(t *testing.T) {
	commit := func(t *testing.T, directory string, file string, content string) {
		t.Helper()
		gittest.WriteFile(t, directory, file, content)
		gittest.Run(t, directory, "add", file)
		gittest.Run(t, directory, "commit", "--quiet", "--message", "change "+file)
	}
	squash := func(t *testing.T, other string, branch string) {
		t.Helper()
		gittest.Run(t, other, "merge", "--squash", "origin/"+branch)
		gittest.Run(t, other, "commit", "--quiet", "--message", "squashed")
	}
	cases := map[string]struct {
		// merge merges the pushed branch in the main branch of another clone.
		merge func(t *testing.T, other string, branch string)
		// after changes the worktree once its branch is merged and gone.
		after func(t *testing.T, worktree string)
		want  int
	}{
		"not merged": {merge: func(*testing.T, string, string) {}, want: 2},
		"squashed":   {merge: squash},
		"squashed, then changed again in the base": {merge: func(t *testing.T, other string, branch string) {
			squash(t, other, branch)
			commit(t, other, "first.txt", "rewritten\n")
		}},
		"rebased": {merge: func(t *testing.T, other string, branch string) {
			commit(t, other, "unrelated.txt", "unrelated\n")
			gittest.Run(t, other, "cherry-pick", "origin/main..origin/"+branch)
		}},
		"partly picked": {merge: func(t *testing.T, other string, branch string) {
			commit(t, other, "unrelated.txt", "unrelated\n")
			gittest.Run(t, other, "cherry-pick", "origin/"+branch+"~1")
		}, want: 1},
		"changes that undo each other": {merge: func(*testing.T, string, string) {}, after: func(t *testing.T, worktree string) {
			gittest.Run(t, worktree, "rm", "--quiet", "first.txt", "second.txt")
			gittest.Run(t, worktree, "commit", "--quiet", "--message", "undo")
		}, want: 3},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			origin := filepath.Join(t.TempDir(), "origin.git")
			gittest.Run(t, filepath.Dir(origin), "clone", "--quiet", "--bare", gittest.NewRepository(t), origin)
			clone := func() string {
				directory := filepath.Join(t.TempDir(), "clone")
				gittest.Run(t, filepath.Dir(directory), "clone", "--quiet", origin, directory)
				gittest.Run(t, directory, "config", "user.name", "Test")
				gittest.Run(t, directory, "config", "user.email", "test@example.com")
				return directory
			}
			repository := clone()
			manager := NewManager()
			worktree, err := manager.Create(ctx, CreateRequest{
				RepositoryPath: repository, BaseBranch: "main", Directory: t.TempDir(),
				Title: "Merged", StartPoint: StartPoint{Kind: StartPointKindBase},
			})
			if err != nil {
				t.Fatal(err)
			}
			commit(t, worktree.Path, "first.txt", "first\n")
			commit(t, worktree.Path, "second.txt", "second\n")
			gittest.Run(t, worktree.Path, "push", "--quiet", "--set-upstream", "origin", worktree.Branch)

			// The forge merges the pull request and deletes its branch; the
			// local main branch stays behind.
			other := clone()
			testCase.merge(t, other, worktree.Branch)
			gittest.Run(t, other, "push", "--quiet", "origin", "main")
			gittest.Run(t, other, "push", "--quiet", "origin", "--delete", worktree.Branch)
			gittest.Run(t, repository, "fetch", "--quiet", "--prune")
			if testCase.after != nil {
				testCase.after(t, worktree.Path)
			}

			request := RemoveRequest{
				RepositoryPath: repository, WorktreePath: worktree.Path, Branch: worktree.Branch,
				BaseBranch: "main", DeleteBranch: true,
			}
			if risks := manager.RemovalRisks(ctx, request); risks.LostCommits != testCase.want {
				t.Fatalf("lost commits = %d, want %d", risks.LostCommits, testCase.want)
			}
			err = manager.Remove(ctx, request)
			if testCase.want == 0 && err != nil {
				t.Fatalf("Remove() of a merged branch = %v", err)
			}
			if testCase.want > 0 && !failures.Is(err, failures.KindUnmergedBranch) {
				t.Fatalf("Remove() error = %v, want an unmerged branch failure", err)
			}
		})
	}
}
