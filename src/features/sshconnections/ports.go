package sshconnections

// Tasks finds the task of an agent.
type Tasks interface {
	Find(taskID string) (Task, error)
}

// Projects names the projects a grant applies to.
type Projects interface {
	Name(projectID string) (string, error)
}

// Terminals runs the interactive sessions the user opens.
type Terminals interface {
	StartSession(terminalID string, title string, command []string) error
}
