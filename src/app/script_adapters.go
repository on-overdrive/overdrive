package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projectruns"
	"github.com/overdrive-app/overdrive/src/features/scripts"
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

// commandLineApplication lets the agents run the project of their task.
type commandLineApplication struct {
	service *projectruns.Service
}

func (adapter commandLineApplication) Run(task domain.Task, command string, directory string, replace bool) (cli.ApplicationRun, error) {
	state, err := projectruns.RunForAgent(adapter.service, projectruns.AgentRunRequest{
		ProjectID:          task.ProjectID,
		TaskID:             task.ID,
		WorkspaceDirectory: task.WorktreePath,
		Command:            command,
		CommandDirectory:   directory,
		Replace:            replace,
	})
	return commandLineRun(state), err
}

func (adapter commandLineApplication) Logs(taskID string, lineCount int) (cli.ApplicationRun, error) {
	state, err := projectruns.Logs(adapter.service, taskID, lineCount)
	return commandLineRun(state), err
}

func (adapter commandLineApplication) Stop(taskID string) error {
	return projectruns.StopForAgent(adapter.service, taskID)
}

func commandLineRun(state projectruns.RunState) cli.ApplicationRun {
	run := cli.ApplicationRun{Command: state.Command, Running: state.Running, Configured: state.Configured, Lines: state.Lines}
	if !state.Running {
		run.ExitCode = &state.ExitCode
	}
	return run
}
