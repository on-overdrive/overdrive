package projectruns

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAgentConfiguresTheRunCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are for a Unix shell")
	}
	workspace := t.TempDir()
	frontend := filepath.Join(workspace, "front end")
	if err := os.Mkdir(frontend, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "go.mod"), []byte("module example"), 0o600); err != nil {
		t.Fatal(err)
	}
	key := commandKey("project")
	byUser := func() memorySettings { return memorySettings{key: "make run", key + interpreterSuffix: "bash"} }
	byAgent := func() memorySettings { return memorySettings{key: "make run", key + choiceSuffix: agentChoice} }
	cases := []struct {
		name       string
		settings   memorySettings
		command    string
		directory  string
		replace    bool
		want       string
		configured bool
	}{
		{"none yet", memorySettings{}, "npm start", workspace, false, "npm start", true},
		{"guessed", memorySettings{}, "", frontend, false, "go run .", true},
		{"in a subfolder", memorySettings{}, "npm start", frontend, false, "cd 'front end' && npm start", true},
		{"outside the workspace", memorySettings{}, "npm start", t.TempDir(), false, "", false},
		{"naming the workspace", memorySettings{}, "cd " + workspace + " && npm start", workspace, false, "", false},
		{"set by the user", byUser(), "npm start", workspace, false, "make run", false},
		{"set by the user, who asks to change it", byUser(), "npm start", workspace, true, "npm start", true},
		{"set by an agent", byAgent(), "npm start", workspace, false, "npm start", true},
		{"already saved", byUser(), "", workspace, false, "make run", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, _, _ := newAgentRuns(testCase.settings)
			state, err := RunForAgent(service, AgentRunRequest{
				ProjectID: "project", TaskID: "task", WorkspaceDirectory: workspace,
				Command: testCase.command, CommandDirectory: testCase.directory, Replace: testCase.replace,
			})
			if err != nil || state.Configured != testCase.configured {
				t.Fatalf("RunForAgent() = %+v, %v", state, err)
			}
			if saved := testCase.settings[key]; saved != testCase.want {
				t.Errorf("run command = %q, want %q", saved, testCase.want)
			}
			if testCase.configured && testCase.settings[key+interpreterSuffix] != "" {
				t.Error("kept the interpreter of the previous command")
			}
		})
	}
}

func TestAgentsLeaveTheCommandOnceTheUserSavedIt(t *testing.T) {
	settings := memorySettings{}
	service, _, _ := newAgentRuns(settings)
	run := func(command string) {
		t.Helper()
		if _, err := RunForAgent(service, AgentRunRequest{ProjectID: "project", TaskID: "task", WorkspaceDirectory: t.TempDir(), Command: command}); err != nil {
			t.Fatal(err)
		}
	}
	run("npm start")
	if err := service.Save(Configuration{ProjectID: "project", Command: settings[commandKey("project")]}); err != nil {
		t.Fatal(err)
	}
	run("npm run storybook")
	if saved := settings[commandKey("project")]; saved != "npm start" {
		t.Fatalf("run command = %q", saved)
	}
}
