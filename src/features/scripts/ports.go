package scripts

import "github.com/overdrive-app/overdrive/src/domain"

// TerminalStarter starts the terminal of a script; the terminals feature
// implements it.
type TerminalStarter interface {
	StartScript(terminal ScriptTerminal) error
}

// FailurePublisher tells the rest of the application that a script failed.
type FailurePublisher interface {
	PublishScriptFailure(failure domain.ScriptFailedEvent)
}
