// Package agents knows how to launch, resume and observe each coding agent
// command line interface: Claude Code, Codex, OpenCode and custom commands.
package agents

import (
	"context"
	"errors"
	"time"
)

// ErrSessionUnknown is returned while the session of an agent cannot be
// identified yet.
var ErrSessionUnknown = errors.New("agent session not identified yet")

// Hook environment variables given to every agent process. The `hook`
// subcommand of gouvern-ai reads them to report agent events.
const (
	HookURLVariable    = "GOUVERN_AI_HOOK_URL"
	HookTokenVariable  = "GOUVERN_AI_HOOK_TOKEN"
	HookTaskIDVariable = "GOUVERN_AI_TASK_ID"
)

// Hook event names reported by agents.
const (
	HookEventPromptSubmitted = "promptSubmitted"
	HookEventToolStarted     = "toolStarted"
	HookEventNeedsInput      = "needsInput"
	HookEventTurnCompleted   = "turnCompleted"
	HookEventSessionStarted  = "sessionStarted"
)

// Descriptor describes a provider to the frontend.
type Descriptor struct {
	Identifier     string `json:"identifier"`
	DisplayName    string `json:"displayName"`
	Executable     string `json:"executable"`
	SupportsResume bool   `json:"supportsResume"`
	SupportsHooks  bool   `json:"supportsHooks"`
	Source         string `json:"source"`
}

// LaunchRequest gives a provider what it needs to build a command.
type LaunchRequest struct {
	TaskID           string
	WorkingDirectory string
	// ContextFile is the absolute path of the rendered task context, empty
	// when the task has no context.
	ContextFile string
	// HookExecutable is the gouvern-ai binary agents call from their hooks.
	HookExecutable string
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
