// Package projectchoice asks a coding agent which project a new task is for,
// from what the user wrote or the issue it starts from.
package projectchoice

import "github.com/overdrive-app/overdrive/src/shared/oneshot"

// Project is what tells a project from the others.
type Project struct {
	ID   string
	Name string
	Path string
	// RecentTasks are the titles of its last tasks, the newest first.
	RecentTasks []string
}

// Projects describes the projects a task can go to.
type Projects interface {
	Describe(projectIDs []string) ([]Project, error)
}

// Agents gives the command of an agent; it fails for an agent that cannot
// answer a single question.
type Agents interface {
	Command(providerIdentifier string) (oneshot.Command, error)
}
