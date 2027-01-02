package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

// TestTeamAcrossProjects has the agent of a task start one in another
// project, as it does from its terminal, then exchange a signal with it.
func TestTeamAcrossProjects(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the agent is a Unix shell command")
	}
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
	if err := featureServices.commandServer.Start(); err != nil {
		t.Fatal(err)
	}
	run := func(result any, arguments ...string) {
		t.Helper()
		var output bytes.Buffer
		if code := cli.Run(arguments, paths.CommandLineConnectionFile(), cli.Streams{Input: strings.NewReader(""), Output: &output, Errors: &output}); code != 0 {
			t.Fatalf("%v exited %d: %s", arguments, code, output.String())
		}
		if err := json.Unmarshal(output.Bytes(), result); err != nil {
			t.Fatalf("%v printed %q: %v", arguments, output.String(), err)
		}
	}

	if err := featureServices.Agents.SaveCustomAgents([]domain.CustomAgentDefinition{{
		Identifier: "sleeper", DisplayName: "Sleeper", Command: []string{"/bin/sh", "-c", "sleep 30"},
	}}); err != nil {
		t.Fatal(err)
	}
	var api, web domain.Project
	run(&api, "project", "add", gittest.NewRepository(t))
	run(&web, "project", "add", gittest.NewRepository(t))

	var lead, member domain.Task
	run(&lead, "task", "create", "--project", api.ID, "--title", "Ticket", "--branch", "ticket", "--agent", "sleeper", "--wait")
	actAs(t, featureServices, lead.ID, domain.SandboxChoiceOff)
	run(&member, "task", "create", "--project", web.ID, "--title", "Screens", "--wait")
	if member.LeadTaskID != lead.ID || member.Branch != "ticket" {
		t.Fatalf("member = %+v", member)
	}
	// --wait returns once the worktree is ready. The context is written after
	// that, before the agent starts.
	waitUntil(t, "the agent of the member", func() bool {
		return featureServices.Terminals.Describe(domain.AgentTerminalID(member.ID)).Running
	})
	context, err := os.ReadFile(filepath.Join(member.WorktreePath, ".overdrive", "context.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(context), "`Ticket (project "+api.Name+")`") {
		t.Fatalf("the member does not know its lead:\n%s", context)
	}

	var signal domain.TeamSignal
	run(&signal, "team", "signal", "client-generated", "--message", "2.4.0")
	actAs(t, featureServices, member.ID, domain.SandboxChoiceOff)
	var wait domain.TeamSignalWait
	run(&wait, "team", "wait", "client-generated")
	if wait.Signal == nil || wait.Signal.Message != "2.4.0" {
		t.Fatalf("wait = %+v", wait)
	}
	// Nothing is typed into a custom agent, so it has to ask again.
	run(&wait, "team", "wait", "client-generated", "--next")
	if wait.WillBeTold {
		t.Fatalf("wait = %+v", wait)
	}
	var team domain.Team
	run(&team, "team", "show")
	if team.LeadTaskID != lead.ID || len(team.Members) != 2 || team.Members[1].Project != web.Name || len(team.Signals) != 1 {
		t.Fatalf("team = %+v", team)
	}

	if err := featureServices.Tasks.Delete(tasks.DeleteRequest{TaskID: lead.ID, Force: true}); err != nil {
		t.Fatal(err)
	}
	left, err := featureServices.taskRepository.Find(member.ID)
	if err != nil || left.LeadTaskID != "" {
		t.Fatalf("member without its lead = %+v, %v", left, err)
	}
}
