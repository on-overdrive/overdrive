// Package claudecode adapts the Claude Code command line interface.
package claudecode

import (
	"context"
	"encoding/json"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
)

const (
	identifier = "claude-code"
	executable = "claude"
)

// Provider launches Claude Code. The session identifier is chosen up front
// with --session-id, hooks are declared through --settings and the task
// context is appended to the system prompt.
type Provider struct{}

// New returns the Claude Code provider.
func New() *Provider {
	return &Provider{}
}

// Descriptor describes Claude Code.
func (provider *Provider) Descriptor() agents.Descriptor {
	return agents.Descriptor{
		Identifier:     identifier,
		DisplayName:    "Claude Code",
		Executable:     executable,
		SupportsResume: true,
		SupportsHooks:  true,
		Source:         agents.SourceBuiltIn,
	}
}

// Launch starts a new Claude Code session with a known identifier.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	sessionIdentifier := domain.NewIdentifier()
	arguments := append([]string{executable, "--session-id", sessionIdentifier}, commonArguments(request)...)
	return agents.Launch{Arguments: arguments, SessionIdentifier: sessionIdentifier}, nil
}

// Resume continues an earlier Claude Code session, or the most recent one of
// the directory when the identifier is unknown.
func (provider *Provider) Resume(request agents.LaunchRequest, sessionIdentifier string) (agents.Launch, error) {
	if sessionIdentifier == "" {
		return agents.Launch{Arguments: append([]string{executable, "--continue"}, commonArguments(request)...)}, nil
	}
	arguments := append([]string{executable, "--resume", sessionIdentifier}, commonArguments(request)...)
	return agents.Launch{Arguments: arguments, SessionIdentifier: sessionIdentifier}, nil
}

// DiscoverSession is never needed: the identifier is chosen at launch.
func (provider *Provider) DiscoverSession(context.Context, string, time.Time) (string, error) {
	return "", agents.ErrSessionUnknown
}

func commonArguments(request agents.LaunchRequest) []string {
	arguments := []string{}
	if request.HookExecutable != "" {
		arguments = append(arguments, "--settings", hookSettings(request.HookExecutable))
	}
	if instructions := agents.ReadContext(request.ContextFile); instructions != "" {
		arguments = append(arguments, "--append-system-prompt", instructions)
	}
	return arguments
}

type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

type hookMatcher struct {
	Hooks []hookCommand `json:"hooks"`
}

type statusLineSetting struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

type settingsDocument struct {
	Hooks      map[string][]hookMatcher `json:"hooks"`
	StatusLine statusLineSetting        `json:"statusLine"`
}

// hookSettings declares the Claude Code hooks that report the state of the
// agent (a prompt was sent, a tool runs, input is needed, the turn ended)
// and the status line command reporting context and plan usage. The status
// line command still shows the user's own status line.
func hookSettings(hookExecutable string) string {
	matcherFor := func(event string) []hookMatcher {
		return []hookMatcher{{Hooks: []hookCommand{{Type: "command", Command: agents.HookShellCommand(hookExecutable, event)}}}}
	}
	settings := settingsDocument{
		Hooks: map[string][]hookMatcher{
			"SessionStart":     matcherFor(agents.HookEventSessionStarted),
			"UserPromptSubmit": matcherFor(agents.HookEventPromptSubmitted),
			"PreToolUse":       matcherFor(agents.HookEventToolStarted),
			"Notification":     matcherFor(agents.HookEventNeedsInput),
			"Stop":             matcherFor(agents.HookEventTurnCompleted),
		},
		StatusLine: statusLineSetting{Type: "command", Command: agents.HookShellCommand(hookExecutable, agents.HookEventStatusLine)},
	}
	encoded, _ := json.Marshal(settings)
	return string(encoded)
}
