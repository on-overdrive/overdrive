// Package codex adapts the OpenAI Codex command line interface.
package codex

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// Identifier names this agent among the agents.
const Identifier = identifier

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
		// mcp_servers declares stdio and HTTP servers, disabled_tools leaves
		// a tool out.
		SupportsMCPServers:    true,
		SupportsMCPToolFilter: true,
		Source:                agents.SourceBuiltIn,
	}
}

// Launch starts a new Codex session.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	arguments := append([]string{executable}, notifyArguments(request)...)
	arguments = append(arguments, mcpArguments(request)...)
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
		arguments = append(arguments, mcpArguments(request)...)
		return agents.Launch{Arguments: append(arguments, request.ExtraArguments...)}, nil
	}
	arguments := append([]string{executable, "resume", sessionIdentifier}, notifyArguments(request)...)
	arguments = append(arguments, mcpArguments(request)...)
	arguments = append(arguments, request.ExtraArguments...)
	if request.Prompt != "" {
		arguments = append(arguments, "--", request.Prompt)
	}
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

// mcpToolTimeoutSeconds lets a tool call wait for the user: the default of
// Codex, a minute, would end it first.
const mcpToolTimeoutSeconds = "900"

// mcpArguments declare the MCP servers through configuration overrides, in
// TOML, besides those of the user.
func mcpArguments(request agents.LaunchRequest) []string {
	arguments := []string{}
	for _, server := range request.MCPServers {
		prefix := "mcp_servers." + server.Name + "."
		if server.Remote() {
			arguments = append(arguments, "-c", prefix+`url="`+escapeTomlString(server.URL)+`"`)
			if len(server.Headers) > 0 {
				arguments = append(arguments, "-c", prefix+"http_headers="+tomlTable(server.Headers))
			}
		} else {
			arguments = append(arguments,
				"-c", prefix+`command="`+escapeTomlString(server.Command)+`"`,
				"-c", prefix+"args="+tomlArray(server.Arguments),
				"-c", prefix+"env="+tomlTable(server.Environment),
			)
			if len(server.ForwardedVariables) > 0 {
				// Codex gives a server few of its own variables unless they are named,
				// and a value written here would show to other programs.
				arguments = append(arguments, "-c", prefix+"env_vars="+tomlArray(server.ForwardedVariables))
			}
		}
		if len(server.LeftOutTools) > 0 {
			arguments = append(arguments, "-c", prefix+"disabled_tools="+tomlArray(server.LeftOutTools))
		}
		arguments = append(arguments, "-c", prefix+"tool_timeout_sec="+mcpToolTimeoutSeconds)
	}
	return arguments
}

// tomlArray writes an array of strings.
func tomlArray(values []string) string {
	quoted := make([]string, len(values))
	for index, value := range values {
		quoted[index] = `"` + escapeTomlString(value) + `"`
	}
	return "[" + strings.Join(quoted, ",") + "]"
}

// tomlTable writes an inline table of strings, its names in order.
func tomlTable(values map[string]string) string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	entries := make([]string, len(names))
	for index, name := range names {
		entries[index] = `"` + escapeTomlString(name) + `"="` + escapeTomlString(values[name]) + `"`
	}
	return "{" + strings.Join(entries, ",") + "}"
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
