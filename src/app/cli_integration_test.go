package app

import (
	"bytes"
	"encoding/json"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

// TestCommandLine drives the wired services like an agent does.
func TestCommandLine(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the agent is a Unix shell command")
	}
	// The tests may run inside an Overdrive task.
	actAsNobody(t)
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	featureServices, err := newServicesAt(paths, terminalhost.Local{})
	if err != nil {
		t.Fatal(err)
	}
	defer featureServices.shutdown()

	run := func(input string, arguments ...string) (int, string) {
		var output bytes.Buffer
		code := cli.Run(arguments, paths.CommandLineConnectionFile(),
			cli.Streams{Input: strings.NewReader(input), Output: &output, Errors: &output})
		return code, output.String()
	}
	succeed := func(result any, input string, arguments ...string) {
		t.Helper()
		code, output := run(input, arguments...)
		if code != 0 {
			t.Fatalf("%v exited %d: %s", arguments, code, output)
		}
		if result != nil {
			if err := json.Unmarshal([]byte(output), result); err != nil {
				t.Fatalf("%v printed %q: %v", arguments, output, err)
			}
		}
	}
	fail := func(expectedCode int, expected string, arguments ...string) {
		t.Helper()
		if code, output := run("", arguments...); code != expectedCode || !strings.Contains(output, expected) {
			t.Fatalf("%v exited %d: %s", arguments, code, output)
		}
	}

	fail(1, "not running", "project", "list")
	if err := featureServices.commandServer.Start(); err != nil {
		t.Fatal(err)
	}
	if information, err := os.Stat(paths.CommandLineConnectionFile()); err != nil || information.Mode().Perm() != 0o600 {
		t.Fatalf("connection file = %v, %v", information, err)
	}
	err = featureServices.Agents.SaveCustomAgents([]domain.CustomAgentDefinition{{
		Identifier: "sleeper", DisplayName: "Sleeper", Command: []string{"/bin/sh", "-c", "sleep 30"},
	}})
	if err != nil {
		t.Fatal(err)
	}

	repository := gittest.NewRepository(t)
	var project domain.Project
	succeed(&project, "", "project", "add", repository)

	succeed(nil, "echo hooked > hooked.txt\n", "worktree-hook", "set", "--project", project.Name, "-")

	var worktree domain.Task
	succeed(&worktree, "", "worktree", "create", "--project", project.ID, "--branch", "from-the-command-line", "--title", "Worktree", "--from", "HEAD")
	fail(2, "--agent", "task", "create", "--project", project.ID, "--title", "No agent chosen")
	if err := featureServices.Agents.SetDefaultAgent("sleeper"); err != nil {
		t.Fatal(err)
	}
	succeed(&worktree, "", "worktree", "create", "--project", project.ID, "--branch", "second")
	if _, err := os.Stat(worktree.WorktreePath + "/hooked.txt"); err != nil {
		t.Fatalf("the worktree hook did not run: %v", err)
	}

	// Inside a task, the task and its project need no name.
	actAs(t, featureServices, worktree.ID, domain.SandboxChoiceOff)
	var shown domain.Task
	succeed(&shown, "", "task", "show")
	if shown.ID != worktree.ID {
		t.Fatalf("task show = %+v", shown)
	}
	succeed(&shown, "", "task", "rename", "second", "Renamed")
	fail(1, "takes no prompt", "task", "start", "--prompt", "go")
	fail(2, "name the task", "task", "delete")

	// The project runs in a terminal of the task while its output is read.
	fail(1, "was not started", "app", "logs")
	t.Chdir(worktree.WorktreePath)
	var started cli.ApplicationRun
	succeed(&started, "", "app", "run", "--", "echo listening; sleep 30")
	if !started.Running || !started.Configured {
		t.Fatalf("app run = %+v", started)
	}
	configuration, err := featureServices.ProjectRuns.Configuration(project.ID, "")
	if err != nil || configuration.Command != "echo listening; sleep 30" {
		t.Fatalf("run command = %+v, %v", configuration, err)
	}
	fail(2, "give the command", "app", "run", "--save")
	logs := func() cli.ApplicationRun {
		t.Helper()
		var state cli.ApplicationRun
		succeed(&state, "", "app", "logs")
		return state
	}
	deadline := time.Now().Add(10 * time.Second)
	for !slices.Contains(logs().Lines, "listening") {
		if time.Now().After(deadline) {
			t.Fatalf("app logs = %+v", logs())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !logs().Running {
		t.Fatal("reading the output stopped the application")
	}
	succeed(nil, "", "app", "run", "--", "echo replaced; sleep 30")
	for !slices.Contains(logs().Lines, "replaced") {
		if time.Now().After(deadline) {
			t.Fatalf("app logs = %+v", logs())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if slices.Contains(logs().Lines, "listening") {
		t.Fatal("the new run kept the output of the previous one")
	}
	succeed(nil, "", "app", "stop")
	if state := logs(); state.Running || state.ExitCode == nil {
		t.Fatalf("app logs after app stop = %+v", state)
	}

	// Another agent follows the agent of the task, and stops it.
	succeed(nil, "", "task", "start")
	var agents []cli.TaskAgent
	succeed(&agents, "", "task", "agents")
	if len(agents) != 1 || !agents[0].Running || agents[0].TaskID != worktree.ID || agents[0].Agent != "sleeper" {
		t.Fatalf("task agents = %+v", agents)
	}
	var report struct {
		Running  bool `json:"running"`
		TimedOut bool `json:"timedOut"`
	}
	succeed(&report, "", "task", "wait", "Renamed", "--timeout", "100ms")
	if !report.Running || !report.TimedOut {
		t.Fatalf("task wait = %+v", report)
	}
	fail(1, "cannot tell", "task", "send", "Renamed", "--message", "Hello")
	fail(1, "not at work", "task", "interrupt", "Renamed")
	succeed(nil, "", "task", "stop", "--terminal", agents[0].TerminalID)
	succeed(&agents, "", "task", "agents")
	if len(agents) != 0 {
		t.Fatalf("task agents after task stop = %+v", agents)
	}
	var state cli.WorktreeState
	succeed(&state, "", "worktree", "status")
	if state.Missing || state.UncommittedFiles != 1 {
		t.Fatalf("worktree status = %+v", state)
	}

	var schedule cli.Schedule
	fail(1, "accepts a prompt", "schedule", "create", "--title", "Nightly", "--prompt", "check", "--daily", "02:00")
	succeed(&schedule, "", "schedule", "create", "--title", "Nightly", "--prompt", "check", "--daily", "02:00", "--agent", "claude-code")
	succeed(&schedule, "", "schedule", "update", "Nightly", "--weekly", "mon,thu")
	if schedule.Recurrence != "weekly" || schedule.TimeOfDay != "02:00" || len(schedule.Weekdays) != 2 || schedule.ProjectID != project.ID {
		t.Fatalf("schedule = %+v", schedule)
	}
	succeed(nil, "", "schedule", "disable", schedule.ID[:8])
	succeed(nil, "", "schedule", "delete", "Nightly")

	succeed(nil, "", "task", "delete", "Renamed", "--delete-branch", "--force")
	fail(1, "no task matches", "task", "show", "Renamed")
	fail(2, "unknown command", "task", "explode")
	fail(2, "flag provided but not defined", "task", "list", "--nope")
}
