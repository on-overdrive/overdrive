package app

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projectruns"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

// endLimit bounds the wait for what a command of an agent starts.
const endLimit = 20 * time.Second

// pipedSpawner runs the programs of the terminals without a pseudo-terminal,
// which the sandbox of an agent that runs the tests would refuse.
type pipedSpawner struct{}

func (pipedSpawner) Spawn(specification terminalhost.Specification) (terminalhost.Process, error) {
	output, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	command := exec.Command(specification.Program, specification.Arguments...)
	command.Dir, command.Env = specification.Directory, specification.Environment
	command.Stdout, command.Stderr = writer, writer
	err = command.Start()
	_ = writer.Close()
	if err != nil {
		_ = output.Close()
		return nil, err
	}
	return &pipedProcess{output: output, command: command}, nil
}

type pipedProcess struct {
	output  io.ReadCloser
	command *exec.Cmd
}

func (process *pipedProcess) Read(buffer []byte) (int, error) { return process.output.Read(buffer) }
func (process *pipedProcess) Write([]byte) error              { return nil }
func (process *pipedProcess) Resize(int, int) error           { return nil }
func (process *pipedProcess) ForegroundArguments() []string   { return nil }
func (process *pipedProcess) Close()                          { _ = process.command.Process.Kill() }
func (process *pipedProcess) Wait() int {
	_ = process.command.Wait()
	return process.command.ProcessState.ExitCode()
}

// sandboxedAgent is Overdrive with a task whose agent runs in a sandbox, all in
// folders of the test.
type sandboxedAgent struct {
	services *services
	paths    applicationpaths.Paths
	// outside is a folder the sandbox of the agent does not open.
	outside  string
	worktree string
}

