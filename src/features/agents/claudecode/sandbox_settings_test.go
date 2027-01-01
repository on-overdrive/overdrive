package claudecode

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

type launchedSandbox struct {
	Enabled                  bool
	FailIfUnavailable        bool
	AllowUnsandboxedCommands *bool
	ExcludedCommands         []string
	Filesystem               struct{ AllowWrite []string }
	Network                  struct{ AllowLocalBinding bool }
	Credentials              struct{ Preset string }
}

func launchedSettings(t *testing.T, request agents.LaunchRequest) map[string]json.RawMessage {
	t.Helper()
	// Where Claude Code has a sandbox, whatever runs the test.
	provider := New()
	provider.system = "linux"
	launch, err := provider.Launch(request)
	if err != nil {
		t.Fatal(err)
	}
	index := slices.Index(launch.Arguments, "--settings")
	if index < 0 {
		t.Fatalf("arguments = %q, want --settings", launch.Arguments)
	}
	settings := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(launch.Arguments[index+1]), &settings); err != nil {
		t.Fatalf("settings are not JSON: %v", err)
	}
	return settings
}

func TestASandboxedLaunchConfinesTheCommandsOfClaudeCode(t *testing.T) {
	settings := launchedSettings(t, agents.LaunchRequest{
		HookExecutable: "/opt/overdrive",
		Sandbox:        &agents.Sandbox{WritableFolders: []string{"/work/repository/.git"}, CacheFolders: []string{"/home/user/.npm"}},
	})

	var sandbox launchedSandbox
	if err := json.Unmarshal(settings["sandbox"], &sandbox); err != nil {
		t.Fatalf("sandbox = %s: %v", settings["sandbox"], err)
	}
	if !sandbox.Enabled || !sandbox.FailIfUnavailable {
		t.Fatalf("sandbox = %+v, want it on and required", sandbox)
	}
	if sandbox.AllowUnsandboxedCommands == nil || *sandbox.AllowUnsandboxedCommands {
		t.Fatalf("sandbox = %s, want no retry outside the sandbox", settings["sandbox"])
	}
	if !slices.Equal(sandbox.Filesystem.AllowWrite, []string{"/work/repository/.git", "/home/user/.npm"}) {
		t.Fatalf("allowWrite = %q", sandbox.Filesystem.AllowWrite)
	}
	if !sandbox.Network.AllowLocalBinding {
		t.Fatalf("sandbox = %s, want commands to listen on local ports", settings["sandbox"])
	}
	if sandbox.Credentials.Preset != "standard" {
		t.Fatalf("credentials = %+v, want the standard preset", sandbox.Credentials)
	}
	if !slices.Equal(sandbox.ExcludedCommands, []string{`"$OVERDRIVE_CLI" *`}) {
		t.Fatalf("excludedCommands = %q, want only the Overdrive command line", sandbox.ExcludedCommands)
	}
	if _, found := settings["hooks"]; !found {
		t.Fatal("the hooks are kept beside the sandbox")
	}
}

func TestASandboxWithoutHooksStillGivesSettings(t *testing.T) {
	settings := launchedSettings(t, agents.LaunchRequest{Sandbox: &agents.Sandbox{}})

	if _, found := settings["sandbox"]; !found {
		t.Fatal("want the sandbox settings")
	}
	if _, found := settings["hooks"]; found {
		t.Fatalf("settings = %v, want no hooks without the hook executable", settings)
	}
}

func TestAnUnsandboxedLaunchLeavesTheSandboxOfClaudeCodeAlone(t *testing.T) {
	settings := launchedSettings(t, agents.LaunchRequest{HookExecutable: "/opt/overdrive"})

	if sandbox, found := settings["sandbox"]; found {
		t.Fatalf("sandbox = %s, want the user's own settings to apply", sandbox)
	}
}

func TestOnlyASandboxedAgentLearnsHowToLeaveItsSandbox(t *testing.T) {
	for system, sandbox := range map[string]*agents.Sandbox{"linux": {}, "darwin": nil, "windows": {}} {
		provider := New()
		provider.system = system
		launch, err := provider.Launch(agents.LaunchRequest{Sandbox: sandbox})
		if err != nil {
			t.Fatal(err)
		}
		told := slices.ContainsFunc(launch.Arguments, func(argument string) bool { return strings.Contains(argument, "sandbox_run") })
		if told != (system == "linux") {
			t.Errorf("%s: told = %v in %q", system, told, launch.Arguments)
		}
	}
}
