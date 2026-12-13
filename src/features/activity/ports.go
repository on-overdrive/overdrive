package activity

import "time"

// ProjectLister gives the projects whose commits are counted.
type ProjectLister interface {
	// ProjectFolders maps the ID of each git project to its folder.
	ProjectFolders() map[string]string
}

// SessionCounter counts the sessions of the agents.
type SessionCounter interface {
	SessionCounts() ([]SessionCount, error)
}

// SessionCount is the number of sessions one source knows of a day.
type SessionCount struct {
	// Source tells apart the places sessions are counted from.
	Source string
	// Day is the local date, as 2006-01-02.
	Day   string
	Count int
}

// PullRequestReader reads the pull requests the user wrote on each connected
// forge, updated since a moment that depends on the forge.
type PullRequestReader interface {
	AuthoredPullRequests(since func(forge string) time.Time) []ForgeReading
}

// ForgeReading is what one forge answered.
type ForgeReading struct {
	// Forge names the forge, such as github:github.com.
	Forge        string
	PullRequests []PullRequest
	// Err is set when the forge could not be read whole.
	Err error
}

// PullRequest tells when a pull request was opened and merged.
type PullRequest struct {
	OpenedAt time.Time
	// MergedAt is zero for a pull request not merged.
	MergedAt time.Time
}
