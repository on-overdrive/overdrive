package workspacepath

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveKeepsPathsInTheFolder(t *testing.T) {
	folder := t.TempDir()
	elsewhere := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "inside.txt"), []byte("inside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(folder, "link")); err != nil {
		t.Skip("symbolic links unavailable")
	}

	cases := []struct {
		path    string
		allowed bool
	}{
		{"inside.txt", true},
		{"new/folder/file.txt", true},
		{"", false},
		{"../outside.txt", false},
		{"/etc/hosts", false},
		{"link/file.txt", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.path, func(t *testing.T) {
			_, err := Resolve(folder, testCase.path)
			if (err == nil) != testCase.allowed {
				t.Errorf("Resolve(%q) error = %v, allowed %v", testCase.path, err, testCase.allowed)
			}
		})
	}
}
