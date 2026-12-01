package tasks

import (
	"github.com/overdrive-app/overdrive/src/domain"
)

// linkedTasksSettingKey turns off telling agents about the other projects.
const linkedTasksSettingKey = "agents.linkedTasks"

// LinkedTasks reports whether agents are told they can start linked tasks in
// the other projects, on the branch of their own task. It is on by default.
func (orchestrator *Orchestrator) LinkedTasks() bool {
	value, found, err := orchestrator.dependencies.Settings.Get(linkedTasksSettingKey)
	return err != nil || !found || value != "false"
}

// SetLinkedTasks turns the linked tasks on or off.
func (orchestrator *Orchestrator) SetLinkedTasks(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return orchestrator.dependencies.Settings.Set(linkedTasksSettingKey, value)
}

// linkableProjects are the names of the projects other than the task's,
// where its agent can start a linked task. A main workspace works on the
// base branch, which links nothing, so it gets none.
func (orchestrator *Orchestrator) linkableProjects(task domain.Task) []string {
	if task.IsMain() || task.Branch == "" || !orchestrator.LinkedTasks() {
		return nil
	}
	projects, err := orchestrator.dependencies.Projects.List()
	if err != nil {
		return nil
	}
	names := []string{}
	for _, project := range projects {
		if project.ID != task.ProjectID {
			names = append(names, project.Name)
		}
	}
	return names
}
