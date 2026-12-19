package sshconnections

// Tasks finds the task of an agent.
type Tasks interface {
	Find(taskID string) (Task, error)
}

// Projects names the projects a grant applies to.
type Projects interface {
	Name(projectID string) (string, error)
}

// Secrets keeps the passwords the user saves, out of the database.
type Secrets interface {
	Get(name string) (string, bool, error)
	Set(name string, value string) error
	Delete(name string) error
}

// Terminals runs the interactive sessions the user opens.
type Terminals interface {
	StartSession(terminalID string, title string, command []string, environment map[string]string) error
}
