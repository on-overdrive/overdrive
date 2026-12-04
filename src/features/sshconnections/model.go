// Package sshconnections keeps the SSH connections the user saves and lets
// the agents of tasks use them once the user allows it: run a command, copy
// files or forward a port. Overdrive runs the system ssh and scp, so the
// user's ssh configuration, keys and agent apply, and the agent never handles
// them.
package sshconnections

import "time"

// Connection is a host the user saved. Empty fields leave the choice to the
// ssh configuration of the user, so Host may be a Host alias of it.
type Connection struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
	User string `json:"user"`
	// Port is 0 for the port of the ssh configuration.
	Port         int       `json:"port"`
	IdentityFile string    `json:"identityFile"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"createdAt"`
}

// ConnectionSummary is what agents learn about a connection: nothing that
// would let them connect without asking.
type ConnectionSummary struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Action is what an agent asks to do with a connection.
type Action string

// Actions an agent can ask for.
const (
	ActionRun      Action = "run"
	ActionUpload   Action = "upload"
	ActionDownload Action = "download"
	ActionForward  Action = "forward"
)

// AccessRequest is an agent waiting for the user to allow an action.
type AccessRequest struct {
	ID             string    `json:"id"`
	ConnectionID   string    `json:"connectionId"`
	ConnectionName string    `json:"connectionName"`
	TaskID         string    `json:"taskId"`
	TaskTitle      string    `json:"taskTitle"`
	ProjectID      string    `json:"projectId"`
	Action         Action    `json:"action"`
	Detail         string    `json:"detail"`
	Reason         string    `json:"reason"`
	RequestedAt    time.Time `json:"requestedAt"`
}

// Decision is the answer of the user to a request.
type Decision string

// Decisions the user can make.
const (
	DecisionDeny Decision = "deny"
	// DecisionOnce allows only the action asked for.
	DecisionOnce Decision = "once"
	// DecisionTask allows every action on the connection for the task.
	DecisionTask Decision = "task"
	// DecisionProject allows every action on the connection for every task of
	// the project, from now on.
	DecisionProject Decision = "project"
)

// Grant lets the agents of a task, or of a project, use a connection without
// asking. Exactly one of TaskID and ProjectID is set.
type Grant struct {
	ID           string `json:"id"`
	ConnectionID string `json:"connectionId"`
	TaskID       string `json:"taskId"`
	ProjectID    string `json:"projectId"`
	// Subject is the title of the task or the name of the project.
	Subject   string    `json:"subject"`
	CreatedAt time.Time `json:"createdAt"`
}

// CommandResult is the outcome of a command run on a host.
type CommandResult struct {
	Output   string `json:"output"`
	Errors   string `json:"errors"`
	ExitCode int    `json:"exitCode"`
	// Truncated tells that the output or the errors were cut to their limit.
	Truncated bool `json:"truncated"`
	TimedOut  bool `json:"timedOut"`
}

// Tunnel is a port of a host, or of a machine the host reaches, forwarded to
// a port of the loopback interface.
type Tunnel struct {
	ID             string    `json:"id"`
	ConnectionID   string    `json:"connectionId"`
	ConnectionName string    `json:"connectionName"`
	TaskID         string    `json:"taskId"`
	LocalPort      int       `json:"localPort"`
	RemoteHost     string    `json:"remoteHost"`
	RemotePort     int       `json:"remotePort"`
	StartedAt      time.Time `json:"startedAt"`
}

// Task is what the feature needs to know of the task of an agent.
type Task struct {
	ID           string
	Title        string
	ProjectID    string
	WorktreePath string
}
