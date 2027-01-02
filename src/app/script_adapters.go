package app

import (
	"context"
	"runtime"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projectruns"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/scripts"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// scriptTerminals starts the terminal of a script.
type scriptTerminals struct {
	manager *terminals.Manager
}

func (adapter scriptTerminals) StartScript(terminal scripts.ScriptTerminal) error {
	_, err := adapter.manager.Start(terminals.StartOptions{
		TerminalID:       terminal.TerminalID,
		TaskID:           terminal.TaskID,
		Role:             domain.TerminalRoleScript,
		Title:            terminal.Title,
		Command:          terminal.Command,
		WorkingDirectory: terminal.WorkingDirectory,
	})
	return err
}

// runTerminals starts the terminal running a project.
type runTerminals struct {
	manager *terminals.Manager
}

func (adapter runTerminals) StartRun(terminal projectruns.Terminal) error {
	_, err := adapter.manager.Start(terminals.StartOptions{
		TerminalID:       terminal.TerminalID,
		TaskID:           terminal.TaskID,
		Role:             domain.TerminalRoleScript,
		Title:            terminal.Title,
		Command:          terminal.Command,
		WorkingDirectory: terminal.WorkingDirectory,
		Environment:      terminal.Environment,
		Confinement:      terminal.Confinement,
	})
	return err
}

func (adapter runTerminals) Write(terminalID string, data string) error {
	return adapter.manager.Write(terminalID, data)
}

func (adapter runTerminals) Close(terminalID string) error {
	return adapter.manager.Close(terminalID)
}

func (adapter runTerminals) Output(terminalID string) (projectruns.Output, error) {
	output, err := assistantTerminals(adapter).Output(terminalID)
	return projectruns.Output(output), err
}

// scriptFailures publishes failed scripts on the bus, for the frontend and
// the notifications.
type scriptFailures struct {
	publisher eventbus.Publisher
}

func (adapter scriptFailures) PublishScriptFailure(failure domain.ScriptFailedEvent) {
	adapter.publisher.Publish(domain.EventScriptFailed, failure)
}

// runPublisher publishes what happens to the runs of the projects.
type runPublisher struct {
	scriptFailures
}

func (adapter runPublisher) PublishRunChange(change domain.ProjectRunChangedEvent) {
	adapter.publisher.Publish(domain.EventProjectRunChanged, change)
}

func (adapter runPublisher) PublishRunAddresses(addresses domain.ProjectRunAddressesEvent) {
	adapter.publisher.Publish(domain.EventProjectRunAddresses, addresses)
}

// runProjects tells the runs about the projects.
type runProjects struct {
	assistantProjects
	sessions *sessions.Repository
}

func (adapter runProjects) Sandboxed(projectID string) (bool, error) {
	return adapter.sessions.Sandboxed(projectID)
}

// commandLineApplication lets the agents run the project of their task.
type commandLineApplication struct {
	service *projectruns.Service
	broker  *sandboxexits.Broker
	sandbox checksSandbox
}

func (adapter commandLineApplication) Run(ctx context.Context, start cli.ApplicationStart) (cli.ApplicationRun, error) {
	sandbox, err := adapter.sandboxOf(ctx, start)
	if err != nil {
		return cli.ApplicationRun{}, err
	}
	state, err := projectruns.RunForAgent(adapter.service, projectruns.AgentRunRequest{
		ProjectID:          start.Task.ProjectID,
		TaskID:             start.Task.ID,
		WorkspaceDirectory: start.Task.WorktreePath,
		Command:            start.Command,
		CommandDirectory:   start.Directory,
		Replace:            start.Replace,
		Sandbox:            sandbox,
	})
	run := commandLineRun(state)
	if run.Sandboxed {
		run.Advice = runSandboxAdvice(runtime.GOOS)
	}
	return run, err
}

// sandboxOf returns the sandbox of the run an agent starts; nil when that agent
// runs free.
func (adapter commandLineApplication) sandboxOf(ctx context.Context, start cli.ApplicationStart) (*projectruns.Sandbox, error) {
	if !start.Caller.Confined {
		return nil, nil
	}
	confined, err := adapter.sandbox.confinement(start.Task.WorktreePath)
	if err != nil {
		return nil, err
	}
	request := func(command string, directory string) sandboxexits.Request {
		return sandboxexits.Request{
			TaskID: start.Caller.TaskID, TerminalID: start.Caller.AgentID, Command: command, Directory: directory, Reason: start.Reason,
		}
	}
	sandbox := &projectruns.Sandbox{
		Confinement: confined, TemporaryFolders: adapter.sandbox.paths.SandboxTemporaryDirectory(),
		Allowed: func(command string, directory string) (bool, error) {
			// What the user allowed to an agent is not for one that only names it.
			if !start.Caller.Proven {
				return false, nil
			}
			return adapter.broker.Allowed(request(command, directory))
		},
	}
	if start.Outside {
		sandbox.Leave = func(command string, directory string) (string, error) {
			return adapter.broker.Authorize(ctx, request(command, directory))
		}
	}
	return sandbox, nil
}

// runSandboxAdvice helps to tell what the sandbox blocks from what is broken,
// and names the way out.
func runSandboxAdvice(system string) string {
	if system == "windows" {
		return "The application runs in a sandbox, as you do: it writes only to the worktree, its git repository, the package " +
			"caches and a temporary folder. If that stops it, run it again with --outside-sandbox and a --reason: the user decides."
	}
	network := "It reaches local ports only: no other network, no Docker, and no window on the desktop."
	if system == "linux" {
		network = "It reaches the network, but neither Docker nor the desktop, where it opens no window."
	}
	return "The application runs in a sandbox, as your commands do. " + network + " It writes only to the worktree, its git repository, " +
		"the package caches and a temporary folder, and reads no credentials. If that stops it, run it again with --outside-sandbox " +
		"and a --reason: the user decides."
}

func (adapter commandLineApplication) Logs(taskID string, lineCount int) (cli.ApplicationRun, error) {
	state, err := projectruns.Logs(adapter.service, taskID, lineCount)
	run := commandLineRun(state)
	if run.Sandboxed && !run.Running && state.ExitCode != 0 {
		run.Advice = runSandboxAdvice(runtime.GOOS)
	}
	return run, err
}

func (adapter commandLineApplication) Stop(taskID string) error {
	return projectruns.StopForAgent(adapter.service, taskID)
}

func commandLineRun(state projectruns.RunState) cli.ApplicationRun {
	run := cli.ApplicationRun{Command: state.Command, Running: state.Running, Configured: state.Configured, Sandboxed: state.Sandboxed, Lines: state.Lines}
	if !state.Running {
		run.ExitCode = &state.ExitCode
	}
	return run
}
