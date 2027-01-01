package worktrees

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFolderSizeAddsUpNestedFilesWithoutFollowingLinks(t *testing.T) {
	folder, outside := t.TempDir(), t.TempDir()
	nested := filepath.Join(folder, "node_modules", "package")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	for path, size := range map[string]int{
		filepath.Join(folder, "main.go"):   100,
		filepath.Join(nested, "index.js"):  2000,
		filepath.Join(outside, "large.js"): 50_000,
	} {
		if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink(outside, filepath.Join(folder, "linked")); err != nil {
			t.Fatal(err)
		}
	}
	size, err := folderSize(context.Background(), folder)
	if err != nil || size != 2100 {
		t.Fatalf("size = %d, %v; want 2100", size, err)
	}
}

func TestFolderSizeFailsOnAMissingFolder(t *testing.T) {
	if _, err := folderSize(context.Background(), filepath.Join(t.TempDir(), "gone")); err == nil {
		t.Fatal("a missing folder has no size")
	}
}
