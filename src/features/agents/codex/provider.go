// Package codex adapts the OpenAI Codex command line interface.
package codex

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

const (
	identifier = "codex"
	executable = "codex"
)

// Provider launches Codex. Codex chooses its session identifier, found
// afterwards in its session files; its notify program reports finished turns.
type Provider struct {
	sessionsDirectory string
}

// New returns the Codex provider reading sessions from ~/.codex/sessions.
func New() *Provider {
	return &Provider{sessionsDirectory: defaultSessionsDirectory()}
}

// Descriptor describes Codex.
func (provider *Provider) Descriptor() agents.Descriptor {
	return agents.Descriptor{
		Identifier:     identifier,
		DisplayName:    "Codex",
		Executable:     executable,
		SupportsResume: true,
		SupportsHooks:  true,
		SupportsPrompt: true,
		Source:         agents.SourceBuiltIn,
	}
}

// Launch starts a new Codex session.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	arguments := append([]string{executable}, notifyArguments(request)...)
	arguments = append(arguments, request.ExtraArguments...)
	if prompt := agents.FirstPrompt(request); prompt != "" {
		// A prompt the user wrote may start with a dash: "--" keeps it from
		// being read as an option.
		if request.Prompt != "" {
			arguments = append(arguments, "--")
		}
		arguments = append(arguments, prompt)
	}
	return agents.Launch{Arguments: arguments}, nil
}

// Resume continues an earlier Codex session, or the most recent one when the
// identifier is unknown.
func (provider *Provider) Resume(request agents.LaunchRequest, sessionIdentifier string) (agents.Launch, error) {
	if sessionIdentifier == "" {
		arguments := append([]string{executable, "resume", "--last"}, notifyArguments(request)...)
		return agents.Launch{Arguments: append(arguments, request.ExtraArguments...)}, nil
	}
	arguments := append([]string{executable, "resume", sessionIdentifier}, notifyArguments(request)...)
	arguments = append(arguments, request.ExtraArguments...)
	return agents.Launch{Arguments: arguments, SessionIdentifier: sessionIdentifier}, nil
}

// DiscoverSession reads the Codex session files started after the launch in
// the working directory.
func (provider *Provider) DiscoverSession(ctx context.Context, workingDirectory string, startedAfter time.Time) (string, error) {
	return findSession(provider.sessionsDirectory, workingDirectory, startedAfter)
}

// notifyArguments sets the Codex notify program, which Codex runs with a JSON
// description of the event appended once an agent turn completes.
func notifyArguments(request agents.LaunchRequest) []string {
	if request.HookExecutable == "" {
		return nil
	}
	return []string{"-c", `notify=["` + escapeTomlString(request.HookExecutable) + `","hook","` + agents.HookEventTurnCompleted + `"]`}
}

func escapeTomlString(value string) string {
	escaped := make([]rune, 0, len(value))
	for _, character := range value {
		if character == '"' || character == '\\' {
			escaped = append(escaped, '\\')
		}
		escaped = append(escaped, character)
	}
	return string(escaped)
}
