package domain

import (
	"strings"
	"time"
)

// Task is a unit of work: an agent working in its own worktree and branch,
// with its own context.
type Task struct {
	ID                       string     `json:"id"`
	ProjectID                string     `json:"projectId"`
	Title                    string     `json:"title"`
	Branch                   string     `json:"branch"`
	WorktreePath             string     `json:"worktreePath"`
	StartPoint               string     `json:"startPoint"`
	ProviderIdentifier       string     `json:"providerIdentifier"`
	ContextProfileIdentifier string     `json:"contextProfileIdentifier"`
	Status                   TaskStatus `json:"status"`
	CreatedAt                time.Time  `json:"createdAt"`
	UpdatedAt                time.Time  `json:"updatedAt"`
}

// Validate reports whether the task has the fields every feature relies on.
func (task Task) Validate() error {
	if strings.TrimSpace(task.Title) == "" {
		return errEmptyField("task title")
	}
	if strings.TrimSpace(task.ProviderIdentifier) == "" {
		return errEmptyField("task agent provider")
	}
	return nil
}
