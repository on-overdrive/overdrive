package worktrees

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// holdFolder keeps a folder from being removed, as a program working in it
// does on Windows, until the returned function runs.
func holdFolder(t *testing.T, path string) (release func()) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions do not hold a folder here")
	}
	parent := filepath.Dir(path)
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatal(err)
	}
	release = func() { _ = os.Chmod(parent, 0o700) }
	t.Cleanup(release)
	return release
}

func TestRemoveDoesNotFailOnAnEmptyFolderAProgramHolds(t *testing.T) {
	repository := gittest.NewRepository(t)
	manager := NewManager()
	ctx := context.Background()
	worktree, err := manager.Create(ctx, CreateRequest{
		RepositoryPath: repository, BaseBranch: "main", Directory: filepath.Join(t.TempDir(), "worktrees"),
		Title: "Held", StartPoint: StartPoint{Kind: StartPointKindBase},
	})
	if err != nil {
		t.Fatal(err)
	}
	release := holdFolder(t, worktree.Path)

	err = manager.Remove(ctx, RemoveRequest{
		RepositoryPath: repository, WorktreePath: worktree.Path,
		Branch: worktree.Branch, BaseBranch: "main", DeleteBranch: true,
	})
	if err != nil {
		t.Fatalf("Remove() = %v", err)
	}
	if branches := gittest.Run(t, repository, "branch", "--list", worktree.Branch); strings.TrimSpace(branches) != "" {
		t.Fatalf("branch %s is left", worktree.Branch)
	}
	if !holdsNoFile(worktree.Path) {
		t.Fatal("the folder still holds files")
	}

	release()
	removeOnceReleased(worktree.Path, 1, 0)
	if _, err := os.Stat(worktree.Path); !os.IsNotExist(err) {
		t.Fatalf("the folder is left once released: %v", err)
	}
}

func TestRemoveOnceReleasedLeavesAFolderThatServesAgain(t *testing.T) {
	folder := t.TempDir()
	if err := os.Mkdir(filepath.Join(folder, "empty"), 0o700); err != nil {
		t.Fatal(err)
	}
	gittest.WriteFile(t, folder, "notes.txt", "mine\n")
	removeOnceReleased(folder, 3, time.Millisecond)
	for _, name := range []string{"empty", "notes.txt"} {
		if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
			t.Errorf("%s was removed: %v", name, err)
		}
	}
}

func TestLeftoverFailureTellsAProgramFromTheRest(t *testing.T) {
	if err := leftoverFailure("/worktree", errors.New("it still holds files")); !failures.Is(err, failures.KindConflict) {
		t.Errorf("leftoverFailure() = %v, want a conflict", err)
	}
	held := &fs.PathError{Op: "remove", Path: "/worktree/app.jar", Err: inUseError}
	if err := leftoverFailure("/worktree", held); !failures.Is(err, failures.KindInUse) || !strings.Contains(err.Error(), "app.jar") {
		t.Errorf("leftoverFailure() = %v, want the file in use", err)
	}
}
