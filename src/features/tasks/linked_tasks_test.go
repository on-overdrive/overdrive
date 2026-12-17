package tasks

import (
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

type severalProjects []domain.Project

func (projects severalProjects) List() ([]domain.Project, error) { return projects, nil }
func (projects severalProjects) Find(string) (domain.Project, error) {
	return projects[0], nil
}
func (severalProjects) LoadConfiguration(string) (domain.ProjectConfiguration, error) {
	return domain.ProjectConfiguration{}, nil
}

func TestLinkableProjectsAreTheOthersOfAWorktreeTask(t *testing.T) {
	settings := &memorySettings{values: map[string]string{}}
	orchestrator := &Orchestrator{dependencies: Dependencies{
		Projects: severalProjects{{ID: "api", Name: "api"}, {ID: "library", Name: "library"}, {ID: "web", Name: "web"}},
		Settings: settings,
	}}
	worktreeTask := domain.Task{ProjectID: "api", Kind: domain.TaskKindWorktree, Branch: "feature/rate-limit"}

	if got := orchestrator.linkableProjects(worktreeTask); !slices.Equal(got, []string{"library", "web"}) {
		t.Fatalf("linkableProjects() = %v, want the two other projects", got)
	}
	if got := orchestrator.linkableProjects(domain.Task{ProjectID: "api", Kind: domain.TaskKindMain, Branch: "main"}); !slices.Equal(got, []string{"library", "web"}) {
		t.Fatalf("a main workspace links %v, want the two other projects", got)
	}
	if got := orchestrator.linkableProjects(domain.Task{ProjectID: "bot", Kind: domain.TaskKindMain}); got != nil {
		t.Fatalf("a folder outside git links %v, want nothing", got)
	}
	if err := orchestrator.SetLinkedTasks(false); err != nil {
		t.Fatal(err)
	}
	if orchestrator.LinkedTasks() || orchestrator.linkableProjects(worktreeTask) != nil {
		t.Fatal("linked tasks still offered once turned off")
	}
}
