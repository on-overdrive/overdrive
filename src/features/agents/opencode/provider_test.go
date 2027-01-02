package opencode

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

func TestLaunchWritesThePluginAndResumeUsesTheSession(t *testing.T) {
	provider := New()
	launch, _ := provider.Launch(agents.LaunchRequest{
		WorkingDirectory: "/work",
		HookExecutable:   "/opt/overdrive",
		HookEnvironment:  map[string]string{"OVERDRIVE_TASK_ID": "task-1"},
	})
	if len(launch.Files) != 1 || launch.Files[0].Path != filepath.Join("/work", PluginRelativePath) {
		t.Fatalf("files = %+v, want the plugin in the worktree", launch.Files)
	}
	if !strings.Contains(launch.Files[0].Content, `"/opt/overdrive"`) {
		t.Fatalf("plugin does not call the hook executable:\n%s", launch.Files[0].Content)
	}
	// OpenCode 2 loads a default export with an id and a setup function, and
	// runs it outside the terminal: the agent is named in the plugin itself.
	for _, expected := range []string{"export default {", `id: "overdrive"`, "setup(context)", `"OVERDRIVE_TASK_ID":"task-1"`} {
		if !strings.Contains(launch.Files[0].Content, expected) {
			t.Fatalf("plugin lacks %s:\n%s", expected, launch.Files[0].Content)
		}
	}

	resumed, _ := provider.Resume(agents.LaunchRequest{}, "ses_123")
	if strings.Join(resumed.Arguments, " ") != "opencode --session ses_123" {
		t.Fatalf("resume arguments = %q", resumed.Arguments)
	}
	resumed, _ = provider.Resume(agents.LaunchRequest{Prompt: "go on"}, "ses_123")
	if strings.Join(resumed.Arguments, " ") != "opencode --session ses_123 --prompt go on" {
		t.Fatalf("resume arguments = %q", resumed.Arguments)
	}
}

func TestNewestSessionFiltersByDirectoryAndTime(t *testing.T) {
	startedAt := time.UnixMilli(2_000)
	output := []byte(`[
		{"id":"ses_old","directory":"/work","created":1000},
		{"id":"ses_new","directory":"/work","created":3000},
		{"id":"ses_elsewhere","directory":"/other","created":4000}
	]`)

	identifier, err := newestSession(output, "/work", startedAt)
	if err != nil || identifier != "ses_new" {
		t.Fatalf("newestSession() = %q, %v, want ses_new", identifier, err)
	}
}

func TestLaunchDeclaresTheMCPServersInlineConfiguration(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{
		SecretEnvironment: map[string]string{"PROOF": "secret", "OTHER": "unasked"},
		MCPServers: []agents.MCPServer{{
			Name: "overdrive", Command: "/opt/overdrive", Arguments: []string{"mcp"},
			Environment: map[string]string{"OVERDRIVE_TASK_ID": "task"}, ForwardedVariables: []string{"PROOF"},
		}},
	})

	expected := `{"mcp":{"overdrive":{"type":"local","command":["/opt/overdrive","mcp"],"environment":{"OVERDRIVE_TASK_ID":"task","PROOF":"secret"},"enabled":true}}}`
	if launch.Environment["OPENCODE_CONFIG_CONTENT"] != expected {
		t.Fatalf("environment = %v", launch.Environment)
	}
	if without, _ := New().Launch(agents.LaunchRequest{}); without.Environment != nil {
		t.Fatalf("environment without servers = %v", without.Environment)
	}
}

func TestLaunchDeclaresARemoteServerAndTurnsToolsOff(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{MCPServers: []agents.MCPServer{{
		Name: "my docs", URL: "https://example.com/mcp", Headers: map[string]string{"Authorization": "Bearer token"},
		LeftOutTools: []string{"delete.page"},
	}}})

	expected := `{"mcp":{"my docs":{"type":"remote","url":"https://example.com/mcp","headers":{"Authorization":"Bearer token"},"oauth":false,"enabled":true}},"tools":{"my_docs_delete_page":false}}`
	if launch.Environment["OPENCODE_CONFIG_CONTENT"] != expected {
		t.Fatalf("environment = %v", launch.Environment)
	}
}
