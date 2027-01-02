// Package sandboxexits lets the agents that work in a sandbox run a command
// outside it, once the user allows that command. The application runs it, not
// the agent: nothing runs without an answer, whatever the permission mode. It
// also asks the user before Overdrive does, for an agent or for a command that
// names none, what only they decide.
package sandboxexits

import "time"

// Action is what Overdrive does once the user agrees.
type Action string

// What the user is asked. The command line names them too.
const (
	// ActionRun runs a command outside the sandbox.
	ActionRun Action = ""
	// ActionSetup runs the setup script of a new worktree of the project.
	ActionSetup Action = "setup"
	// ActionHook keeps a script to run after each new worktree of a project.
	ActionHook Action = "hook"
	// ActionGlobalHook keeps one for every project.
	ActionGlobalHook Action = "globalHook"
	// ActionSchedule keeps a prompt that starts an agent later.
	ActionSchedule Action = "schedule"
	// ActionScheduleRun starts that agent now.
	ActionScheduleRun Action = "scheduleRun"
	// ActionProject adds a folder as a project.
	ActionProject Action = "project"
	// ActionAgent starts an agent without a sandbox.
	ActionAgent Action = "agent"
	// ActionBotReaction keeps a prompt that wakes a bot.
	ActionBotReaction Action = "botReaction"
	// ActionStageMove puts a task in another stage of its workflow.
	ActionStageMove Action = "stageMove"
)

// Exit is a command an agent asks to run outside its sandbox, or another action
// the user decides.
type Exit struct {
	ID     string `json:"id"`
	Action Action `json:"action"`
	// Subject names what the action is about, such as a project.
	Subject string `json:"subject"`
	// Grantable tells that the user may also allow it from now on.
	Grantable  bool   `json:"grantable"`
	TaskID     string `json:"taskId"`
	TaskTitle  string `json:"taskTitle"`
	ProjectID  string `json:"projectId"`
	TerminalID string `json:"terminalId"`
	// Command is exactly what would run or be kept: a command, a script, a
	// prompt or a folder.
	Command string `json:"command"`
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
