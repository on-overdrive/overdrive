package confinement

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestATemporaryFolderIsInTheFolderGiven(t *testing.T) {
	parent := filepath.Join(resolvedFolder(t), "data", "temporary")
	first, removeFirst, err := MakeTemporaryFolder(parent)
	if err != nil {
		t.Fatal(err)
	}
	second, removeSecond, err := MakeTemporaryFolder(parent)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || filepath.Dir(first) != parent || filepath.Dir(second) != parent {
		t.Errorf("folders = %s and %s, want two in %s", first, second, parent)
	}
	removeFirst()
	if _, err := os.Stat(first); err == nil {
		t.Error("the folder is still there")
	}
	if _, err := os.Stat(second); err != nil {
		t.Errorf("the other folder is gone: %v", err)
	}
	removeSecond()
}

// Nothing may make these folders in the shared temporary folder by mistake.
func TestATemporaryFolderNeedsAFolderOfOverdrive(t *testing.T) {
	for _, parent := range []string{"", "relative"} {
		if folder, _, err := MakeTemporaryFolder(parent); err == nil {
			t.Errorf("made %s in %q", folder, parent)
		}
	}
	root := resolvedFolder(t)
	outside, link := filepath.Join(root, "outside"), filepath.Join(root, "link")
	makeFolders(t, outside)
	replaceByLink(t, link, outside)
	if folder, _, err := MakeTemporaryFolder(link); err == nil {
		t.Errorf("made %s through a link", folder)
	}
}

func TestRemovingATemporaryFolderFollowsNoLink(t *testing.T) {
	root := resolvedFolder(t)
	outside := filepath.Join(root, "outside")
	makeFolders(t, outside)
	kept := filepath.Join(outside, "kept")
	if err := os.WriteFile(kept, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Closed, so that a change of its mode shows.
	if err := os.Chmod(outside, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(outside, 0o700) })
	before, err := os.Stat(outside)
	if err != nil {
		t.Fatal(err)
	}
	for _, replaced := range []bool{false, true} {
		folder, remove, err := MakeTemporaryFolder(filepath.Join(root, "temporary"))
		if err != nil {
			t.Fatal(err)
		}
		if replaced {
			replaceByLink(t, folder, outside)
		} else {
			closed := filepath.Join(folder, "modules")
			makeFolders(t, filepath.Join(closed, "inner"))
			replaceByLink(t, filepath.Join(closed, "link"), outside)
			if err := os.Chmod(closed, 0o500); err != nil {
				t.Fatal(err)
			}
		}
		remove()
		if _, err := os.Lstat(folder); err == nil {
			t.Errorf("replaced = %t: the folder is still there", replaced)
		}
		if content, err := os.ReadFile(kept); err != nil || string(content) != "mine" {
			t.Errorf("replaced = %t: the file outside holds %q, %v", replaced, content, err)
		}
		if after, err := os.Stat(outside); err != nil || after.Mode() != before.Mode() {
			t.Errorf("replaced = %t: the folder outside changed: %v, %v", replaced, after.Mode(), err)
		}
	}
}

func TestWhatAStopOfOverdriveLeftIsRemoved(t *testing.T) {
	parent := resolvedFolder(t)
	old, recent := filepath.Join(parent, "old"), filepath.Join(parent, "recent")
	makeFolders(t, filepath.Join(old, "inner"), recent)
	past := time.Now().Add(-2 * abandonedFolderAge)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	_, remove, err := MakeTemporaryFolder(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer remove()
	if _, err := os.Stat(old); err == nil {
		t.Error("the abandoned folder is still there")
	}
	if _, err := os.Stat(recent); err != nil {
		t.Errorf("a folder in use is gone: %v", err)
	}
}
