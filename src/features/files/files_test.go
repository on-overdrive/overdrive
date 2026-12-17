package files

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

type fakeWorktrees map[string]string

func (worktrees fakeWorktrees) WorktreePath(taskID string) (string, error) {
	return worktrees[taskID], nil
}

func serviceOver(folder string) *Service {
	return NewService(fakeWorktrees{"task": folder})
}

func repositoryWithSources(t *testing.T) string {
	folder := gittest.NewRepository(t)
	gittest.WriteFile(t, folder, ".gitignore", "build/\n")
	gittest.WriteFile(t, folder, "a.go", "hello world\n")
	gittest.WriteFile(t, folder, "sub/b.go", "say Hello\n")
	gittest.WriteFile(t, folder, "build/c.go", "hello ignored\n")
	gittest.Run(t, folder, "add", ".gitignore", "a.go", "sub/b.go")
	return folder
}

func matchedPaths(result SearchResult) []string {
	paths := []string{}
	for _, file := range result.Files {
		paths = append(paths, file.Path)
	}
	return paths
}

func TestSearchFindsTheLinesOfEveryFileInAGitRepository(t *testing.T) {
	service := serviceOver(repositoryWithSources(t))

	result, err := service.Search(context.Background(), "task", Query{Text: "hello"})
	if err != nil {
		t.Fatal(err)
	}

	paths := strings.Join(matchedPaths(result), ",")
	if paths != "a.go,sub/b.go" {
		t.Fatalf("paths = %s", paths)
	}
	first := result.Files[0].Lines[0]
	if first.Number != 1 || first.Text != "hello world" || first.Start != 0 || first.End != 5 {
		t.Fatalf("first line = %+v", first)
	}
}

func TestSearchIncludesUntrackedFiles(t *testing.T) {
	folder := repositoryWithSources(t)
	gittest.WriteFile(t, folder, "new.txt", "hello again\n")

	result, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: "hello"})
	if err != nil {
		t.Fatal(err)
	}

	if paths := strings.Join(matchedPaths(result), ","); paths != "a.go,new.txt,sub/b.go" {
		t.Fatalf("paths = %s", paths)
	}
}

// Regression: a failure listing the files of the repository was dropped, and
// the search answered that nothing matched.
func TestSearchReportsAGitFailure(t *testing.T) {
	folder := repositoryWithSources(t)
	if err := os.WriteFile(filepath.Join(folder, ".git", "index"), []byte("not an index"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: "hello"}); err == nil {
		t.Fatal("a repository git cannot read gave no error")
	}
}

func TestSearchRespectsCaseSensitivity(t *testing.T) {
	service := serviceOver(repositoryWithSources(t))

	result, err := service.Search(context.Background(), "task", Query{Text: "Hello", CaseSensitive: true})
	if err != nil {
		t.Fatal(err)
	}

	if paths := strings.Join(matchedPaths(result), ","); paths != "sub/b.go" {
		t.Fatalf("paths = %s", paths)
	}
}

func TestSearchWalksAFolderOutsideGit(t *testing.T) {
	folder := t.TempDir()
	gittest.WriteFile(t, folder, "notes.txt", "hello there\n")
	gittest.WriteFile(t, folder, "image.bin", "hello\x00binary")

	result, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: "hello"})
	if err != nil {
		t.Fatal(err)
	}

	if paths := strings.Join(matchedPaths(result), ","); paths != "notes.txt" {
		t.Fatalf("paths = %s", paths)
	}
}

func TestSearchReportsAnInvalidRegularExpression(t *testing.T) {
	service := serviceOver(repositoryWithSources(t))

	_, err := service.Search(context.Background(), "task", Query{Text: "foo(", RegularExpression: true})

	if !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("err = %v", err)
	}
}

func TestSearchStopsAtTheCap(t *testing.T) {
	folder := gittest.NewRepository(t)
	gittest.WriteFile(t, folder, "many.txt", strings.Repeat("match\n", 1001))

	result, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: "match"})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Files[0].Lines) != 1000 || !result.Truncated {
		t.Fatalf("lines = %d, truncated = %v", len(result.Files[0].Lines), result.Truncated)
	}
}

func TestSearchKeepsAWindowAroundAMatchInALongLine(t *testing.T) {
	folder := gittest.NewRepository(t)
	longLine := strings.Repeat("a", 1_500_000) + "needle" + strings.Repeat("b", 1_000)
	gittest.WriteFile(t, folder, "long.txt", longLine+"\nneedle again\n")

	result, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: "needle"})
	if err != nil {
		t.Fatal(err)
	}

	lines := result.Files[0].Lines
	first := lines[0]
	if len(lines) != 2 || len(first.Text) != 2*matchContext+len("needle") {
		t.Fatalf("lines = %d, text length = %d", len(lines), len(first.Text))
	}
	if first.Text[first.Start:first.End] != "needle" {
		t.Fatalf("match = %q", first.Text[first.Start:first.End])
	}
}

func TestSearchStopsWhenItsContextIsCancelled(t *testing.T) {
	folder := gittest.NewRepository(t)
	gittest.WriteFile(t, folder, "a.txt", "match\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, _ := serviceOver(folder).Search(ctx, "task", Query{Text: "match"})

	if len(result.Files) != 0 {
		t.Fatalf("files = %v", result.Files)
	}
}

func TestSearchTruncatesWhenItsDeadlineHasPassed(t *testing.T) {
	folder := gittest.NewRepository(t)
	gittest.WriteFile(t, folder, "a.txt", "match\n")
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	result, _ := serviceOver(folder).Search(ctx, "task", Query{Text: "match"})

	if !result.Truncated {
		t.Fatal("a search stopped by its deadline must be truncated")
	}
}

func TestSearchIgnoresTheCarriageReturnOfWindowsLines(t *testing.T) {
	folder := gittest.NewRepository(t)
	gittest.WriteFile(t, folder, "windows.txt", "first foo\r\nsecond\r\n")

	result, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: "foo$", RegularExpression: true})
	if err != nil {
		t.Fatal(err)
	}

	lines := result.Files[0].Lines
	if len(lines) != 1 || lines[0].Text != "first foo" {
		t.Fatalf("lines = %v", lines)
	}
}

