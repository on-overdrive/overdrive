package contexts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

const ofTheUser = "of the user\n"

// worktreeWithLink is a worktree an agent in a sandbox could write, where an
// entry leads to a folder it may not write.
func worktreeWithLink(t *testing.T, entry string, target string) (worktree string, outside string) {
	t.Helper()
	worktree, outside = t.TempDir(), t.TempDir()
	gittest.WriteFile(t, outside, contextFileName, ofTheUser)
	gittest.WriteFile(t, outside, handoffFileName, ofTheUser)
	link := filepath.Join(worktree, filepath.FromSlash(entry))
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, target), link); err != nil {
		t.Skip("no links here:", err)
	}
	gitcommand.Protect(&gitcommand.Protection{Folder: t.TempDir(), Applies: func(directory string) bool { return directory == worktree }})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	return worktree, outside
}

// What Overdrive writes for an agent goes through no link an agent left, or
// committed in the branch of the task.
func TestTheFilesForAnAgentFollowNoLink(t *testing.T) {
	spoken := RenderRequest{TaskTitle: "Cart", RunsApplication: true}
	for name, write := range map[string]func(worktree string) (string, error){
		contextFileName: func(worktree string) (string, error) { return Write(worktree, spoken) },
		handoffFileName: func(worktree string) (string, error) {
			return WriteHandoff(worktree, HandoffRequest{TaskTitle: "Cart"})
		},
		"no context": func(worktree string) (string, error) { return Write(worktree, RenderRequest{}) },
	} {
		for entry, target := range map[string]string{
			ContextDirectory:                         "",
			ContextDirectory + "/" + contextFileName: contextFileName,
			ContextDirectory + "/" + handoffFileName: handoffFileName,
		} {
			worktree, outside := worktreeWithLink(t, entry, target)
			path, err := write(worktree)
			for _, kept := range []string{contextFileName, handoffFileName} {
				if content, err := os.ReadFile(filepath.Join(outside, kept)); err != nil || string(content) != ofTheUser {
					t.Errorf("%s through %s: outside, %s holds %q, %v", name, entry, kept, content, err)
				}
			}
			if entry == ContextDirectory || path == "" {
				continue
			}
			// A link in place of the file gives way to it.
			if information, statError := os.Lstat(path); err != nil || statError != nil || !information.Mode().IsRegular() {
				t.Errorf("%s through %s: the file is not written: %v, %v", name, entry, err, statError)
			}
		}
	}
}

func TestTheFilesForAnAgentAreWrittenAgain(t *testing.T) {
	for _, protected := range []bool{false, true} {
		worktree := t.TempDir()
		if protected {
			gitcommand.Protect(&gitcommand.Protection{Folder: t.TempDir(), Applies: func(string) bool { return true }})
			t.Cleanup(func() { gitcommand.Protect(nil) })
		}
		for _, title := range []string{"First", "Second"} {
			path, err := Write(worktree, RenderRequest{TaskTitle: title, RunsApplication: true})
			if err != nil {
				t.Fatal(err)
			}
			want := Render(RenderRequest{TaskTitle: title, RunsApplication: true})
			if content, err := os.ReadFile(path); err != nil || string(content) != want {
				t.Errorf("protected = %t: the context is %q, %v", protected, content, err)
			}
		}
		if path, err := Write(worktree, RenderRequest{}); err != nil || path != "" {
			t.Errorf("protected = %t: %q, %v", protected, path, err)
		}
		if left, err := os.ReadDir(filepath.Join(worktree, ContextDirectory)); err != nil || len(left) > 0 {
			t.Errorf("protected = %t: %v are left, %v", protected, left, err)
		}
	}
}
