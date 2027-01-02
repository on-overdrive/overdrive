// Package opencode adapts the OpenCode command line interface.
package opencode

import (
	"context"
	"encoding/json"
	"maps"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// Identifier names this agent among the agents.
const Identifier = identifier

const (
	identifier = "opencode"
	executable = "opencode"
	// PluginRelativePath is where the overdrive plugin is written in the
	// worktree. OpenCode loads project plugins from .opencode/plugin, which
	// also overwrites the plugin of earlier versions there.
	PluginRelativePath = ".opencode/plugin/overdrive.js"
	sessionListLimit   = "20"
)

// Provider launches OpenCode. A generated project plugin reports the state
// of the agent; the session is found afterwards with `opencode session list`.
type Provider struct{}

// New returns the OpenCode provider.
func New() *Provider {
	return &Provider{}
}

// Descriptor describes OpenCode.
func (provider *Provider) Descriptor() agents.Descriptor {
	return agents.Descriptor{
		Identifier:     identifier,
		DisplayName:    "OpenCode",
		Executable:     executable,
		SupportsResume: true,
		SupportsHooks:  true,
		SupportsPrompt: true,
		// The inline configuration declares local and remote servers, and its
		// tools map turns a tool off.
		SupportsMCPServers:    true,
		SupportsMCPToolFilter: true,
		Source:                agents.SourceBuiltIn,
	}
}

// ReportsRequests tells that no request of the agent goes unnoticed: the generated plugin tells of each one.
func (provider *Provider) ReportsRequests() bool {
	return true
}

// Launch starts a new OpenCode session.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	arguments := append([]string{executable}, request.ExtraArguments...)
	if prompt := agents.FirstPrompt(request); prompt != "" {
		arguments = append(arguments, "--prompt", prompt)
	}
	return agents.Launch{Arguments: arguments, Files: pluginFiles(request), Environment: mcpEnvironment(request)}, nil
}

// Resume continues an earlier OpenCode session, or the last one when the
// identifier is unknown.
func (provider *Provider) Resume(request agents.LaunchRequest, sessionIdentifier string) (agents.Launch, error) {
	if sessionIdentifier == "" {
		return agents.Launch{
			Arguments:   append([]string{executable, "--continue"}, request.ExtraArguments...),
			Files:       pluginFiles(request),
			Environment: mcpEnvironment(request),
		}, nil
	}
	arguments := append([]string{executable, "--session", sessionIdentifier}, request.ExtraArguments...)
	if request.Prompt != "" {
		arguments = append(arguments, "--prompt", request.Prompt)
	}
	return agents.Launch{
		Arguments:         arguments,
		SessionIdentifier: sessionIdentifier,
		Files:             pluginFiles(request),
		Environment:       mcpEnvironment(request),
	}, nil
}

type listedSession struct {
	ID        string `json:"id"`
	Directory string `json:"directory"`
	Created   int64  `json:"created"`
}

// DiscoverSession asks OpenCode for the newest session of the working
// directory created after the launch.
func (provider *Provider) DiscoverSession(ctx context.Context, workingDirectory string, startedAfter time.Time) (string, error) {
	path, err := executablelookup.Find(executable)
	if err != nil {
		return "", err
	}
	command := exec.CommandContext(ctx, path, "session", "list", "--format", "json", "--max-count", sessionListLimit)
	command.Dir = workingDirectory
	process.HideConsoleWindow(command)
	output, err := command.Output()
	if err != nil {
		return "", agents.ErrSessionUnknown
	}
	return newestSession(output, workingDirectory, startedAfter)
}

func newestSession(output []byte, workingDirectory string, startedAfter time.Time) (string, error) {
	var sessions []listedSession
	if err := json.Unmarshal(output, &sessions); err != nil {
		return "", agents.ErrSessionUnknown
	}
	threshold := startedAfter.UnixMilli()
	var newest listedSession
	for _, session := range sessions {
		if filepath.Clean(session.Directory) != filepath.Clean(workingDirectory) || session.Created < threshold {
			continue
		}
		if session.Created > newest.Created {
			newest = session
		}
	}
	if newest.ID == "" {
		return "", agents.ErrSessionUnknown
	}
	return newest.ID, nil
}

// configurationContentVariable holds configuration OpenCode merges into the
// configuration of the user.
const configurationContentVariable = "OPENCODE_CONFIG_CONTENT"

