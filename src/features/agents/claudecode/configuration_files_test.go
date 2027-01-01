package claudecode

import (
	"path/filepath"
	"testing"
)

func TestTheConfigurationFilesFollowTheDefaultAccount(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	provider := New()
	expectDirectory := func(directory string) {
		t.Helper()
		for _, file := range provider.ConfigurationFiles() {
			if file.Path != filepath.Join(directory, file.Name) {
				t.Fatalf("path = %q, expected it in %q", file.Path, directory)
			}
		}
	}
	expectDirectory(home)

	account := ""
	provider.UseDefaultAccount(func() string { return account })
	expectDirectory(home)
	account = work
	expectDirectory(work)
}
