package sourcecontrol

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func stagedDiff(t *testing.T, repository string) string {
	t.Helper()
	output, err := gitcommand.NewRunner(repository).Run(context.Background(), "diff", "--cached")
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func TestStageHunkStagesOnlyThatHunk(t *testing.T) {
	repository := gittest.NewRepository(t)
	lines := make([]string, 20)
	for index := range lines {
		lines[index] = "line"
	}
	gittest.WriteFile(t, repository, "file.txt", strings.Join(lines, "\n")+"\n")
	gittest.Run(t, repository, "add", "file.txt")
	gittest.Run(t, repository, "commit", "--message", "add file")

	lines[0] = "first changed"
	lines[19] = "last changed"
	gittest.WriteFile(t, repository, "file.txt", strings.Join(lines, "\n")+"\n")

	firstHunk := domain.Hunk{OldStart: 1, OldLines: 4, NewStart: 1, NewLines: 4, Lines: []domain.DiffLine{
		{Kind: domain.DiffLineKindDeletion, Content: "line"},
		{Kind: domain.DiffLineKindAddition, Content: "first changed"},
		{Kind: domain.DiffLineKindContext, Content: "line"},
		{Kind: domain.DiffLineKindContext, Content: "line"},
		{Kind: domain.DiffLineKindContext, Content: "line"},
	}}
	service := NewService(nil)
	if err := service.StageHunk(HunkRequest{WorktreePath: repository, Path: "file.txt", Hunk: firstHunk}); err != nil {
		t.Fatalf("StageHunk() error = %v", err)
	}

	staged := stagedDiff(t, repository)
	if !strings.Contains(staged, "+first changed") || strings.Contains(staged, "+last changed") {
		t.Fatalf("staged diff:\n%s", staged)
	}

	if err := service.UnstageHunk(HunkRequest{WorktreePath: repository, Path: "file.txt", Hunk: firstHunk}); err != nil {
		t.Fatalf("UnstageHunk() error = %v", err)
	}
	if staged := stagedDiff(t, repository); staged != "" {
		t.Fatalf("staged diff after unstaging:\n%s", staged)
	}
}

func TestCommitRequiresAMessageAndStagedChanges(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "config", "user.name", "Test")
	gittest.Run(t, repository, "config", "user.email", "test@example.com")
	service := NewService(nil)

	if _, err := service.Commit(repository, "   "); err == nil {
		t.Fatal("an empty message must be refused")
	}
	if _, err := service.Commit(repository, "nothing staged"); err == nil {
		t.Fatal("a commit without staged changes must be refused")
	}

	gittest.WriteFile(t, repository, "new.txt", "new\n")
	if err := service.StageFiles(repository, []string{"new.txt"}); err != nil {
		t.Fatal(err)
	}
	hash, err := service.Commit(repository, "add new file")
	if err != nil || len(hash) < 7 {
		t.Fatalf("Commit() = %q, %v", hash, err)
	}
}

func TestDiscardFilesDeletesUntrackedAndRestoresTracked(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "README.md", "changed\n")
	gittest.WriteFile(t, repository, "scratch.txt", "temporary\n")

	if err := NewService(nil).DiscardFiles(repository, []string{"README.md", "scratch.txt"}); err != nil {
		t.Fatal(err)
	}
	if content, _ := os.ReadFile(filepath.Join(repository, "README.md")); string(content) != "# test\n" {
		t.Fatalf("README.md = %q", content)
	}
	if _, err := os.Stat(filepath.Join(repository, "scratch.txt")); !os.IsNotExist(err) {
		t.Fatal("scratch.txt still exists")
	}
}

func TestDiscardFilesNeverDeletesOutsideAFileOfTheWorktree(t *testing.T) {
	repository := gittest.NewRepository(t)
	elsewhere := t.TempDir()
	gittest.WriteFile(t, elsewhere, "kept.txt", "kept\n")
	if err := os.Symlink(elsewhere, filepath.Join(repository, "link")); err != nil {
		t.Skip("symbolic links unavailable")
	}

	for _, path := range []string{"", ".", "./", "..", "../outside", "/etc", "link/kept.txt"} {
		if err := NewService(nil).DiscardFiles(repository, []string{path}); err == nil {
			t.Errorf("discarding %q should be refused", path)
		}
	}
	if _, err := os.Stat(filepath.Join(repository, "README.md")); err != nil {
		t.Fatalf("the worktree lost its files: %v", err)
	}
	if _, err := os.Stat(filepath.Join(elsewhere, "kept.txt")); err != nil {
		t.Fatalf("a file behind a link was deleted: %v", err)
	}
}

func TestDiscardFilesDeletesALinkNotWhatItLeadsTo(t *testing.T) {
	repository := gittest.NewRepository(t)
	elsewhere := t.TempDir()
	gittest.WriteFile(t, elsewhere, "kept.txt", "kept\n")
	if err := os.Symlink(elsewhere, filepath.Join(repository, "link")); err != nil {
		t.Skip("symbolic links unavailable")
	}

	if err := NewService(nil).DiscardFiles(repository, []string{"link"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(repository, "link")); !os.IsNotExist(err) {
		t.Fatal("the link still exists")
	}
	if _, err := os.Stat(filepath.Join(elsewhere, "kept.txt")); err != nil {
		t.Fatalf("the folder the link led to lost its files: %v", err)
	}
}

func TestParseBranchStatus(t *testing.T) {
	status := parseBranchStatus("# branch.oid abc\n# branch.head feature\n# branch.upstream origin/feature\n# branch.ab +2 -1\n")
	if status != (Status{Branch: "feature", Upstream: "origin/feature", Ahead: 2, Behind: 1}) {
		t.Fatalf("parseBranchStatus() = %+v", status)
	}
}
