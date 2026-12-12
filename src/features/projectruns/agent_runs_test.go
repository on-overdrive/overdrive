package projectruns

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func newAgentRuns(settings memorySettings) (*Service, *recordingTerminals, *recordingFailures) {
	terminals, published := &recordingTerminals{outputs: map[string]Output{}}, &recordingFailures{}
	service := NewService(settings, fixedProjects{}, fakeInterpreters{}, terminals, published)
	terminals.ended = func(terminalID string) { service.ObserveExit(terminalID, "task", killedExitCode) }
	return service, terminals, published
}

func TestRunForAgentChoosesTheCommand(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "go.mod"), []byte("module example"), 0o600); err != nil {
		t.Fatal(err)
	}
	saved := memorySettings{commandKey("project"): "make run"}
	cases := []struct {
		name          string
		settings      memorySettings
		command       string
		workspace     string
		want          string
		wantDirectory string
	}{
		{"given by the agent", saved, "npm start", workspace, "npm start", "/elsewhere"},
		{"set by the user", saved, "", workspace, "make run", workspace},
		{"guessed from the files", memorySettings{}, "", workspace, "go run .", workspace},
		{"none", memorySettings{}, "", t.TempDir(), "", ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, terminals, _ := newAgentRuns(testCase.settings)
			state, err := RunForAgent(service, AgentRunRequest{
				ProjectID: "project", TaskID: "task", WorkspaceDirectory: testCase.workspace,
				Command: testCase.command, CommandDirectory: "/elsewhere",
			})
			if testCase.want == "" {
				if err == nil || len(terminals.started) != 0 {
					t.Fatalf("started %+v, %v", terminals.started, err)
				}
				return
			}
			if err != nil || state.Command != testCase.want || !state.Running {
				t.Fatalf("RunForAgent() = %+v, %v", state, err)
			}
			if directory := terminals.started[0].WorkingDirectory; directory != testCase.wantDirectory {
				t.Errorf("runs in %s", directory)
			}
		})
	}
}

func TestAgentAndUserShareTheRunOfAWorkspace(t *testing.T) {
	service, terminals, published := newAgentRuns(memorySettings{commandKey("project"): "make run"})
	workspace := t.TempDir()
	if _, err := Logs(service, "task", 10); err == nil {
		t.Fatal("read the output of a run that never started")
	}
	if err := service.Run(RunRequest{ProjectID: "project", TaskID: "task", TerminalID: "terminal", WorkspaceDirectory: workspace}); err != nil {
		t.Fatal(err)
	}
	terminals.outputs["terminal"] = Output{Text: "one\ntwo\nthree", Running: true}
	state, err := Logs(service, "task", 2)
	if err != nil || !state.Running || state.Command != "make run" || !reflect.DeepEqual(state.Lines, []string{"two", "three"}) {
		t.Fatalf("Logs() = %+v, %v", state, err)
	}

	// The run of the agent takes the place, and the terminal, of the user's.
	if _, err := RunForAgent(service, AgentRunRequest{ProjectID: "project", TaskID: "task", WorkspaceDirectory: workspace}); err != nil {
		t.Fatal(err)
	}
	if len(terminals.started) != 2 || terminals.started[1].TerminalID != "terminal" || len(published.published) != 0 {
		t.Fatalf("started %+v, failures %+v", terminals.started, published.published)
	}
	want := []domain.ProjectRunChangedEvent{{TaskID: "task", TerminalID: "terminal"}}
	if !reflect.DeepEqual(published.changes, want) || !reflect.DeepEqual(service.Runs(), want) {
		t.Fatalf("published %+v, runs %+v", published.changes, service.Runs())
	}
}

func TestRunsSurviveARestart(t *testing.T) {
	before, _, _ := newAgentRuns(memorySettings{})
	for _, taskID := range []string{"kept", "lost"} {
		if _, err := RunForAgent(before, AgentRunRequest{TaskID: taskID, WorkspaceDirectory: t.TempDir(), Command: "make run"}); err != nil {
			t.Fatal(err)
		}
	}
	running := HandOver(before)
	terminalID := running["kept"].TerminalID

	after, terminals, _ := newAgentRuns(memorySettings{})
	TakeOver(after, running, map[string]bool{terminalID: true})
	terminals.outputs[terminalID] = Output{Text: "ready", Running: true}
	if state, err := Logs(after, "kept", 10); err != nil || state.Command != "make run" {
		t.Fatalf("Logs() = %+v, %v", state, err)
	}
	if _, err := Logs(after, "lost", 10); err == nil {
		t.Fatal("found a run whose terminal is gone")
	}
}
