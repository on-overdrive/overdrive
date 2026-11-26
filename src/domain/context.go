package domain

// ContextProfileSource tells where a context profile comes from.
type ContextProfileSource string

// Context profile sources.
const (
	ContextProfileSourceBuiltIn ContextProfileSource = "builtIn"
	ContextProfileSourceUser    ContextProfileSource = "user"
	ContextProfileSourcePlugin  ContextProfileSource = "plugin"
)

// ContextProfile is a reusable set of instructions and files given to an
// agent when a task starts, such as "Code review" or "Frontend".
type ContextProfile struct {
	Identifier   string               `json:"identifier"`
	Name         string               `json:"name"`
	Description  string               `json:"description"`
	Instructions string               `json:"instructions"`
	Files        []string             `json:"files"`
	Source       ContextProfileSource `json:"source"`
}

// TaskContext is the context specific to one task.
type TaskContext struct {
	TaskID           string   `json:"taskId"`
	Notes            string   `json:"notes"`
	IssueDescription string   `json:"issueDescription"`
	PinnedFiles      []string `json:"pinnedFiles"`
}

// IsEmpty reports whether the task context carries nothing for the agent.
func (taskContext TaskContext) IsEmpty() bool {
	return taskContext.Notes == "" && taskContext.IssueDescription == "" && len(taskContext.PinnedFiles) == 0
}
