package process

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// systemSuffixes end the names of files not built for Windows.
var systemSuffixes = []string{"_test.go", "_unix.go", "_darwin.go", "_linux.go"}

// showsNoConsole are the files that start a process without this package.
var showsNoConsole = map[string]string{
	"features/agents/claudecode/shell_commands.go": "runs pgrep, which Windows lacks",
	"shared/executablelookup/login_shell.go":       "asks the login shell, which Windows lacks",
	"shared/gittest/gittest.go":                    "serves the tests",
	"shared/process/tree_windows.go":               "is in this package, and hides it",
	"shared/terminalhost/launcher.go":              "detaches the host, without a console",
}

// TestEveryCommandHidesItsConsole keeps a console from flashing over the
// interface on Windows each time a command runs.
func TestEveryCommandHidesItsConsole(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		for _, suffix := range systemSuffixes {
			if strings.HasSuffix(path, suffix) {
				return nil
			}
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if _, excepted := showsNoConsole[filepath.ToSlash(name)]; excepted {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		started := strings.Count(string(content), "exec.Command(") + strings.Count(string(content), "exec.CommandContext(")
		if hidden := strings.Count(string(content), "process.HideConsole"); hidden < started {
			t.Errorf("%s starts %d commands and hides the console of %d", name, started, hidden)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
