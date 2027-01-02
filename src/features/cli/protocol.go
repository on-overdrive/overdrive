package cli

const (
	commandPath = "/cli"
	tokenHeader = "X-Overdrive-Token"
	// proofHeader carries the token of the agent that runs the command.
	proofHeader        = "X-Overdrive-Agent-Proof"
	maximumRequestSize = 1024 * 1024
	connectionFileMode = 0o600
	// standardInputMarker is the argument value read from the standard input.
	standardInputMarker = "-"
)

// Exit codes of the command line.
const (
	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2
)

// connection tells the command line how to reach the running application. It
// is written to a file only the user can read.
type connection struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// Invocation is a command as typed, with where it was typed.
type Invocation struct {
	Arguments        []string `json:"arguments"`
	WorkingDirectory string   `json:"workingDirectory"`
	// TaskID is the task of the agent running the command, empty outside one.
	TaskID string `json:"taskId"`
	// AgentID is the terminal of that agent, empty outside one.
	AgentID       string `json:"agentId"`
	StandardInput string `json:"standardInput"`
	// Proof is the token of that agent; it travels apart from the rest.
	Proof string `json:"-"`
}

// reply is the outcome of an invocation.
type reply struct {
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
	Usage  bool   `json:"usage,omitempty"`
}
