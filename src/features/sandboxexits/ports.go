package sandboxexits

// Tasks finds the task of an agent.
type Tasks interface {
	Find(taskID string) (Task, error)
}

// Projects names the projects of the grants.
type Projects interface {
	Name(projectID string) (string, error)
}

// Agents shows that an agent waits for the user, then that it works again.
type Agents interface {
	SetWaiting(taskID string, terminalID string, waiting bool)
}

// GrantStore keeps the commands allowed for a project.
type GrantStore interface {
	HasGrant(projectID string, command string, directory string) (bool, error)
	AddGrant(grant Grant) error
}
