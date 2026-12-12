// Package projectruns keeps, for each project, the command that runs it,
// such as a Spring Boot, Node or Go development server, and starts it in a
// terminal of the workspace on screen.
package projectruns

// Configuration is how a project runs.
type Configuration struct {
	ProjectID string `json:"projectId"`
	// Command is the script that runs the project; empty when the user has
	// not set it yet.
	Command string `json:"command"`
	// Interpreter names the interpreter of the scripts that runs the
	// command; empty runs it in the default shell.
	Interpreter string `json:"interpreter"`
	// Suggestion is a command guessed from the files of the project.
	Suggestion Suggestion `json:"suggestion"`
}

// Suggestion is a command guessed from the files of a project; empty when
// nothing was recognised.
type Suggestion struct {
	Command string `json:"command"`
	// Framework names what was recognised, such as "Spring Boot (Maven)".
	Framework string `json:"framework"`
}

// RunRequest runs the command of a project in a new terminal of a workspace.
type RunRequest struct {
	ProjectID  string `json:"projectId"`
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	// WorkspaceDirectory is the worktree the command runs in.
	WorkspaceDirectory string `json:"workspaceDirectory"`
}

// Terminal is the terminal the command of a project runs in.
type Terminal struct {
	TerminalID       string
	TaskID           string
	Title            string
	Command          []string
	WorkingDirectory string
	Environment      map[string]string
}

// Output is what a terminal printed, as plain text, and whether it still
// runs.
type Output struct {
	Text     string
	Running  bool
	ExitCode int
}