func TestReadAndWriteRefusePathsOutsideTheWorkspace(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "workspace")
	gittest.WriteFile(t, root, "outside.txt", "secret")
	gittest.WriteFile(t, folder, "inside.txt", "inside")
	paths := []string{"../outside.txt", filepath.Join(root, "outside.txt")}
	if err := os.Symlink(filepath.Join(root, "outside.txt"), filepath.Join(folder, "link.txt")); err == nil {
		paths = append(paths, "link.txt")
	} else {
		t.Log("symbolic links unavailable, link case skipped")
	}
	service := serviceOver(folder)

	for _, path := range paths {
		_, readErr := service.Read("task", path)
		_, writeErr := service.Write("task", path, "changed", "")
		_, versionErr := service.Version("task", path)
		if !failures.Is(readErr, failures.KindInvalidInput) || !failures.Is(writeErr, failures.KindInvalidInput) || !failures.Is(versionErr, failures.KindInvalidInput) {
			t.Errorf("%s: read %v, write %v, version %v", path, readErr, writeErr, versionErr)
		}
	}
	content, _ := os.ReadFile(filepath.Join(root, "outside.txt"))
	if string(content) != "secret" {
		t.Fatalf("outside file = %q", content)
	}
}

func TestReadReportsAMissingFile(t *testing.T) {
	_, err := serviceOver(t.TempDir()).Read("task", "missing.txt")

	if !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteRefusesAStaleVersion(t *testing.T) {
	folder := t.TempDir()
	gittest.WriteFile(t, folder, "a.txt", "one")
	service := serviceOver(folder)
	content, err := service.Read("task", "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	gittest.WriteFile(t, folder, "a.txt", "changed elsewhere")

	_, err = service.Write("task", "a.txt", "mine", content.Version)

	if !failures.Is(err, failures.KindConflict) {
		t.Fatalf("err = %v", err)
	}
	disk, _ := os.ReadFile(filepath.Join(folder, "a.txt"))
	if string(disk) != "changed elsewhere" {
		t.Fatalf("disk = %q", disk)
	}
}

func TestWriteKeepsWindowsLineEndings(t *testing.T) {
	folder := t.TempDir()
	gittest.WriteFile(t, folder, "a.txt", "a\r\nb\r\n")
	service := serviceOver(folder)
	content, err := service.Read("task", "a.txt")
	if err != nil {
		t.Fatal(err)
	}

	version, err := service.Write("task", "a.txt", content.Text+"c\n", content.Version)
	if err != nil {
		t.Fatal(err)
	}

	disk, _ := os.ReadFile(filepath.Join(folder, "a.txt"))
	if string(disk) != "a\r\nb\r\nc\r\n" {
		t.Fatalf("disk = %q", disk)
	}
	current, _ := service.Version("task", "a.txt")
	if current != version {
		t.Fatalf("version = %s, want %s", version, current)
	}
}

func TestWriteWithoutVersionCreatesAMissingFileOnly(t *testing.T) {
	folder := t.TempDir()
	service := serviceOver(folder)

	_, createErr := service.Write("task", "new.txt", "created", "")
	_, overwriteErr := service.Write("task", "new.txt", "again", "")

	disk, _ := os.ReadFile(filepath.Join(folder, "new.txt"))
	if createErr != nil || string(disk) != "created" {
		t.Fatalf("create: %v, disk = %q", createErr, disk)
	}
	if !failures.Is(overwriteErr, failures.KindConflict) {
		t.Fatalf("overwrite: %v", overwriteErr)
	}
}

func TestSearchMatchesARegularExpressionInAGitRepository(t *testing.T) {
	folder := gittest.NewRepository(t)
	gittest.WriteFile(t, folder, "numbers.txt", "no digits\nversion 2024\n")

	result, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: `\d+`, RegularExpression: true})
	if err != nil {
		t.Fatal(err)
	}

	line := result.Files[0].Lines[0]
	if len(result.Files) != 1 || line.Number != 2 || line.Start != 8 || line.End != 12 {
		t.Fatalf("result = %+v", result)
	}
}

func TestSearchSkipsSymbolicLinks(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "workspace")
	gittest.WriteFile(t, root, "outside.txt", "hello secret")
	gittest.WriteFile(t, folder, "inside.txt", "hello inside")
	if err := os.Symlink(filepath.Join(root, "outside.txt"), filepath.Join(folder, "link.txt")); err != nil {
		t.Skip("symbolic links unavailable")
	}

	result, err := serviceOver(folder).Search(context.Background(), "task", Query{Text: "hello"})
	if err != nil {
		t.Fatal(err)
	}

	if paths := strings.Join(matchedPaths(result), ","); paths != "inside.txt" {
		t.Fatalf("paths = %s", paths)
	}
}

func TestVersionOfAFileInAMissingFolderIsEmpty(t *testing.T) {
	service := serviceOver(t.TempDir())

	version, err := service.Version("task", "gone/deeper/file.txt")
	_, readErr := service.Read("task", "gone/deeper/file.txt")

	if err != nil || version != "" {
		t.Fatalf("version = %q, err = %v", version, err)
	}
	if !failures.Is(readErr, failures.KindNotFound) {
		t.Fatalf("read err = %v", readErr)
	}
}
