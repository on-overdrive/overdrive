package app

import (
	"slices"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/projectchoice"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// choosableProjects describes the projects a new task can go to.
type choosableProjects struct {
	projects *projects.Repository
	tasks    *tasks.Repository
}

// Describe leaves out the folders without a git repository, where no task
// can have its worktree.
func (adapter choosableProjects) Describe(projectIDs []string) ([]projectchoice.Project, error) {
	every, err := adapter.projects.List()
	if err != nil {
		return nil, err
	}
	created, err := adapter.tasks.List()
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(created, func(first, second domain.Task) int {
		return time.Time.Compare(second.CreatedAt, first.CreatedAt)
	})
	described := []projectchoice.Project{}
	for _, project := range every {
		if !project.GitRepository || !slices.Contains(projectIDs, project.ID) {
			continue
		}
		titles := []string{}
		for _, task := range created {
			if task.ProjectID == project.ID && task.Kind == domain.TaskKindWorktree {
				titles = append(titles, task.Title)
			}
		}
		described = append(described, projectchoice.Project{ID: project.ID, Name: project.Name, Path: project.Path, RecentTasks: titles})
	}
	return described, nil
}
