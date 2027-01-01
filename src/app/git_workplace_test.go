package app

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func confinedFor(t *testing.T, exposed string, workplace gitcommand.Workplace) confinement.Command {
	t.Helper()
	workplace.TemporaryFolder = t.TempDir()
	source := gitSandbox{paths: applicationpaths.Paths{Root: t.TempDir()}, exposes: func(path string) bool {
		return exposed != "" && (path == exposed || strings.HasPrefix(path, exposed+string(filepath.Separator)))
	}}
	sandbox, err := source.confine(workplace)
	if err != nil {
		t.Fatal(err)
	}
	return sandbox.(confinement.Command)
}

// The configuration is open to what changes it only, and then no checkout is.
func TestAdministrationOpensTheGitFolderAlone(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	shared := filepath.Join(planted.Repository, ".git")
	configuration, hooks := filepath.Join(shared, "config"), filepath.Join(shared, "hooks")
	usual := confinedFor(t, "", gitcommand.Workplace{Directory: planted.Worktree})
	if !slices.Contains(usual.ProtectedPaths, configuration) || !slices.Contains(usual.ProtectedPaths, hooks) {
		t.Errorf("the usual protection is %v", usual.ProtectedPaths)
	}
	administering := confinedFor(t, "", gitcommand.Workplace{Directory: planted.Worktree, Administers: true})
	if slices.Contains(administering.WritableFolders, planted.Worktree) || !slices.Contains(administering.WritableFolders, shared) {
		t.Errorf("it writes to %v", administering.WritableFolders)
	}
	if !slices.Contains(administering.ProtectedPaths, hooks) {
		t.Error("the hooks are open")
	}
	if got := slices.Contains(administering.ProtectedPaths, configuration); got != (runtime.GOOS == "windows") {
		t.Errorf("the configuration is protected: %t", got)
	}
}

// A sandbox follows the links to what it opens: it opens nothing an agent could
// have replaced by one.
func TestAWorktreeOpensWhatNoAgentReplaces(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	inside := filepath.Join(planted.Repository, "places", "fresh")
	confined := confinedFor(t, planted.Repository, gitcommand.Workplace{Directory: planted.Repository, Target: inside})
	if !slices.Contains(confined.WritableFolders, planted.Repository) || slices.Contains(confined.WritableFolders, inside) {
		t.Errorf("it writes to %v", confined.WritableFolders)
	}
	beside := filepath.Join(filepath.Dir(planted.Repository), "fresh")
	confined = confinedFor(t, planted.Repository, gitcommand.Workplace{Directory: planted.Repository, Target: beside})
	if !slices.Contains(confined.WritableFolders, beside) || slices.Contains(confined.WritableFolders, planted.Repository) {
		t.Errorf("it writes to %v", confined.WritableFolders)
	}
}
