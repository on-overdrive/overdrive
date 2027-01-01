// Package sandboxexits lets the agents that work in a sandbox run a command
// outside it, once the user allows that command. The application runs it, not
// the agent: nothing runs without an answer, whatever the permission mode.
package sandboxexits

import "time"

// Exit is a command an agent asks to run outside its sandbox.
type Exit struct {
	ID         string `json:"id"`
	TaskID     string `json:"taskId"`
	TaskTitle  string `json:"taskTitle"`
	ProjectID  string `json:"projectId"`
	TerminalID string `json:"terminalId"`
	Command    string `json:"command"`
	// Directory is where the command runs: relative to the worktree of the
	// task, "." for the worktree itself, or absolute outside it.
	Directory   string    `json:"directory"`
	Reason      string    `json:"reason"`
	RequestedAt time.Time `json:"requestedAt"`
}

// Decision is the answer of the user to a request.
type Decision string

// Decisions the user can make. Each allows this exact command in this
// directory, and no other.
const (
	DecisionDeny Decision = "deny"
	// DecisionOnce runs the command this time only.
	DecisionOnce Decision = "once"
	// DecisionSession also allows it until the agent stops.
	DecisionSession Decision = "session"
	// DecisionProject also allows it for every agent of the project, until the
	// user revokes it.
	DecisionProject Decision = "project"
)

// Grant allows a command for every agent of a project.
type Grant struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	ProjectName string `json:"projectName"`
	Command     string `json:"command"`
	// Directory is relative to the worktree, or absolute outside it.
	Directory string    `json:"directory"`
	CreatedAt time.Time `json:"createdAt"`
}

// Request is what an agent asks for.
type Request struct {
	TaskID     string
	TerminalID string
	Command    string
	// Directory is the absolute folder the command runs in.
	Directory string
	Reason    string
	// Timeout is zero for the default one.
	Timeout time.Duration
}

// Result is the outcome of a command that ran.
type Result struct {
	// Output and Errors are the end of what the command printed.
	Output   string
	Errors   string
	ExitCode int
	// Truncated tells that the start of the output or of the errors was cut.
	Truncated bool
	TimedOut  bool
}

// Task is what the feature needs to know of the task of an agent.
type Task struct {
	ID           string
	Title        string
	ProjectID    string
	WorktreePath string
}
