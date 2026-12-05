package projectruns

// Settings keeps the run commands; the settings feature implements it.
type Settings interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// Projects tells where the repository of a project is.
type Projects interface {
	Directory(projectID string) (string, error)
}

// Interpreters gives the command running a script with an interpreter of
// the scripts feature.
type Interpreters interface {
	Command(interpreter string, name string, content string) ([]string, error)
}

// Terminals starts the terminal of a run; the terminals feature implements
// it.
type Terminals interface {
	StartRun(terminal Terminal) error
}
