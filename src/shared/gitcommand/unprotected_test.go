package gitcommand_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// Without an agent in a sandbox, git runs exactly as it always did: the same
// arguments, and no variable more.
func TestUnprotectedCommandsAreLeftAsTheyAre(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the git of this test is a shell script")
	}
	folder := t.TempDir()
	script := "#!/bin/sh\necho \"$@\"\nenv | grep '^GIT_' | sort\n"
	if err := os.WriteFile(filepath.Join(folder, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, variable := range os.Environ() {
		if name, value, _ := strings.Cut(variable, "="); strings.HasPrefix(name, "GIT_") {
			t.Setenv(name, value)
			_ = os.Unsetenv(name)
		}
	}
	t.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	for name, protection := range map[string]*gitcommand.Protection{
		"no protection":    nil,
		"another folder's": {Folder: t.TempDir(), Applies: func(string) bool { return false }},
	} {
		gitcommand.Protect(protection)
		t.Cleanup(func() { gitcommand.Protect(nil) })
		for _, command := range []string{
			"status --porcelain", "-c core.quotePath=false diff", "add --all", "commit --file -", "push --set-upstream origin main", "fetch --prune",
			"pull --ff-only", "-c core.editor=true rebase main", "merge main", "worktree add path", "branch -D main", "tag mark", "switch main",
		} {
			output, err := gitcommand.NewRunner(t.TempDir()).Run(context.Background(), strings.Fields(command)...)
			if want := "-c core.longpaths=true " + command + "\nGIT_TERMINAL_PROMPT=0\n"; err != nil || output != want {
				t.Errorf("%s: git %s gave %q, %v", name, command, output, err)
			}
		}
	}
}
