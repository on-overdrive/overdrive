package gitcommand_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// confineIn protects every folder, with the temporary folders in the given one.
func confineIn(t *testing.T, temporaryFolders string) *[]gitcommand.Workplace {
	t.Helper()
	workplaces := &[]gitcommand.Workplace{}
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: temporaryFolders, Applies: func(string) bool { return true },
		Confine: func(workplace gitcommand.Workplace) (gitcommand.Sandbox, error) {
			*workplaces = append(*workplaces, workplace)
			return gittest.Sandbox{}, nil
		},
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	return workplaces
}

// An agent may write to the shared temporary folder, and replace by a link what
// is made there. A push tries the sandbox first, with a folder of its own.
func TestTheTemporaryFoldersAreNotAmongThoseOfAgents(t *testing.T) {
	repository, _ := cloneOf(t)
	temporaryFolders, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	workplaces := confineIn(t, temporaryFolders)
	for _, arguments := range [][]string{{"commit", "--allow-empty", "--message", "more"}, {"push", "--quiet"}} {
		*workplaces = nil
		run(t, repository, arguments...)
		if len(*workplaces) == 0 {
			t.Errorf("git %v was not confined: the test proves nothing", arguments)
		}
		for _, workplace := range *workplaces {
			if filepath.Dir(workplace.TemporaryFolder) != temporaryFolders {
				t.Errorf("git %v got %s, want a folder in %s", arguments, workplace.TemporaryFolder, temporaryFolders)
			}
		}
	}
	if left, err := os.ReadDir(temporaryFolders); err != nil || len(left) > 0 {
		t.Errorf("%v are left, %v", left, err)
	}
}

func TestNothingRunsWithoutAPlaceForTheTemporaryFolders(t *testing.T) {
	repository, _ := cloneOf(t)
	workplaces := confineIn(t, "")
	before := gittest.Run(t, repository, "rev-parse", "HEAD")
	for _, arguments := range [][]string{{"commit", "--allow-empty", "--message", "more"}, {"push", "--quiet"}} {
		_, err := gitcommand.NewRunner(repository).Run(context.Background(), arguments...)
		var unavailable *gitcommand.SandboxError
		if !errors.As(err, &unavailable) {
			t.Errorf("git %v gave %v", arguments, err)
		}
	}
	if after := gittest.Run(t, repository, "rev-parse", "HEAD"); after != before || len(*workplaces) > 0 {
		t.Errorf("git ran in %v", *workplaces)
	}
}
