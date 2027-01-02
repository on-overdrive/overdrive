package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

func TestLaunchSetsTheNotifyProgram(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{HookExecutable: `/opt/overdrive`, ContextFile: "/work/.overdrive/context.md"})

	expected := []string{"codex", "-c", `notify=["/opt/overdrive","hook","turnCompleted"]`, agents.ContextPrompt("/work/.overdrive/context.md")}
	if strings.Join(launch.Arguments, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("arguments = %q, want %q", launch.Arguments, expected)
	}
}

func TestResumeGoesOnWithThePrompt(t *testing.T) {
	for prompt, expected := range map[string]string{
		"":       "codex resume 1234",
		"-go on": "codex resume 1234 -- -go on",
	} {
		launch, _ := New().Resume(agents.LaunchRequest{Prompt: prompt}, "1234")
		if strings.Join(launch.Arguments, " ") != expected {
			t.Fatalf("arguments = %q, want %q", launch.Arguments, expected)
		}
	}
}

func TestFindSessionReadsBothMetadataFormats(t *testing.T) {
	sessions := t.TempDir()
	day := filepath.Join(sessions, "2026", "11", "26")
	if err := os.MkdirAll(day, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, firstLine string) {
		if err := os.WriteFile(filepath.Join(day, name), []byte(firstLine+"\n{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("rollout-a.jsonl", `{"type":"session_meta","payload":{"id":"new-format","cwd":"/work/task"}}`)
	write("rollout-b.jsonl", `{"id":"other-directory","cwd":"/work/other"}`)

	identifier, err := findSession(sessions, "/work/task", time.Now().Add(-time.Minute))
	if err != nil || identifier != "new-format" {
		t.Fatalf("findSession() = %q, %v, want new-format", identifier, err)
	}

	if _, err := findSession(sessions, "/work/task", time.Now().Add(time.Hour)); err != agents.ErrSessionUnknown {
		t.Fatalf("findSession() with a later start = %v, want ErrSessionUnknown", err)
	}
}

func TestLaunchDeclaresTheMCPServers(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{MCPServers: []agents.MCPServer{{
		Name: "overdrive", Command: `/opt/over"drive`, Arguments: []string{"mcp"},
		Environment: map[string]string{"OVERDRIVE_TASK_ID": "task"}, ForwardedVariables: []string{"PROOF"},
	}}})

	expected := []string{"codex",
		"-c", `mcp_servers.overdrive.command="/opt/over\"drive"`,
		"-c", `mcp_servers.overdrive.args=["mcp"]`,
		"-c", `mcp_servers.overdrive.env={"OVERDRIVE_TASK_ID"="task"}`,
		"-c", `mcp_servers.overdrive.env_vars=["PROOF"]`,
		"-c", `mcp_servers.overdrive.tool_timeout_sec=900`,
	}
	if strings.Join(launch.Arguments, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("arguments = %q, want %q", launch.Arguments, expected)
	}
}

func TestLaunchDeclaresAnHTTPServerAndLeavesToolsOut(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{MCPServers: []agents.MCPServer{{
		Name: "docs", URL: "https://example.com/mcp", Headers: map[string]string{"Authorization": "Bearer token"},
		LeftOutTools: []string{"delete_page", "write_page"},
	}}})

	expected := []string{"codex",
		"-c", `mcp_servers.docs.url="https://example.com/mcp"`,
		"-c", `mcp_servers.docs.http_headers={"Authorization"="Bearer token"}`,
		"-c", `mcp_servers.docs.disabled_tools=["delete_page","write_page"]`,
		"-c", `mcp_servers.docs.tool_timeout_sec=900`,
	}
	if strings.Join(launch.Arguments, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("arguments = %q, want %q", launch.Arguments, expected)
	}
}
