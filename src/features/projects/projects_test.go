package projects

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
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

func TestListRecordsAFolderThatBecameARepository(t *testing.T) {
	service := newTestService(t)
	folder := t.TempDir()
	project, err := service.Add(folder)
	if err != nil || project.GitRepository {
		t.Fatalf("Add() = %+v, %v, want a plain folder", project, err)
	}

	gittest.Run(t, project.Path, "init", "--initial-branch=main")
	gittest.WriteFile(t, project.Path, "README.md", "# test\n")
	gittest.Run(t, project.Path, "add", "README.md")
	gittest.Run(t, project.Path, "commit", "--message", "initial commit")

	projects, err := service.List()
	if err != nil || len(projects) != 1 {
		t.Fatalf("List() = %+v, %v", projects, err)
	}
	if !projects[0].GitRepository || projects[0].BaseBranch != "main" {
		t.Fatalf("List() = %+v, want a repository on main", projects[0])
	}
	stored, err := service.repository.Find(project.ID)
	if err != nil || !stored.GitRepository {
		t.Fatalf("stored project = %+v, %v, want it recorded as a repository", stored, err)
	}
}

func TestListKeepsAFolderInsideAnotherRepositoryPlain(t *testing.T) {
	service := newTestService(t)
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "nested/.git/HEAD", "not a repository")
	project := domain.Project{ID: domain.NewIdentifier(), Name: "nested", Path: repository + "/nested", CreatedAt: time.Now()}
	if err := service.repository.Save(project); err != nil {
		t.Fatal(err)
	}

	projects, err := service.List()
	if err != nil || len(projects) != 1 || projects[0].GitRepository {
		t.Fatalf("List() = %+v, %v, want %s to stay plain", projects, err, project.Path)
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

func TestCreateGroupValidatesNameAndColor(t *testing.T) {
	service := newTestService(t)

	if _, err := service.CreateGroup("  ", ""); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("CreateGroup() with a blank name = %v, want invalid input", err)
	}
	if _, err := service.CreateGroup("Billing", "blue"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("CreateGroup() with a color name = %v, want invalid input", err)
	}
	group, err := service.CreateGroup(" Billing ", "#3B82F6")
	if err != nil || group.Name != "Billing" || group.Color != "#3b82f6" {
		t.Fatalf("CreateGroup() = %+v, %v", group, err)
	}
	if _, err := service.CreateGroup("billing", ""); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("second CreateGroup() = %v, want a conflict", err)
	}

	other, _ := service.CreateGroup("Search", "")
	if _, err := service.UpdateGroup(other.ID, "BILLING", ""); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("UpdateGroup() to a taken name = %v, want a conflict", err)
	}
	renamed, err := service.UpdateGroup(group.ID, "BILLING", "")
	if err != nil || renamed.Name != "BILLING" {
		t.Fatalf("UpdateGroup() to its own name = %+v, %v", renamed, err)
	}
}

func TestSetGroupMovesAProjectInAndOut(t *testing.T) {
	service := newTestService(t)
	project, _ := service.Add(t.TempDir())
	group, _ := service.CreateGroup("Billing", "")

	if _, err := service.SetGroup(project.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	listed, _ := service.List()
	if listed[0].GroupID != group.ID {
		t.Fatalf("List() = %+v, want the project in the group", listed)
	}
	if _, err := service.SetGroup(project.ID, ""); err != nil {
		t.Fatal(err)
	}
	listed, _ = service.List()
	if listed[0].GroupID != "" {
		t.Fatalf("List() = %+v, want the project ungrouped", listed)
	}
	if _, err := service.SetGroup(project.ID, "unknown"); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("SetGroup() with an unknown group = %v, want not found", err)
	}
}

func TestDeletingAGroupUngroupsItsProjectsInPlace(t *testing.T) {
	service := newTestService(t)
	first, _ := service.Add(t.TempDir())
	second, _ := service.Add(t.TempDir())
	third, _ := service.Add(t.TempDir())
	group, _ := service.CreateGroup("Billing", "")
	if err := service.Reorder([]string{group.ID, first.ID, second.ID, third.ID}); err != nil {
		t.Fatal(err)
	}
	for _, member := range []string{first.ID, second.ID} {
		grouped, err := service.SetGroup(member, group.ID)
		if err != nil || grouped.GroupID != group.ID {
			t.Fatalf("SetGroup() = %+v, %v, want the project in the group", grouped, err)
		}
	}

	if err := service.DeleteGroup(group.ID); err != nil {
		t.Fatal(err)
	}
	listed, _ := service.List()
	expected := []string{first.ID, second.ID, third.ID}
	if len(listed) != len(expected) {
		t.Fatalf("List() returned %d projects, want %d", len(listed), len(expected))
	}
	for index, project := range listed {
		if project.ID != expected[index] || project.GroupID != "" {
			t.Fatalf("List() = %+v, want %v ungrouped", listed, expected)
		}
	}
	groups, _ := service.Groups()
	if len(groups) != 0 {
		t.Fatalf("Groups() = %+v, want none", groups)
	}
}

func TestReorderPlacesGroupsAndProjectsInOneOrder(t *testing.T) {
	service := newTestService(t)
	first, _ := service.Add(t.TempDir())
	second, _ := service.Add(t.TempDir())
	group, _ := service.CreateGroup("Billing", "")

	if err := service.Reorder([]string{second.ID, group.ID, first.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetGroupPinned(group.ID, true); err != nil {
		t.Fatal(err)
	}
	projects, _ := service.List()
	groups, _ := service.Groups()
	positions := map[string]int{projects[0].ID: projects[0].Position, projects[1].ID: projects[1].Position}
	if positions[second.ID] >= groups[0].Position || groups[0].Position >= positions[first.ID] {
		t.Fatalf("positions = %v, group at %d", positions, groups[0].Position)
	}
	if len(groups) != 1 || !groups[0].Pinned {
		t.Fatalf("Groups() = %+v, want the pinned group", groups)
	}
}
