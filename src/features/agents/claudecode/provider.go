// Package claudecode adapts the Claude Code command line interface.
package claudecode

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
)

// Identifier names Claude Code among the agents.
const Identifier = identifier

const (
	identifier = "claude-code"
	executable = "claude"
)

// Provider launches Claude Code. The session identifier is chosen up front
// with --session-id, hooks are declared through --settings and the task
// context is appended to the system prompt.
type Provider struct {
	// projectsDirectory holds the transcripts of Claude Code, one folder per
	// working directory and one file per session.
	projectsDirectory string
}

// New returns the Claude Code provider reading transcripts from the Claude
// Code configuration folder.
func New() *Provider {
	return &Provider{projectsDirectory: ProjectsDirectory()}
}

// ProjectsDirectory is where Claude Code keeps its transcripts: one folder
// per working directory, one file per session.
func ProjectsDirectory() string {
	if configurationDirectory := os.Getenv("CLAUDE_CONFIG_DIR"); configurationDirectory != "" {
		return filepath.Join(configurationDirectory, "projects")
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, ".claude", "projects")
}

// hasTranscript reports whether Claude Code saved the session. It saves a
// session only once it receives a first message, so an agent closed before
// that has nothing to resume.
func (provider *Provider) hasTranscript(sessionIdentifier string) bool {
	return provider.Transcript(sessionIdentifier) != ""
}

// Transcript returns the file Claude Code records a session in.
func (provider *Provider) Transcript(sessionIdentifier string) string {
	if sessionIdentifier == "" {
		return ""
	}
	matches, err := filepath.Glob(filepath.Join(provider.projectsDirectory, "*", sessionIdentifier+".jsonl"))
	if err != nil || len(matches) == 0 {
		return ""
	}
	return matches[0]
}

// Descriptor describes Claude Code.
func (provider *Provider) Descriptor() agents.Descriptor {
	return agents.Descriptor{
		Identifier:     identifier,
		DisplayName:    "Claude Code",
		Executable:     executable,
		SupportsResume: true,
		SupportsHooks:  true,
		SupportsPrompt: true,
		Source:         agents.SourceBuiltIn,
	}
}

// Launch starts a new Claude Code session with a known identifier.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	sessionIdentifier := domain.NewIdentifier()
	arguments := append([]string{executable, "--session-id", sessionIdentifier}, commonArguments(request)...)
	if request.Prompt != "" {
		// After "--", so a variadic option does not swallow the prompt and a
		// prompt starting with a dash is not read as an option.
		arguments = append(arguments, "--", request.Prompt)
	}
	return agents.Launch{Arguments: arguments, SessionIdentifier: sessionIdentifier}, nil
}

// Resume continues an earlier Claude Code session, or the most recent one of
// the directory when the identifier is unknown. A session Claude Code never
// saved starts again as a new session.
func (provider *Provider) Resume(request agents.LaunchRequest, sessionIdentifier string) (agents.Launch, error) {
	if sessionIdentifier != "" && !provider.hasTranscript(sessionIdentifier) {
		return provider.Launch(request)
	}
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
	return append(arguments, request.ExtraArguments...)
}

// questionTools match the tools that wait for the user.
const questionTools = "AskUserQuestion|ExitPlanMode"

type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

type hookMatcher struct {
	// Matcher limits the hooks to some tools; empty means every one.
	Matcher string        `json:"matcher,omitempty"`
	Hooks   []hookCommand `json:"hooks"`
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
			// Once a question is answered, the agent works again.
			"PostToolUse": {{Matcher: questionTools, Hooks: matcherFor(agents.HookEventToolFinished)[0].Hooks}},
		},
		StatusLine: statusLineSetting{Type: "command", Command: agents.HookShellCommand(hookExecutable, agents.HookEventStatusLine)},
	}
	encoded, _ := json.Marshal(settings)
	return string(encoded)
}
