package app

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/notifications"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

// TestMain lets the test binary act as the terminal host and start confined
// programs, as the application does.
func TestMain(main *testing.M) {
	if len(os.Args) > 1 && IsTerminalHost(os.Args[1]) {
		os.Exit(RunTerminalHost(os.Args[2:]))
	}
	if len(os.Args) > 1 && IsConfinedProgram(os.Args[1]) {
		os.Exit(RunConfinedProgram(os.Args[2:]))
	}
	os.Exit(main.Run())
}

// startEchoAgent creates a task whose agent answers one line, and returns the
// task and its terminal.
func startEchoAgent(t *testing.T, application *services) (string, string) {
	t.Helper()
	project, err := application.Projects.Add(gittest.NewRepository(t))
	if err != nil {
		t.Fatal(err)
	}
	err = application.Agents.SaveCustomAgents([]domain.CustomAgentDefinition{{
		Identifier:  "echo",
		DisplayName: "Echo",
		Command:     echoAgentCommand(),
	}})
	if err != nil {
		t.Fatal(err)
	}
	task, err := application.Tasks.Create(tasks.CreateRequest{
		ProjectID: project.ID, Title: "Restart", ProviderIdentifier: "echo",
		StartPoint: tasks.StartPoint{Kind: "base"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return task.ID, domain.AgentTerminalID(task.ID)
}

func echoAgentCommand() []string {
	if runtime.GOOS == "windows" {
		return []string{"powershell.exe", "-NoLogo", "-NoProfile", "-Command",
			`Write-Output "agent ready"; $line = Read-Host; Write-Output "got $line"; Start-Sleep 1`}
	}
	return []string{"/bin/sh", "-c", `echo "agent ready"; read line; echo "got $line"; sleep 1`}
}

// TestAgentsSurviveARestartIntoAnUpdate runs two applications one after the
// other over the same data, as an update does.
func TestAgentsSurviveARestartIntoAnUpdate(t *testing.T) {
	// Next to the test binary, which the host is linked from.
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.MkdirTemp(filepath.Dir(executable), ".restart-test-*")
	if err != nil {
		t.Fatal(err)
	}
	// Windows refuses to remove the link while the test binary runs: the
	// directory of the binary goes with it.
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	paths, err := applicationpaths.ResolveAt(root)
	if err != nil {
		t.Fatal(err)
	}
	open := func() *services {
		t.Helper()
		spawner := terminalhost.NewSpawner(executable, paths.TerminalHostDirectory(), terminalHostCommand)
		application, err := newServicesAt(paths, spawner)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(application.shutdown)
		if err := application.recoverAgents(); err != nil {
			t.Fatal(err)
		}
		return application
	}
	shows := func(application *services, terminalID string, text string) func() bool {
		return func() bool {
			snapshot, err := application.Terminals.Snapshot(terminalID)
			if err != nil {
				return false
			}
			output, _ := base64.StdEncoding.DecodeString(snapshot.Data)
			return strings.Contains(string(output), text)
		}
	}

	before := open()
	shell, err := before.Terminals.OpenShell(terminals.OpenShellRequest{WorkingDirectory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	task, agentTerminal := startEchoAgent(t, before)
	waitUntil(t, "the agent output", shows(before, agentTerminal, "agent ready"))
	before.orchestrator.SetAgentStatus(task, agentTerminal, domain.TaskStatusRunning)
	identity := before.hookListener.Identity()
	hookEnvironment := before.hookListener.Environment(task, agentTerminal)

	if !before.Updates.SessionsSurviveRestart() {
		t.Fatal("the update dialog would wait for sessions that survive")
	}
	before.restartingForUpdate.Store(true)
	before.shutdown()

	// The agent ends its turn while no application listens.
	for name, value := range hookEnvironment {
		t.Setenv(name, value)
	}
	if _, err := notifications.SendHookReport("turnCompleted", nil); err == nil {
		t.Fatal("a report reached an application that quit")
	}

	after := open()

	if found := after.Terminals.Describe(agentTerminal); !found.Running || found.TaskID != task {
		t.Fatalf("Describe(agent) = %+v, want it still running", found)
	}
	if found := after.Terminals.Describe(shell.ID); !found.Running {
		t.Fatalf("Describe(shell) = %+v, want it still running", found)
	}
	// The shell, never drawn here, must not be answered a second time.
	if snapshot, err := after.Terminals.Snapshot(shell.ID); err != nil || !snapshot.AlreadyShown {
		t.Fatalf("Snapshot(shell) = %+v, %v, want output already answered", snapshot, err)
	}
	if !shows(after, agentTerminal, "agent ready")() {
		t.Fatal("the output of before the restart is lost")
	}
	if after.hookListener.Identity() != identity {
		t.Fatal("the agent cannot reach the new application")
	}
	sessions, err := after.Sessions.List(task)
	if err != nil || len(sessions) != 1 || sessions[0].EndedAt != nil {
		t.Fatalf("sessions %+v, %v, want the one still open", sessions, err)
	}
	if status := after.orchestrator.AgentStatuses(task)[agentTerminal]; status != domain.TaskStatusCompleted {
		t.Fatalf("status %q, want the turn completed during the restart", status)
	}
	// A terminal sends Enter as a carriage return.
	if err := after.Terminals.Write(agentTerminal, "hello\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the answer of the agent", shows(after, agentTerminal, "got hello"))
	waitUntil(t, "the end of the session", func() bool {
		sessions, err := after.Sessions.List(task)
		return err == nil && len(sessions) == 1 && sessions[0].EndedAt != nil
	})
}
