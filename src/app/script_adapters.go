package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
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

// scriptFailures publishes failed scripts on the bus, for the frontend and
// the notifications.
type scriptFailures struct {
	publisher eventbus.Publisher
}

func (adapter scriptFailures) PublishScriptFailure(failure domain.ScriptFailedEvent) {
	adapter.publisher.Publish(domain.EventScriptFailed, failure)
}