type mcpServerSetting struct {
	Type        string            `json:"type"`
	Command     []string          `json:"command,omitempty"`
	Environment map[string]string `json:"environment,omitempty"`
	URL         string            `json:"url,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	// OAuth is false for a server that authenticates with its headers, which
	// OpenCode would otherwise try to sign in to.
	OAuth   *bool `json:"oauth,omitempty"`
	Enabled bool  `json:"enabled"`
}

// toolNameCharacters are those OpenCode replaces by an underscore when it
// names a tool after its server.
var toolNameCharacters = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// mcpEnvironment declares the MCP servers, local or remote, in an inline
// configuration, and turns off the tools they leave out through its tools
// map, where OpenCode names a tool <server>_<tool>.
func mcpEnvironment(request agents.LaunchRequest) map[string]string {
	if len(request.MCPServers) == 0 {
		return nil
	}
	servers := map[string]mcpServerSetting{}
	tools := map[string]bool{}
	for _, server := range request.MCPServers {
		if server.Remote() {
			setting := mcpServerSetting{Type: "remote", URL: server.URL, Headers: server.Headers, Enabled: true}
			if len(server.Headers) > 0 {
				withoutOAuth := false
				setting.OAuth = &withoutOAuth
			}
			servers[server.Name] = setting
		} else {
			servers[server.Name] = mcpServerSetting{
				Type:        "local",
				Command:     append([]string{server.Command}, server.Arguments...),
				Environment: withForwarded(server, request.SecretEnvironment),
				Enabled:     true,
			}
		}
		for _, tool := range server.LeftOutTools {
			tools[toolNameCharacters.ReplaceAllString(server.Name+"_"+tool, "_")] = false
		}
	}
	configuration := map[string]any{"mcp": servers}
	if len(tools) > 0 {
		configuration["tools"] = tools
	}
	encoded, _ := json.Marshal(configuration)
	return map[string]string{configurationContentVariable: string(encoded)}
}

// withForwarded adds the variables of the agent a server needs to its own. The
// whole configuration is a variable of OpenCode, so they stay out of reach.
func withForwarded(server agents.MCPServer, secrets map[string]string) map[string]string {
	environment := maps.Clone(server.Environment)
	for _, name := range server.ForwardedVariables {
		if value := secrets[name]; value != "" {
			if environment == nil {
				environment = map[string]string{}
			}
			environment[name] = value
		}
	}
	return environment
}

func pluginFiles(request agents.LaunchRequest) []agents.GeneratedFile {
	if request.HookExecutable == "" {
		return nil
	}
	return []agents.GeneratedFile{{
		Path:    filepath.Join(request.WorkingDirectory, PluginRelativePath),
		Content: pluginSource(request.HookExecutable, request.HookEnvironment),
	}}
}

// pluginSource is an OpenCode plugin forwarding session states to the
// overdrive hook command, in the plugin format of OpenCode 2: a default
// export with an id and a setup function. The plugin runs in the shared
// OpenCode service rather than in the terminal, so the variables that
// identify the agent are written into it.
func pluginSource(hookExecutable string, hookEnvironment map[string]string) string {
	encodedExecutable, _ := json.Marshal(hookExecutable)
	if hookEnvironment == nil {
		hookEnvironment = map[string]string{}
	}
	encodedEnvironment, _ := json.Marshal(hookEnvironment)
	return `// Generated by overdrive to report the state of this agent. Do not edit.
import { spawn } from "node:child_process";

const hookExecutable = ` + string(encodedExecutable) + `;
const hookEnvironment = ` + string(encodedEnvironment) + `;

function report(event) {
  try {
    spawn(hookExecutable, ["hook", event], {
      stdio: "ignore",
      detached: true,
      env: { ...process.env, ...hookEnvironment },
    }).unref();
  } catch {}
}

export default {
  id: "overdrive",
  setup(context) {
    const controller = new AbortController();
    (async () => {
      try {
        for await (const event of context.event.subscribe({ signal: controller.signal })) {
          switch (event.type) {
            case "session.status": {
              const status = event.data?.status?.type;
              if (status === "busy") report("` + agents.HookEventToolStarted + `");
              if (status === "idle") report("` + agents.HookEventTurnCompleted + `");
              break;
            }
            case "permission.asked":
              report("` + agents.HookEventNeedsInput + `");
              break;
          }
        }
      } catch {}
    })();
    return () => controller.abort();
  },
};
`
}
