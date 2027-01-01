package tasks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// The plugin of an agent is a program: through a link, it would replace another
// one of the user.
func TestTheFilesOfAnAgentFollowNoLink(t *testing.T) {
	const relative = ".opencode/plugin/overdrive.js"
	for entry, target := range map[string]string{"": "", ".opencode": "", ".opencode/plugin": "plugin", relative: "plugin/overdrive.js"} {
		worktree, outside := t.TempDir(), t.TempDir()
		kept := filepath.Join(outside, "plugin", "overdrive.js")
		if err := os.MkdirAll(filepath.Dir(kept), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(kept, []byte("of the user\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if entry != "" {
			link := filepath.Join(worktree, filepath.FromSlash(entry))
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(outside, filepath.FromSlash(target)), link); err != nil {
				t.Skip("no links here:", err)
			}
		}
		gitcommand.Protect(&gitcommand.Protection{Folder: t.TempDir(), Applies: func(directory string) bool { return directory == worktree }})
		t.Cleanup(func() { gitcommand.Protect(nil) })

		path := filepath.Join(worktree, filepath.FromSlash(relative))
		err := (&Orchestrator{}).writeGeneratedFiles(domain.Task{WorktreePath: worktree}, domain.Project{}, []GeneratedFile{{Path: path, Content: "generated\n"}})
		if content, err := os.ReadFile(kept); err != nil || string(content) != "of the user\n" {
			t.Errorf("through %q: the file outside holds %q, %v", entry, content, err)
		}
		written := entry == "" || entry == relative
		if (err == nil) != written {
			t.Errorf("through %q: error = %v", entry, err)
		}
		if content, err := os.ReadFile(path); written && (err != nil || string(content) != "generated\n") {
			t.Errorf("through %q: the file holds %q, %v", entry, content, err)
		}
	}
}
