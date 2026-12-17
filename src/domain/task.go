package domain

import (
	"strings"
	"time"
)

// TaskKind tells where a task works.
type TaskKind string

// Task kinds.
const (
	// TaskKindMain works in the project folder itself, on its current
	// branch. Every project has exactly one.
	TaskKindMain TaskKind = "main"
	// TaskKindWorktree works in its own worktree and branch.
	TaskKindWorktree TaskKind = "worktree"
)

// Task is a workspace: a folder with its terminals and at most one agent.
// The main workspace of a project is its folder; the others each have their
// own worktree and branch.
type Task struct {
	ID                       string     `json:"id"`
	ProjectID                string     `json:"projectId"`
	Kind                     TaskKind   `json:"kind"`
	Title                    string     `json:"title"`
	Branch                   string     `json:"branch"`
	WorktreePath             string     `json:"worktreePath"`
	StartPoint               string     `json:"startPoint"`
	ProviderIdentifier       string     `json:"providerIdentifier"`
	ContextProfileIdentifier string     `json:"contextProfileIdentifier"`
	Status                   TaskStatus `json:"status"`
	// LeadTaskID is the task whose agent started this one and leads it; empty
	// for a task that answers to the user alone.
	LeadTaskID string `json:"leadTaskId"`
	// LeadTerminalID is the terminal of that agent, since a workspace can hold
	// several; empty for the first one.
	LeadTerminalID string    `json:"leadTerminalId"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// Validate reports whether the task has the fields every feature relies on.
func (task Task) Validate() error {
	if strings.TrimSpace(task.Title) == "" {
		return errEmptyField("task title")
	}
	if task.Kind != TaskKindMain && strings.TrimSpace(task.ProviderIdentifier) == "" {
		return errEmptyField("task agent provider")
	}
	return nil
}

// TeamID identifies the team of the task by its lead: the task that leads
// this one, or the task itself.
func (task Task) TeamID() string {
	if task.LeadTaskID != "" {
		return task.LeadTaskID
	}
	return task.ID
}

// IsMain reports whether the task is the main workspace of its project.
func (task Task) IsMain() bool {
	return task.Kind == TaskKindMain
}
