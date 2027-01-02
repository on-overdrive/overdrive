package projectruns

import "github.com/overdrive-app/overdrive/src/domain"

// Settings keeps the run commands; the settings feature implements it.
type Settings interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// Projects tells where the repository of a project is.
type Projects interface {
	Directory(projectID string) (string, error)
	// Sandboxed tells whether an agent ever ran in a sandbox in the project.
	Sandboxed(projectID string) (bool, error)
}

// Interpreters gives the command running a script with an interpreter of
// the scripts feature.
type Interpreters interface {
	// Command writes the script to a file of the directory, or of Overdrive when
	// it is empty.
	Command(directory string, interpreter string, name string, content string) ([]string, error)
}

// Terminals starts the terminal of a run; the terminals feature implements
// it.
type Terminals interface {
	StartRun(terminal Terminal) error
	Write(terminalID string, data string) error
	// Close stops a terminal and forgets it; a missing one is not an error.
	Close(terminalID string) error
	// Output returns what a terminal printed lately, without waiting for more.
	Output(terminalID string) (Output, error)
}

// Publisher tells the application what happens to the runs.
type Publisher interface {
	// PublishScriptFailure tells that a run ended with an error.
	PublishScriptFailure(failure domain.ScriptFailedEvent)
	// PublishRunChange tells that an agent started or stopped a run.
	PublishRunChange(change domain.ProjectRunChangedEvent)
	// PublishRunAddresses tells where a run answers.
	PublishRunAddresses(addresses domain.ProjectRunAddressesEvent)
}
