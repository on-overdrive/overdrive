// Package scripts keeps the user's global scripts, pieces of code run by an
// interpreter of their choice (bash, PowerShell, Git Bash, Python…), and
// runs them in a terminal, as shortcuts such as starting a project.
package scripts

import "time"

// Scope tells where a script runs.
type Scope string

// Scopes of a script.
const (
	// ScopeWorkspace runs it in a tab of the workspace on screen.
	ScopeWorkspace Scope = "workspace"
	// ScopeGlobal runs it on its own, whatever the workspace, in the
	// scripts panel shared by every workspace.
	ScopeGlobal Scope = "global"
)

// Script is a saved piece of code and the interpreter that runs it.
type Script struct {
	ID string `json:"id"`
	// Name is what the scripts menu and the command palette show.
	Name        string `json:"name"`
	Interpreter string `json:"interpreter"`
	Scope       Scope  `json:"scope"`
	// HideTerminal runs the script out of sight: no tab, no panel, a notice
	// when it ends.
	HideTerminal bool `json:"hideTerminal"`
	// WorkingDirectory is where the script runs; empty runs it in the
	// workspace on screen, or the home directory for a global script. A
	// leading ~ is the home directory.
	WorkingDirectory string    `json:"workingDirectory"`
	Content          string    `json:"content"`
	UpdatedAt        time.Time `json:"updatedAt"`
	// LastRunAt is when the script last started, nil when it never ran. The
	// menus list the scripts run most recently first.
	LastRunAt *time.Time `json:"lastRunAt"`
}

// Interpreter is an environment scripts can run in.
type Interpreter struct {
	Identifier  string `json:"identifier"`
	DisplayName string `json:"displayName"`
	// Language names the syntax of its scripts, for the editor.
	Language string `json:"language"`
	// Available tells whether it is installed on this computer.
	Available bool `json:"available"`
}

// RunRequest runs a script in a new terminal, in a workspace or, without a
// task, on its own.
type RunRequest struct {
	ScriptID   string `json:"scriptId"`
	TerminalID string `json:"terminalId"`
	TaskID     string `json:"taskId"`
	// WorkspaceDirectory is where a script without a directory of its own runs.
	WorkspaceDirectory string `json:"workspaceDirectory"`
}

// ScriptTerminal is the terminal a script runs in.
type ScriptTerminal struct {
	TerminalID       string
	TaskID           string
	Title            string
	Command          []string
	WorkingDirectory string
}
