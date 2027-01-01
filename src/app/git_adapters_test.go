package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

type sandboxedFolders struct {
	folders []string
	err     error
}

func (folders sandboxedFolders) SandboxedFolders() ([]string, error) {
	return folders.folders, folders.err
}

func TestSandboxedRepositoriesHoldWhatTheirAgentsCouldWrite(t *testing.T) {
	repository, other := gittest.NewRepository(t), gittest.NewRepository(t)
	linked := filepath.Join(t.TempDir(), "linked")
	gittest.Run(t, repository, "worktree", "add", "-b", "linked", linked)
	// An agent led the worktree of its task to a repository of its own.
	diverted := t.TempDir()
	gittest.WriteFile(t, diverted, ".git", "gitdir: "+filepath.Join(other, ".git")+"\n")

	sandboxed := sandboxedRepositories{folders: sandboxedFolders{folders: []string{repository, diverted, filepath.Join(t.TempDir(), "gone")}}}
	for directory, want := range map[string]bool{
		repository:                          true,
		filepath.Join(repository, "source"): true,
		linked:                              true,
		diverted:                            true,
		t.TempDir():                         false,
	} {
		if got := sandboxed.holds(directory); got != want {
			t.Errorf("holds(%s) = %t, want %t", directory, got, want)
		}
	}
	if (sandboxedRepositories{folders: sandboxedFolders{}}).holds(repository) {
		t.Error("a repository is held without any agent in a sandbox")
	}
	if !(sandboxedRepositories{folders: sandboxedFolders{err: errors.New("locked")}}).holds(other) {
		t.Error("a repository is not held although nobody can tell")
	}
}

// The services wired together protect the reads once an agent ran in a sandbox,
// and not before.
func TestReadsAreProtectedOnceAnAgentRanInASandbox(t *testing.T) {
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	featureServices, err := newServicesAt(paths, terminalhost.Local{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gitcommand.ProtectReads(nil) })
	defer featureServices.shutdown()
	planted := gittest.PlantPrograms(t)
	project, err := featureServices.Projects.Add(planted.Repository)
	if err != nil {
		t.Fatal(err)
	}
	task := domain.Task{ID: "task", ProjectID: project.ID, Kind: domain.TaskKindWorktree, Title: "Task", Branch: gittest.PlantedBranch,
		WorktreePath: planted.Worktree, ProviderIdentifier: "claude-code", Status: domain.TaskStatusIdle, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := featureServices.taskRepository.Save(task); err != nil {
		t.Fatal(err)
	}
	session := domain.AgentSession{ID: "session", TaskID: task.ID, TerminalID: "terminal", ProviderIdentifier: "claude-code", StartedAt: time.Now(), Sandbox: domain.SandboxChoiceOff}
	if err := featureServices.sessions.Start(session); err != nil {
		t.Fatal(err)
	}
	readChanges := func() []string {
		t.Helper()
		planted.Edit(t)
		if _, err := featureServices.Diffs.Unstaged(planted.Worktree); err != nil {
			t.Fatal(err)
		}
		return planted.Ran(t)
	}
	planted.Ran(t)
	if ran := readChanges(); len(ran) == 0 {
		t.Error("the changes of an agent without a sandbox are read another way")
	}

	session.Sandbox = domain.SandboxChoiceOn
	if err := featureServices.sessions.Reopen(session); err != nil {
		t.Fatal(err)
	}
	if ran := readChanges(); len(ran) > 0 {
		t.Errorf("git ran %v", ran)
	}
	if _, err := os.Stat(paths.GitReadsDirectory()); err != nil && runtime.GOOS != "windows" {
		t.Error(err)
	}
}
