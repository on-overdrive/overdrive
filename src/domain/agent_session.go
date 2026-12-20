package domain

import "time"

// AgentSession is one run of an agent inside a task. The provider session
// identifier lets the agent resume the same conversation later.
type AgentSession struct {
	ID                        string     `json:"id"`
	TaskID                    string     `json:"taskId"`
	TerminalID                string     `json:"terminalId"`
	ProviderIdentifier        string     `json:"providerIdentifier"`
	ProviderSessionIdentifier string     `json:"providerSessionIdentifier"`
	StartedAt                 time.Time  `json:"startedAt"`
	EndedAt                   *time.Time `json:"endedAt"`
	ExitCode                  *int       `json:"exitCode"`
	// Work is what started the session; it resumes with the same model.
	Work AgentWork `json:"work,omitempty"`
	// Choice is the model chosen for this session, kept when it resumes.
	Choice ModelChoice `json:"-"`
	// Account is the Claude account the session ran with, kept when it
	// resumes; empty for the default one.
	Account string `json:"account,omitempty"`
	// Sandbox tells whether the agent ran in a sandbox, kept when it resumes.
	Sandbox SandboxChoice `json:"sandbox"`
	// Mode is the permission mode the agent runs in, such as plan; empty for
	// an agent without modes.
	Mode string `json:"mode"`
	// ModeChosen tells that the user chose a mode for this conversation, which
	// then keeps its own when it resumes.
	ModeChosen bool `json:"-"`
}

// Resumable reports whether the agent can resume this session.
func (session AgentSession) Resumable() bool {
	return session.ProviderSessionIdentifier != ""
}
