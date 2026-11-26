package domain

// TaskStatus is the state of the agent working on a task.
type TaskStatus string

// Task statuses, from creation to completion.
const (
	TaskStatusCreating        TaskStatus = "creating"
	TaskStatusIdle            TaskStatus = "idle"
	TaskStatusRunning         TaskStatus = "running"
	TaskStatusWaitingForInput TaskStatus = "waitingForInput"
	TaskStatusCompleted       TaskStatus = "completed"
	TaskStatusFailed          TaskStatus = "failed"
)

// NeedsAttention reports whether the user should look at the task: the agent
// asks a question, finished its turn or failed.
func (status TaskStatus) NeedsAttention() bool {
	switch status {
	case TaskStatusWaitingForInput, TaskStatusCompleted, TaskStatusFailed:
		return true
	default:
		return false
	}
}

// Valid reports whether the status is one of the known statuses.
func (status TaskStatus) Valid() bool {
	switch status {
	case TaskStatusCreating, TaskStatusIdle, TaskStatusRunning,
		TaskStatusWaitingForInput, TaskStatusCompleted, TaskStatusFailed:
		return true
	default:
		return false
	}
}
