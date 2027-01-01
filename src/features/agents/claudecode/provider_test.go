package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

func TestLaunchChoosesTheSessionAndDeclaresHooks(t *testing.T) {
	contextFile := filepath.Join(t.TempDir(), "context.md")
	if err := os.WriteFile(contextFile, []byte("Use tabs."), 0o644); err != nil {
		t.Fatal(err)
	}

	launch, err := New().Launch(agents.LaunchRequest{ContextFile: contextFile, HookExecutable: "/Applications/over drive"})
	if err != nil {
		t.Fatal(err)
	}

	arguments := launch.Arguments
	if arguments[0] != "claude" || arguments[1] != "--session-id" || arguments[2] != launch.SessionIdentifier {
		t.Fatalf("arguments = %q, want claude --session-id <identifier>", arguments)
	}
	settingsIndex := slices.Index(arguments, "--settings")
	if settingsIndex < 0 {
		t.Fatalf("arguments = %q, want --settings", arguments)
	}
	var settings struct {
		Hooks map[string][]struct {
			Hooks []struct{ Command string } `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(arguments[settingsIndex+1]), &settings); err != nil {
		t.Fatalf("settings are not JSON: %v", err)
	}
	stopCommand := settings.Hooks["Stop"][0].Hooks[0].Command
	if stopCommand != agents.HookShellCommand("/Applications/over drive", "turnCompleted") {
		t.Fatalf("Stop hook = %q", stopCommand)
	}
	if failure := settings.Hooks["StopFailure"]; len(failure) != 1 || failure[0].Hooks[0].Command != agents.HookShellCommand("/Applications/over drive", "turnFailed") {
		t.Fatalf("StopFailure hook = %+v", failure)
	}
	var statusLine struct {
		StatusLine struct{ Type, Command string } `json:"statusLine"`
	}
	_ = json.Unmarshal([]byte(arguments[settingsIndex+1]), &statusLine)
	if statusLine.StatusLine.Command != agents.HookShellCommand("/Applications/over drive", "statusLine") {
		t.Fatalf("status line = %+v", statusLine)
	}
	promptIndex := slices.Index(arguments, "--append-system-prompt")
	if promptIndex < 0 || arguments[promptIndex+1] != "Use tabs." {
		t.Fatalf("arguments = %q, want the context appended to the system prompt", arguments)
	}
}

func TestResumeUsesASavedSession(t *testing.T) {
	projects := t.TempDir()
	if err := os.MkdirAll(filepath.Join(projects, "-work-task"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projects, "-work-task", "1234.jsonl"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	provider := &Provider{projectsDirectory: projects}

	launch, _ := provider.Resume(agents.LaunchRequest{}, "1234")
	if strings.Join(launch.Arguments, " ") != "claude --resume 1234" {
		t.Fatalf("arguments = %q", launch.Arguments)
	}

	launch, _ = provider.Resume(agents.LaunchRequest{Prompt: "-go on"}, "1234")
	if strings.Join(launch.Arguments, " ") != "claude --resume 1234 -- -go on" {
		t.Fatalf("arguments = %q, want the prompt after --", launch.Arguments)
	}
}

func TestResumeStartsAgainASessionNeverSaved(t *testing.T) {
	provider := &Provider{projectsDirectory: t.TempDir()}

	launch, _ := provider.Resume(agents.LaunchRequest{}, "never-saved")
	if launch.Arguments[1] != "--session-id" || launch.SessionIdentifier == "never-saved" {
		t.Fatalf("arguments = %q, want a new session", launch.Arguments)
	}
}

func TestLaunchEndsWithThePrompt(t *testing.T) {
	launch, err := New().Launch(agents.LaunchRequest{Prompt: "-fix the build", ExtraArguments: []string{"--add-dir", "/tmp"}})
	if err != nil {
		t.Fatal(err)
	}
	tail := launch.Arguments[len(launch.Arguments)-2:]
	if tail[0] != "--" || tail[1] != "-fix the build" {
		t.Fatalf("arguments = %q, want the prompt after --", launch.Arguments)
	}
}

func TestLaunchDeclaresTheMCPServersAndAllowsTheirTools(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{HookExecutable: "/opt/overdrive", MCPServers: []agents.MCPServer{{
		Name: "overdrive", Command: "/opt/overdrive", Arguments: []string{"mcp"},
		Environment: map[string]string{"OVERDRIVE_TASK_ID": "task"},
	}}})

	configuration := launch.Arguments[slices.Index(launch.Arguments, "--mcp-config")+1]
	expected := `{"mcpServers":{"overdrive":{"type":"stdio","command":"/opt/overdrive","args":["mcp"],"env":{"OVERDRIVE_TASK_ID":"task"}}}}`
	if configuration != expected {
		t.Fatalf("--mcp-config = %s", configuration)
	}
	settings := launch.Arguments[slices.Index(launch.Arguments, "--settings")+1]
	if !strings.Contains(settings, `"permissions":{"allow":["mcp__overdrive"]}`) {
		t.Fatalf("--settings = %s", settings)
	}
}

func TestTheChosenAutoCompactShareIsGivenToClaudeCode(t *testing.T) {
	provider := &Provider{projectsDirectory: t.TempDir()}
	launch, err := provider.Launch(agents.LaunchRequest{AutoCompactPercentage: 70})
	if err != nil {
		t.Fatal(err)
	}
	if got := launch.Environment[autoCompactVariable]; got != "70" {
		t.Fatalf("%s = %q, want 70", autoCompactVariable, got)
	}
	resumed, _ := provider.Resume(agents.LaunchRequest{AutoCompactPercentage: 70}, "")
	if got := resumed.Environment[autoCompactVariable]; got != "70" {
		t.Fatalf("on resume %s = %q, want 70", autoCompactVariable, got)
	}
	untouched, _ := provider.Launch(agents.LaunchRequest{})
	if _, set := untouched.Environment[autoCompactVariable]; set {
		t.Fatal("the default of Claude Code is kept")
	}
}

func TestAnAgentRunsWithTheFolderOfItsClaudeAccount(t *testing.T) {
	provider := &Provider{projectsDirectory: t.TempDir()}
	launch, _ := provider.Launch(agents.LaunchRequest{AccountDirectory: "/Users/me/.claude-work"})
	if got := launch.Environment[configurationVariable]; got != "/Users/me/.claude-work" {
		t.Fatalf("%s = %q", configurationVariable, got)
	}
	launch, _ = provider.Launch(agents.LaunchRequest{})
	if _, set := launch.Environment[configurationVariable]; set {
		t.Fatal("the default account was given a folder")
	}
}

func TestTheTranscriptOfASessionIsFoundInTheFolderOfAnyAccount(t *testing.T) {
	work := t.TempDir()
	folder := filepath.Join(work, "projects", "-work-task")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	transcript := filepath.Join(folder, "1234.jsonl")
	if err := os.WriteFile(transcript, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	provider := &Provider{projectsDirectory: t.TempDir()}
	if provider.Transcript("1234") != "" {
		t.Fatal("found a transcript of an account the provider does not know")
	}
	provider.UseAccounts(func() []string { return []string{work} })
	if found := provider.Transcript("1234"); found != transcript {
		t.Fatalf("transcript = %q", found)
	}
}

func TestLaunchDeclaresAnHTTPServerAndLeavesToolsOut(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{MCPServers: []agents.MCPServer{{
		Name: "docs", URL: "https://example.com/mcp", Headers: map[string]string{"Authorization": "Bearer token"},
		LeftOutTools: []string{"delete_page", "write_page"},
	}}})

	configuration := launch.Arguments[slices.Index(launch.Arguments, "--mcp-config")+1]
	expected := `{"mcpServers":{"docs":{"type":"http","url":"https://example.com/mcp","headers":{"Authorization":"Bearer token"}}}}`
	if configuration != expected {
		t.Fatalf("--mcp-config = %s", configuration)
	}
	if tools := launch.Arguments[slices.Index(launch.Arguments, "--disallowedTools")+1]; tools != "mcp__docs__delete_page,mcp__docs__write_page" {
		t.Fatalf("--disallowedTools = %s", tools)
	}
	without, _ := New().Launch(agents.LaunchRequest{MCPServers: []agents.MCPServer{{Name: "docs", URL: "https://example.com/mcp"}}})
	if slices.Contains(without.Arguments, "--disallowedTools") {
		t.Fatalf("arguments = %q, want no tool left out", without.Arguments)
	}
}
