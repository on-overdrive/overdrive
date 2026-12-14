package projects

import (
	"path/filepath"
	"runtime"
	"strings"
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
	return NewService(NewRepository(connection), discardingPublisher{})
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

type discardingPublisher struct{}

func (discardingPublisher) Publish(string, any) {}

func TestAddRegistersAFolderOutsideGitWithoutWorktrees(t *testing.T) {
	service := newTestService(t)
	project, err := service.Add(t.TempDir())
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if project.GitRepository || project.BaseBranch != "" {
		t.Fatalf("Add() = %+v, want a plain folder", project)
	}
	if _, err := service.Add(project.Path + "/missing"); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("Add() of a missing folder = %v, want not found", err)
	}
}

func TestCloneRegistersTheClonedRepository(t *testing.T) {
	service := newTestService(t)
	origin := gittest.NewRepository(t)
	parent := t.TempDir()

	project, err := service.Clone(origin, parent)
	if err != nil {
		t.Fatalf("Clone() error = %v", err)
	}
	if !project.GitRepository || project.Name != filepath.Base(origin) {
		t.Fatalf("Clone() = %+v", project)
	}
	if _, err := service.Clone(origin, parent); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("second Clone() = %v, want a conflict", err)
	}
}

func TestRepositoryNameOf(t *testing.T) {
	cases := map[string]string{
		"git@github.com:owner/tool.git":  "tool",
		"https://github.com/owner/tool/": "tool",
		"https://host/group/sub/tool":    "tool",
	}
	for url, expected := range cases {
		if name := RepositoryNameOf(url); name != expected {
			t.Errorf("RepositoryNameOf(%q) = %q, want %q", url, name, expected)
		}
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

func TestPinnedProjectsComeFirstThenTheChosenOrder(t *testing.T) {
	service := newTestService(t)
	first, _ := service.Add(t.TempDir())
	second, _ := service.Add(t.TempDir())
	third, _ := service.Add(t.TempDir())

	if err := service.Reorder([]string{third.ID, first.ID, second.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetPinned(second.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetHidden(first.ID, true); err != nil {
		t.Fatal(err)
	}

	projects, _ := service.List()
	order := []string{projects[0].ID, projects[1].ID, projects[2].ID}
	expected := []string{second.ID, third.ID, first.ID}
	for index := range expected {
		if order[index] != expected[index] {
			t.Fatalf("order = %v, want %v", order, expected)
		}
	}
	if !projects[2].Hidden || !projects[0].Pinned {
		t.Fatalf("projects = %+v", projects)
	}
}

func TestSetAvatarValidatesColorAndLetters(t *testing.T) {
	service := newTestService(t)
	project, _ := service.Add(t.TempDir())

	updated, err := service.SetAvatar(project.ID, "#3B82F6", " ov ")
	if err != nil || updated.AvatarColor != "#3b82f6" || updated.AvatarLetter != "ov" {
		t.Fatalf("SetAvatar() = %+v, %v", updated, err)
	}
	if _, err := service.SetAvatar(project.ID, "blue", ""); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("SetAvatar() with a color name = %v, want invalid input", err)
	}
	if _, err := service.SetAvatar(project.ID, "", "abc"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("SetAvatar() with three letters = %v, want invalid input", err)
	}
	reset, _ := service.SetAvatar(project.ID, "", "")
	if reset.AvatarColor != "" || reset.AvatarLetter != "" {
		t.Fatalf("reset avatar = %+v", reset)
	}
}

func TestFindByPathIgnoresHowThePathIsWritten(t *testing.T) {
	service := newTestService(t)
	project, err := service.Add(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	spellings := []string{project.Path, project.Path + "/."}
	if runtime.GOOS == "windows" {
		spellings = append(spellings, strings.ToLower(project.Path), strings.ToUpper(filepath.ToSlash(project.Path)))
	}
	for _, path := range spellings {
		found, exists, err := service.repository.FindByPath(path)
		if err != nil || !exists || found.ID != project.ID {
			t.Errorf("FindByPath(%q) = %+v, %t, %v, want the project", path, found, exists, err)
		}
	}
	if _, exists, err := service.repository.FindByPath(project.Path + "-other"); err != nil || exists {
		t.Errorf("FindByPath() of another folder = %t, %v", exists, err)
	}
}
