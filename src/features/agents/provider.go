// Package agents knows how to launch, resume and observe each coding agent
// command line interface: Claude Code, Codex, OpenCode, Pi, Kimi
// Code and custom commands.
package agents

import (
	"context"
	"errors"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// ErrSessionUnknown is returned while the session of an agent cannot be
// identified yet.
var ErrSessionUnknown = errors.New("agent session not identified yet")

// Hook environment variables given to every agent process. The `hook`
// subcommand of overdrive reads them to report agent events.
const (
	HookURLVariable    = "OVERDRIVE_HOOK_URL"
	HookTokenVariable  = "OVERDRIVE_HOOK_TOKEN"
	HookTaskIDVariable = "OVERDRIVE_TASK_ID"
)

// Hook event names reported by agents.
const (
	HookEventPromptSubmitted = "promptSubmitted"
	HookEventToolStarted     = "toolStarted"
	// HookEventToolFinished reports that the user answered a question.
	HookEventToolFinished  = "toolFinished"
	HookEventNeedsInput    = "needsInput"
	HookEventTurnCompleted = "turnCompleted"
	// HookEventTurnFailed reports a turn an error ended, such as a usage
	// limit reached.
	HookEventTurnFailed     = "turnFailed"
	HookEventSessionStarted = "sessionStarted"
	// HookEventSubagentStarted and HookEventSubagentFinished report a
	// subagent of the agent starting and ending.
	HookEventSubagentStarted  = "subagentStarted"
	HookEventSubagentFinished = "subagentFinished"
	// HookEventStatusLine carries the status line JSON of Claude Code: the
	// context window and the plan limits.
	HookEventStatusLine = "statusLine"
	// HookEventQuestion and HookEventPermission wait for the user to answer
	// a question or a permission request in the chat, then print the answer.
	HookEventQuestion   = "question"
	HookEventPermission = "permission"
)

// AnswerHookTimeout is how long, in seconds, the agent lets a hook wait for
// the user's answer before asking in its terminal.
const AnswerHookTimeout = 3600

// Descriptor describes a provider to the frontend.
type Descriptor struct {
	Identifier     string `json:"identifier"`
	DisplayName    string `json:"displayName"`
	Executable     string `json:"executable"`
	SupportsResume bool   `json:"supportsResume"`
	SupportsHooks  bool   `json:"supportsHooks"`
	// SupportsPrompt tells whether a first instruction can be given at launch.
	SupportsPrompt bool `json:"supportsPrompt"`
	// SupportsMCPServers tells whether the agent can be given MCP servers at
	// launch, over stdio and HTTP.
	SupportsMCPServers bool `json:"supportsMcpServers"`
	// SupportsMCPToolFilter tells whether the agent can leave out some tools
	// of an MCP server. Without it, it gets all the tools of the server or none.
	SupportsMCPToolFilter bool   `json:"supportsMcpToolFilter"`
	Source                string `json:"source"`
}

// LaunchRequest gives a provider what it needs to build a command.
type LaunchRequest struct {
	TaskID           string
	WorkingDirectory string
	// ContextFile is the absolute path of the rendered task context, empty
	// when the task has no context.
	ContextFile string
	// HookExecutable is the overdrive binary agents call from their hooks.
	HookExecutable string
	// HookEnvironment identifies the agent to the hook command; agents that
	// run their hooks outside the terminal process need it spelled out.
	HookEnvironment map[string]string
	// SecretEnvironment holds the variables only the process of the agent gets.
	// A provider may give them to the MCP servers that forward them, but never
	// through an argument or a file, which other programs can read.
	SecretEnvironment map[string]string
	// ExtraArguments come from the options the user chose for the agent.
	ExtraArguments []string
	// Prompt is the first instruction of a new session, or the next message
	// of a resumed one; empty for none.
	Prompt string
	// MCPServers are MCP servers to give the agent besides its own.
	MCPServers []MCPServer
	// AutoCompactPercentage is the share of the context at which the agent
	// compacts its conversation; zero keeps the agent's default. Agents that
	// cannot be told ignore it.
	AutoCompactPercentage int
	// AccountDirectory is the configuration folder of the Claude account
	// Claude Code runs with; empty for its default one. Other agents ignore it.
	AccountDirectory string
	// Sandbox confines the agent; nil leaves it free.
	Sandbox *Sandbox
}

// MCPServer is an MCP server the agent talks to: a command it starts and
// talks to over its standard streams, or, with a URL, a server it reaches
// over HTTP.
type MCPServer struct {
	Name        string
	Command     string
	Arguments   []string
	Environment map[string]string
	// ForwardedVariables name the variables of the agent the command needs too.
	ForwardedVariables []string
	// URL is the endpoint of an HTTP server; empty for a command.
	URL string
	// Headers are sent to an HTTP server, such as its authorization.
	Headers map[string]string
	// LeftOutTools are the tools of the server the agent does not get, by
	// name. An agent that cannot leave a tool out (see
	// Descriptor.SupportsMCPToolFilter) gets the whole server.
	LeftOutTools []string
}

// Remote reports whether the server is reached over HTTP.
func (server MCPServer) Remote() bool {
	return server.URL != ""
}

// GeneratedFile is a file a provider needs written before the agent starts,
// such as an OpenCode plugin.
type GeneratedFile struct {
	Path    string
	Content string
}

// Launch is the command that starts an agent.
type Launch struct {
	Arguments []string
	// SessionIdentifier is set when the provider chooses the session
	// identifier up front; otherwise it is discovered after the start.
	SessionIdentifier string
	Files             []GeneratedFile
	// Environment is added to the environment of the agent.
	Environment map[string]string
	// Confinement limits where the process may write; nil leaves it free.
	Confinement *confinement.Confinement
}

// TranscriptProvider is a provider keeping each conversation in a file.
type TranscriptProvider interface {
	// Transcript returns the file of a session, empty when there is none.
	Transcript(sessionIdentifier string) string
}

// ModeReportingProvider is a provider whose hooks tell the mode it runs in.
type ModeReportingProvider interface {
	// ReportedMode returns the mode of the catalog a hook tells, empty when
	// the catalog does not offer it.
	ReportedMode(reported string) string
}

// RemoteControlProvider is a provider whose sessions can be followed and
// driven from another device.
type RemoteControlProvider interface {
	// RemoteSessionURL returns the page of a running session on the web,
	// empty while its remote control is off.
	RemoteSessionURL(sessionIdentifier string) string
}

// ShellCommandProvider is a provider that tells the commands its sessions run.
type ShellCommandProvider interface {
	// RunningShellCommands returns the commands a session runs in a shell now.
	RunningShellCommands(sessionIdentifier string) []string
}

// RequestReportingProvider is a provider whose hooks tell when the agent asks
// the user for a permission or an answer, or whose agent never does.
type RequestReportingProvider interface {
	ReportsRequests() bool
}

// Provider adapts one agent command line interface.
type Provider interface {
	Descriptor() Descriptor
	// Launch builds the command that starts a new session.
	Launch(request LaunchRequest) (Launch, error)
	// Resume builds the command that continues an earlier session; an empty
	// identifier continues the most recent session of the directory.
	Resume(request LaunchRequest, sessionIdentifier string) (Launch, error)
	// DiscoverSession finds the session started in the working directory
	// after the given time. It returns ErrSessionUnknown when none is found.
	DiscoverSession(ctx context.Context, workingDirectory string, startedAfter time.Time) (string, error)
}
