package projects

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	connection, err := database.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	return NewService(NewRepository(connection))
}

func TestAddRegistersTheRepositoryRootOnce(t *testing.T) {
	service := newTestService(t)
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "nested/file.txt", "content")

	project, err := service.Add(repository + "/nested")
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if project.Path != repository || project.BaseBranch != "main" {
		t.Fatalf("Add() = %+v, want path %s on main", project, repository)
	}

	again, err := service.Add(repository)
	if err != nil || again.ID != project.ID {
		t.Fatalf("second Add() = %+v, %v, want the same project", again, err)
	}

	projects, _ := service.List()
	if len(projects) != 1 {
		t.Fatalf("List() returned %d projects, want 1", len(projects))
	}
}

func TestAddRefusesAFolderOutsideGit(t *testing.T) {
	service := newTestService(t)
	if _, err := service.Add(t.TempDir()); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("Add() error = %v, want invalid input", err)
	}
}

func TestLoadConfiguration(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "overdrive.yaml", "worktree:\n  sharedFiles: [.env, config/local.json]\n  setupScript: npm install\n")

	configuration, err := LoadConfiguration(repository)
	if err != nil {
		t.Fatal(err)
	}
	if len(configuration.Worktree.SharedFiles) != 2 || configuration.Worktree.SetupScript != "npm install" {
		t.Fatalf("LoadConfiguration() = %+v", configuration)
	}
}
