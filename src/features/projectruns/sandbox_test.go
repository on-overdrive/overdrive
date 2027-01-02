package projectruns

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// sandboxOf is a sandbox where the user allowed some commands already.
func sandboxOf(t *testing.T, workspace string, allowed ...string) *Sandbox {
	t.Helper()
	return &Sandbox{
		Confinement:      confinement.Command{Confinement: confinement.Confinement{WritableFolders: []string{workspace}}},
		TemporaryFolders: filepath.Join(t.TempDir(), "temporary"),
		Allowed: func(command string, _ string) (bool, error) {
			for _, known := range allowed {
				if known == command {
					return true, nil
				}
			}
			return false, nil
		},
	}
}

// The run starts in its sandbox, or not at all where none can start.
func TestTheRunOfASandboxedAgentNeverStartsFree(t *testing.T) {
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, terminals, _ := newAgentRuns(memorySettings{})
	state, err := RunForAgent(service, AgentRunRequest{
		ProjectID: "project", TaskID: "task", WorkspaceDirectory: workspace, Command: "npm start", Sandbox: sandboxOf(t, workspace),
	})
	if err != nil {
		if len(terminals.started) != 0 || os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") != "" {
			t.Errorf("started %+v, %v", terminals.started, err)
		}
		return
	}
	started := terminals.started[0]
	if !state.Sandboxed || started.Confinement == nil && !strings.Contains(strings.Join(started.Command, " "), workspace) {
		t.Errorf("state = %+v, started %+v", state, started)
	}
}

func TestACommandTheUserAllowedLeavesTheSandbox(t *testing.T) {
	workspace := t.TempDir()
	saved := memorySettings{commandKey("project"): "npm start", commandKey("project") + interpreterSuffix: "fish"}
	for name, testCase := range map[string]struct {
		command string
		allowed string
		leaves  bool
	}{
		"given":                          {"npm start", "npm start", true},
		"another":                        {"npm start", "npm run dev", false},
		"allowed for the shell only":     {"", "npm start", false},
		"allowed with its interpreter":   {"", "# fish\nnpm start", true},
		"longer than the one allowed":    {"npm start; true", "npm start", false},
		"allowed in another interpreter": {"npm start", "# fish\nnpm start", false},
	} {
		t.Run(name, func(t *testing.T) {
			service, terminals, _ := newAgentRuns(saved)
			state, err := RunForAgent(service, AgentRunRequest{
				ProjectID: "project", TaskID: "task", WorkspaceDirectory: workspace, Command: testCase.command,
				Sandbox: sandboxOf(t, workspace, testCase.allowed),
			})
			if left := err == nil && !state.Sandboxed; left != testCase.leaves {
				t.Errorf("state = %+v, %v; started %+v", state, err, terminals.started)
			}
		})
	}
}

func TestACommandTheUserRefusesDoesNotRun(t *testing.T) {
	workspace := t.TempDir()
	service, terminals, _ := newAgentRuns(memorySettings{})
	sandbox := sandboxOf(t, workspace)
	sandbox.Leave = func(string, string) (string, error) { return "", failures.New(failures.KindDenied, "no") }
	_, err := RunForAgent(service, AgentRunRequest{ProjectID: "project", TaskID: "task", WorkspaceDirectory: workspace, Command: "npm start", Sandbox: sandbox})
	if !failures.Is(err, failures.KindDenied) || len(terminals.started) != 0 {
		t.Errorf("started %+v, %v", terminals.started, err)
	}
}

func TestACommandOfASandboxedAgentIsCheckedBeforeItRunsFree(t *testing.T) {
	workspace, key := t.TempDir(), commandKey("project")
	for name, testCase := range map[string]struct {
		choice    string
		sandboxed bool
		unchecked bool
	}{
		"of the user":                             {"", true, false},
		"of an agent in a sandbox":                {sandboxedAgentChoice, false, true},
		"of an agent without one":                 {freeAgentChoice, true, false},
		"of an unknown agent":                     {agentChoice, true, true},
		"of an unknown agent, never in a sandbox": {agentChoice, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			service, terminals, _ := newAgentRuns(memorySettings{key: "make run", key + choiceSuffix: testCase.choice})
			service.projects = fixedProjects{directory: workspace, sandboxed: testCase.sandboxed}
			configuration, err := service.Configuration("project", workspace)
			if err != nil || configuration.Unchecked != testCase.unchecked {
				t.Errorf("configuration = %+v, %v", configuration, err)
			}
			click := service.Run(RunRequest{ProjectID: "project", TaskID: "task", TerminalID: "terminal", WorkspaceDirectory: workspace})
			_, free := RunForAgent(service, AgentRunRequest{ProjectID: "project", TaskID: "task", WorkspaceDirectory: workspace})
			for who, err := range map[string]error{"the user": click, "an agent without a sandbox": free} {
				if failures.Is(err, failures.KindConflict) != testCase.unchecked {
					t.Errorf("for %s: %v", who, err)
				}
			}
			if (len(terminals.started) == 0) != testCase.unchecked {
				t.Errorf("started %+v", terminals.started)
			}
		})
	}
}

func TestTheCommandOfASandboxedAgentIsMarked(t *testing.T) {
	workspace, settings := t.TempDir(), memorySettings{}
	service, _, _ := newAgentRuns(settings)
	sandbox := sandboxOf(t, workspace, "npm start")
	if _, err := RunForAgent(service, AgentRunRequest{ProjectID: "project", TaskID: "task", WorkspaceDirectory: workspace, Command: "npm start", Sandbox: sandbox}); err != nil {
		t.Fatal(err)
	}
	if choice := settings[commandKey("project")+choiceSuffix]; choice != sandboxedAgentChoice {
		t.Errorf("chosen by %q", choice)
	}
}
