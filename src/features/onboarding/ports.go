package onboarding

import "time"

// Projects adds and lists the projects of Overdrive.
type Projects interface {
	// Paths are the folders already registered.
	Paths() ([]string, error)
	// Add registers a folder and its main workspace; it returns the project
	// and the identifier of that workspace.
	Add(path string) (projectID string, mainTaskID string, err error)
}

// Sessions records sessions in the history of a workspace.
type Sessions interface {
	// Import records an ended session; imported is false when the workspace
	// already knew it.
	Import(taskID string, providerIdentifier string, providerSessionIdentifier string, startedAt time.Time, endedAt time.Time) (imported bool, err error)
}

// Settings remembers whether the user went through the welcome.
type Settings interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// Source reads the sessions one agent saved.
type Source func() ([]FoundSession, error)
