// Package sshconnections keeps the SSH connections the user saves and lets
// the agents of tasks use them once the user allows it: run a command, copy
// files or forward a port. Overdrive runs the system ssh and scp, so the
// user's ssh configuration, keys and agent apply, and the agent never handles
// them.
package sshconnections

import "time"

// Authentication is how a connection signs in.
type Authentication string

// Ways to sign in.
const (
	// AuthenticationKey uses the keys and the ssh agent of the user. The key has
	// no passphrase, or the agent holds it.
	AuthenticationKey Authentication = "key"
	// AuthenticationKeyAsk asks the user for the passphrase of the key at each
	// use.
	AuthenticationKeyAsk Authentication = "key-ask"
	// AuthenticationKeySaved uses a passphrase kept in the secret store.
	AuthenticationKeySaved Authentication = "key-saved"
	// AuthenticationAsk asks the user for the password at each use.
	AuthenticationAsk Authentication = "ask"
	// AuthenticationSaved uses a password kept in the secret store.
	AuthenticationSaved Authentication = "saved"
)

// Connection is a host the user saved. Empty fields leave the choice to the
// ssh configuration of the user, so Host may be a Host alias of it.
type Connection struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
	User string `json:"user"`
	// Port is 0 for the port of the ssh configuration.
	Port           int            `json:"port"`
	IdentityFile   string         `json:"identityFile"`
	Authentication Authentication `json:"authentication"`
	Description    string         `json:"description"`
	CreatedAt      time.Time      `json:"createdAt"`
}

// usesPassword reports whether the connection signs in with a password.
func (connection Connection) usesPassword() bool {
	return connection.Authentication == AuthenticationAsk || connection.Authentication == AuthenticationSaved
}

// savesSecret reports whether the password or the passphrase is kept.
func (connection Connection) savesSecret() bool {
	return connection.Authentication == AuthenticationSaved || connection.Authentication == AuthenticationKeySaved
}

// sharesSecretWith reports whether the secret saved for a connection still
// serves its changed settings: a password goes to one host only, a passphrase
// opens one key.
func (connection Connection) sharesSecretWith(changed Connection) bool {
	if !connection.savesSecret() || connection.Authentication != changed.Authentication {
		return false
	}
	if connection.usesPassword() {
		return connection.Host == changed.Host
	}
	return connection.IdentityFile == changed.IdentityFile
}

// secretName is what the user is asked to type.
func (connection Connection) secretName() string {
	if connection.usesPassword() {
		return "password"
	}
	return "passphrase"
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
	ID             string `json:"id"`
	ConnectionID   string `json:"connectionId"`
	ConnectionName string `json:"connectionName"`
	TaskID         string `json:"taskId"`
	TaskTitle      string `json:"taskTitle"`
	ProjectID      string `json:"projectId"`
	Action         Action `json:"action"`
	Detail         string `json:"detail"`
	Reason         string `json:"reason"`
	// NeedsPassword asks the user for the password too, for this use alone.
	NeedsPassword bool `json:"needsPassword"`
	// NeedsPassphrase asks for the passphrase of the key, for this use alone.
	NeedsPassphrase bool `json:"needsPassphrase"`
	// LockedKey is the file of that key; empty when only the ssh configuration
	// of the user tells it.
	LockedKey string `json:"lockedKey"`
	// PassphraseRefused tells that the passphrase typed before does not open
	// the key.
	PassphraseRefused bool `json:"passphraseRefused"`
	// Granted tells that the action is allowed already: only the password or
	// the passphrase is missing.
	Granted     bool      `json:"granted"`
	RequestedAt time.Time `json:"requestedAt"`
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