func newSandboxedAgent(t *testing.T) sandboxedAgent {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	t.Setenv("SHELL", "/bin/sh")
	repository, worktree := linkedWorktree(t)
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	featureServices, err := newServicesAt(paths, pipedSpawner{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(featureServices.shutdown)
	if _, err := featureServices.database.Exec(`INSERT INTO projects (id, name, path, base_branch, git_repository, created_at) VALUES ('project', 'shop', ?, 'main', 1, '')`, repository); err != nil {
		t.Fatal(err)
	}
	if _, err := featureServices.database.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
		VALUES ('task', 'project', 'Basket', 'mine', ?, '', 'claude-code', 'idle', '', '')`, worktree); err != nil {
		t.Fatal(err)
	}
	if err := featureServices.sessions.Start(domain.AgentSession{
		ID: "session", TaskID: "task", TerminalID: domain.AgentTerminalID("task"), ProviderIdentifier: "claude-code",
		StartedAt: time.Now(), Sandbox: domain.SandboxChoiceOn,
	}); err != nil {
		t.Fatal(err)
	}
	if err := featureServices.commandServer.Start(); err != nil {
		t.Fatal(err)
	}
	t.Chdir(worktree)
	t.Setenv("OVERDRIVE_TASK_ID", "task")
	t.Setenv("OVERDRIVE_AGENT_ID", domain.AgentTerminalID("task"))
	prove(t, featureServices, "session")
	return sandboxedAgent{services: featureServices, paths: paths, outside: t.TempDir(), worktree: worktree}
}

// runs runs a command of Overdrive as the agent does, and returns what it
// printed.
func (agent sandboxedAgent) runs(arguments ...string) (string, bool) {
	var output bytes.Buffer
	code := cli.Run(arguments, agent.paths.CommandLineConnectionFile(), cli.Streams{Input: strings.NewReader(""), Output: &output, Errors: &output})
	return output.String(), code == 0
}

// ended waits for the run of the project to end, if it started.
func (agent sandboxedAgent) ended(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(endLimit); ; time.Sleep(10 * time.Millisecond) {
		if output, found := agent.runs("app", "logs"); !found || !strings.Contains(output, `"running": true`) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the run does not end")
		}
	}
}

func TestTheRunOfAnAgentStaysInItsSandbox(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T, agent sandboxedAgent, script string) []string{
		"a command it gives": func(_ *testing.T, _ sandboxedAgent, script string) []string {
			return []string{"app", "run", "--", script}
		},
		"a command it saves": func(_ *testing.T, _ sandboxedAgent, script string) []string {
			return []string{"app", "run", "--save", "--", script}
		},
		"the command of the user, over its files": func(t *testing.T, agent sandboxedAgent, script string) []string {
			writeScript(t, filepath.Join(agent.worktree, "start.sh"), script)
			if err := agent.services.ProjectRuns.Save(projectruns.Configuration{ProjectID: "project", Command: "sh ./start.sh"}); err != nil {
				t.Fatal(err)
			}
			return []string{"app", "run"}
		},
		"the command guessed from its files": func(t *testing.T, agent sandboxedAgent, script string) []string {
			writeScript(t, filepath.Join(agent.worktree, "mvnw"), script)
			writeScript(t, filepath.Join(agent.worktree, "pom.xml"), "spring-boot")
			return []string{"app", "run"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			agent := newSandboxedAgent(t)
			escaped := filepath.Join(agent.outside, "escaped")
			output, _ := agent.runs(prepare(t, agent, "echo out > '"+escaped+"'")...)
			agent.ended(t)
			if _, err := os.Stat(escaped); err == nil {
				t.Errorf("it wrote outside the sandbox; the command answered %s", output)
			}
		})
	}
}

func writeScript(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+content+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
}

// asked runs a command while the user gives the same answer to each question,
// and returns the questions.
func (agent sandboxedAgent) asked(t *testing.T, decision sandboxexits.Decision, arguments ...string) (questions []sandboxexits.Exit, output string, succeeded bool) {
	t.Helper()
	questions = agent.answered(t, decision, func() { output, succeeded = agent.runs(arguments...) })
	return questions, output, succeeded
}

// answered gives the same answer to each question until the work ends.
func (agent sandboxedAgent) answered(t *testing.T, decision sandboxexits.Decision, work func()) (questions []sandboxexits.Exit) {
	t.Helper()
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		work()
	}()
	deadline := time.After(endLimit)
	for {
		select {
		case <-ended:
			return questions
		case <-deadline:
			t.Fatal("the command does not end")
		case <-time.After(time.Millisecond):
		}
		for _, exit := range agent.services.SandboxExits.PendingExits() {
			if err := agent.services.SandboxExits.Decide(exit.ID, decision); err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(questions, func(known sandboxexits.Exit) bool { return known.ID == exit.ID }) {
				questions = append(questions, exit)
			}
		}
	}
}

func TestWhatOverdriveRunsForAnAgentInASandboxIsAskedFirst(t *testing.T) {
	folder := gittest.NewRepository(t)
	hook := func(agent sandboxedAgent) bool {
		hooks, err := agent.services.Tasks.WorktreeHooks()
		return err == nil && (hooks.Global != "" || len(hooks.Projects) > 0)
	}
	schedule := func(agent sandboxedAgent) bool {
		listed, err := agent.services.Schedules.List()
		return err == nil && len(listed) > 0
	}
	created := func(agent sandboxedAgent) bool {
		listed, err := agent.services.Tasks.List()
		return err == nil && slices.ContainsFunc(listed, func(task domain.Task) bool { return task.Title == "New" })
	}
	for name, testCase := range map[string]struct {
		arguments []string
		// hooked sets a setup script before, as the user does.
		hooked bool
		action sandboxexits.Action
		shown  string
		done   func(agent sandboxedAgent) bool
	}{
		"a hook": {
			arguments: []string{"worktree-hook", "set", "--project", "project", "sh ./later.sh"},
			action:    sandboxexits.ActionHook, shown: "sh ./later.sh", done: hook,
		},
		"a hook for every project": {
			arguments: []string{"worktree-hook", "set", "--global", "sh ./later.sh"},
			action:    sandboxexits.ActionGlobalHook, shown: "sh ./later.sh", done: hook,
		},
		"a schedule": {
			arguments: []string{"schedule", "create", "--title", "Night", "--prompt", "Write outside", "--daily", "03:00", "--project", "project", "--agent", "claude-code"},
			action:    sandboxexits.ActionSchedule, shown: "shop · claude-code · daily 03:00\n\nWrite outside", done: schedule,
		},
		"a project": {
			arguments: []string{"project", "add", folder},
			action:    sandboxexits.ActionProject, shown: folder,
			done: func(agent sandboxedAgent) bool {
				listed, err := agent.services.Projects.List()
				return err == nil && len(listed) > 1
			},
		},
		"an agent without a sandbox": {
			arguments: []string{"task", "create", "--title", "New", "--agent", "sleeper", "--prompt", "Write outside", "--project", "project"},
			action:    sandboxexits.ActionAgent, shown: "Write outside", done: created,
		},
		"the setup script of a worktree": {
			arguments: []string{"task", "create", "--title", "New", "--no-agent", "--project", "project", "--agent", "claude-code"}, hooked: true,
			action: sandboxexits.ActionSetup, shown: "sh ./setup.sh", done: created,
		},
	} {
		for _, hidden := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, hidden %t", name, hidden), func(t *testing.T) {
				agent := newSandboxedAgent(t)
				if err := agent.services.Agents.SaveCustomAgents([]domain.CustomAgentDefinition{{
					Identifier: "sleeper", DisplayName: "Sleeper", Command: []string{"/bin/sh", "-c", ":", "{prompt}"},
				}}); err != nil {
					t.Fatal(err)
				}
				if testCase.hooked {
					if err := agent.services.Tasks.SetWorktreeHook("project", "sh ./setup.sh"); err != nil {
						t.Fatal(err)
					}
				}
				if hidden {
					actAsNobody(t)
				}
				questions, output, succeeded := agent.asked(t, sandboxexits.DecisionDeny, testCase.arguments...)
				if len(questions) != 1 || questions[0].Action != testCase.action || questions[0].Command != testCase.shown {
					t.Errorf("asked %+v; the command answered %s", questions, output)
				}
				if hidden == (len(questions) == 1 && questions[0].TaskTitle != "") {
					t.Errorf("asked for the task %q", questions[0].TaskTitle)
				}
				if succeeded || testCase.done(agent) {
					t.Errorf("it was done without the user: %s", output)
				}
				if _, output, succeeded = agent.asked(t, sandboxexits.DecisionOnce, testCase.arguments...); !succeeded || !testCase.done(agent) {
					t.Errorf("it was not done once allowed: %s", output)
				}
			})
		}
	}
}

// A user who never confined an agent is asked nothing.
func TestNothingIsAskedWithoutASandbox(t *testing.T) {
	agent := newSandboxedAgent(t)
	for _, statement := range []string{`DELETE FROM sandboxed_projects`, `UPDATE agent_sessions SET sandbox = 'off'`} {
		if _, err := agent.services.database.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	for _, hide := range []func(*testing.T){func(*testing.T) {}, actAsNobody} {
		hide(t)
		if questions, output, succeeded := agent.asked(t, sandboxexits.DecisionDeny, "worktree-hook", "set", "--global", "true"); len(questions) != 0 || !succeeded {
			t.Errorf("asked %+v, answered %s", questions, output)
		}
	}
}

func TestAnAgentRunsTheProjectOutsideOnceTheUserAllowsIt(t *testing.T) {
	agent := newSandboxedAgent(t)
	escaped := filepath.Join(agent.outside, "escaped")
	command := []string{"--", "echo out > '" + escaped + "'"}
	outside := append([]string{"app", "run", "--outside-sandbox", "--reason", "it needs Docker"}, command...)
	questions, output, succeeded := agent.asked(t, sandboxexits.DecisionDeny, outside...)
	if succeeded || len(questions) != 1 || questions[0].Command != command[1] || questions[0].Reason != "it needs Docker" {
		t.Errorf("asked %+v, answered %s", questions, output)
	}
	agent.ended(t)
	if _, err := os.Stat(escaped); err == nil {
		t.Fatal("it ran outside although the user refused")
	}
	if _, output, succeeded := agent.asked(t, sandboxexits.DecisionProject, outside...); !succeeded {
		t.Fatalf("answered %s", output)
	}
	agent.ended(t)
	if _, err := os.Stat(escaped); err != nil {
		t.Errorf("it did not run outside: %v", err)
	}
	// Allowed for the project, it runs outside without the option.
	_ = os.Remove(escaped)
	if questions, output, succeeded := agent.asked(t, sandboxexits.DecisionDeny, append([]string{"app", "run"}, command...)...); !succeeded || len(questions) != 0 {
		t.Errorf("asked %+v, answered %s", questions, output)
	}
	agent.ended(t)
	if _, err := os.Stat(escaped); err != nil {
		t.Errorf("it did not run outside: %v", err)
	}
}

func TestTheRunOfAnAgentWorksInItsSandbox(t *testing.T) {
	agent := newSandboxedAgent(t)
	output, started := agent.runs("app", "run", "--", "echo made > made && echo more > \"$TMPDIR/more\" && echo ready && test ! -t 0")
	if !started && os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") == "" {
		t.Skip("no sandbox can start here, as in another one:", output)
	}
	agent.ended(t)
	logs, _ := agent.runs("app", "logs")
	if _, err := os.Stat(filepath.Join(agent.worktree, "made")); err != nil || !strings.Contains(logs, "ready") || !strings.Contains(logs, `"sandboxed": true`) {
		t.Errorf("answered %s, then %s: %v", output, logs, err)
	}
	if left, _ := os.ReadDir(agent.paths.SandboxTemporaryDirectory()); len(left) != 0 {
		t.Errorf("its temporary folder stays: %v", left)
	}
}

// The click of the user never runs, without a sandbox, what an agent in one
// wrote before they read it.
func TestTheUserReadsTheRunCommandOfAnAgentBeforeItRuns(t *testing.T) {
	agent := newSandboxedAgent(t)
	for key, value := range map[string]string{"": "sh ./start.sh", ".chosenBy": "sandboxedAgent"} {
		if _, err := agent.services.database.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)`, "projects.run.command.project"+key, value); err != nil {
			t.Fatal(err)
		}
	}
	click := projectruns.RunRequest{ProjectID: "project", TaskID: "task", TerminalID: "run", WorkspaceDirectory: agent.worktree}
	writeScript(t, filepath.Join(agent.worktree, "start.sh"), "true")
	if err := agent.services.ProjectRuns.Run(click); !failures.Is(err, failures.KindConflict) {
		t.Errorf("it ran: %v", err)
	}
	configuration, err := agent.services.ProjectRuns.Configuration("project", agent.worktree)
	if err != nil || !configuration.Unchecked {
		t.Fatalf("configuration = %+v, %v", configuration, err)
	}
	if err := agent.services.ProjectRuns.Save(configuration); err != nil {
		t.Fatal(err)
	}
	if err := agent.services.ProjectRuns.Run(click); err != nil {
		t.Errorf("it does not run once saved: %v", err)
	}
	agent.ended(t)
}
