// Package onboarding welcomes a new user: it finds the folders where Claude
// Code, Codex and OpenCode already ran, offers them as projects, imports
// their sessions so they can be resumed, and remembers when it is done.
package onboarding

import "time"

// Agents whose sessions are found, by the identifier of their provider.
const (
	ClaudeCode = "claude-code"
	Codex      = "codex"
	OpenCode   = "opencode"
)

// FoundSession is a session an agent saved on this computer.
type FoundSession struct {
	ProviderIdentifier string
	Identifier         string
	// Directory is where the agent ran.
	Directory string
	StartedAt time.Time
	UpdatedAt time.Time
}

// Candidate is a folder where agents ran, which can become a project.
type Candidate struct {
	Path          string `json:"path"`
	Name          string `json:"name"`
	GitRepository bool   `json:"gitRepository"`
	// Agents are the providers that ran there, the most used first.
	Agents []string `json:"agents"`
	// Sessions counts the sessions found there; Resumable those that ran at
	// the root of the folder, which the import brings along.
	Sessions  int `json:"sessions"`
	Resumable int `json:"resumable"`
	// LastActiveAt is when an agent last ran there, in Unix milliseconds.
	LastActiveAt int64 `json:"lastActiveAt"`
}

// ImportRequest adds a candidate as a project.
type ImportRequest struct {
	Path string `json:"path"`
	// WithSessions brings its sessions into the history of its main
	// workspace, where they can be resumed.
	WithSessions bool `json:"withSessions"`
}

// ImportResult is the project added and how many sessions came with it.
type ImportResult struct {
	ProjectID string `json:"projectId"`
	Sessions  int    `json:"sessions"`
}
