package applicationpaths

import (
	"path/filepath"
	"testing"
)

func TestTheDataCanLiveInAnotherFolder(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "fresh")
	t.Setenv(dataDirectoryVariable, directory)
	paths, err := Resolve()
	if err != nil {
		t.Fatal(err)
	}
	if paths.Root != directory || paths.DatabaseFile() != filepath.Join(directory, "overdrive.db") {
		t.Fatalf("paths = %+v, want them under %s", paths, directory)
	}
}

// A temporary folder with a space in its path breaks the scripts that do not
// quote it, and one with a long path the sockets.
func TestTheTemporaryFoldersOfTheSandboxesHaveAPlainPath(t *testing.T) {
	for _, usual := range []struct{ root, want string }{
		{"/Users/someone/Library/Application Support/overdrive", "/Users/someone/Library/overdrive/temporary"},
		{"/home/someone/.config/overdrive", "/home/someone/.config/overdrive/temporary"},
		{"/elsewhere/data", "/elsewhere/data/temporary"},
	} {
		got := Paths{Root: filepath.FromSlash(usual.root)}.SandboxTemporaryDirectory()
		if got != filepath.FromSlash(usual.want) {
			t.Errorf("for %s: %s, want %s", usual.root, got, usual.want)
		}
	}
}
