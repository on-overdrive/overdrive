package app

import (
	"os"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// The worktree git was making when the application closed is there, and known to
// its task.
func TestClosingKeepsTheWorktreeBeingCreated(t *testing.T) {
	repository := gittest.NewRepository(t)
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	application, err := newServicesAt(paths, pipedSpawner{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.shutdown)
	project, err := application.Projects.Add(repository)
	if err != nil {
		t.Fatal(err)
	}
	created, err := application.Tasks.Create(tasks.CreateRequest{
		ProjectID: project.ID, Title: "New", ProviderIdentifier: "claude-code", WithoutAgent: true, StartPoint: tasks.StartPoint{Kind: "base"},
	})
	if err != nil {
		t.Fatal(err)
	}
	application.shutdown()

	connection, err := database.Open(paths.DatabaseFile())
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	task, err := tasks.NewRepository(connection).Find(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(task.WorktreePath); task.WorktreePath == "" || err != nil {
		t.Errorf("the task has no worktree: %+v, %v", task, err)
	}
}
