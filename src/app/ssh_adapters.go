package app

import (
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/sshconnections"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// sshTasks gives the SSH connections the task of an agent.
type sshTasks struct {
	repository *tasks.Repository
}

func (adapter sshTasks) Find(taskID string) (sshconnections.Task, error) {
	task, err := adapter.repository.Find(taskID)
	if err != nil {
		return sshconnections.Task{}, err
	}
	return sshconnections.Task{ID: task.ID, Title: task.Title, ProjectID: task.ProjectID, WorktreePath: task.WorktreePath}, nil
}

// sshProjects names the projects of the grants.
type sshProjects struct {
	repository *projects.Repository
}

func (adapter sshProjects) Name(projectID string) (string, error) {
	project, err := adapter.repository.Find(projectID)
	return project.Name, err
}
