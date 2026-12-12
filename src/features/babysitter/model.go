// Package babysitter keeps the pull request of a task going while nobody
// watches it: every few minutes it rebases the branch onto its base when it
// can do so cleanly, and asks the agent of the task to resolve the conflicts,
// fix the failing checks and answer the review feedback, such as that of an
// automated reviewer. It works with GitHub, GitLab and Gitea.
package babysitter

import (
	"slices"
	"time"
)

const (
	defaultIntervalMinutes = 5
	minimumIntervalMinutes = 1
	maximumIntervalMinutes = 120
	// historyLength is how many entries a watch keeps.
	historyLength = 20
)

// Settings tell how often each pull request is checked.
type Settings struct {
	IntervalMinutes int `json:"intervalMinutes"`
}

// Kinds of entries of the history of a watch.
const (
	EntryInfo    = "info"
	EntryAction  = "action"
	EntryProblem = "problem"
)

// Entry is something the babysitter did or ran into.
type Entry struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Message string    `json:"message"`
}

// Status is where the babysitting of a task stands, as the frontend shows it.
type Status struct {
	TaskID string `json:"taskId"`
	// CheckedAt is the latest check, zero before the first one.
	CheckedAt time.Time `json:"checkedAt"`
	// State says in a few words where the pull request stands.
	State string `json:"state"`
	// Waiting tells that an instruction waits for the agent to be free.
	Waiting  bool    `json:"waiting"`
	Checking bool    `json:"checking"`
	Entries  []Entry `json:"entries"`
}

// watch is the babysitting of one task, kept between launches.
type watch struct {
	TaskID    string    `json:"taskId"`
	CheckedAt time.Time `json:"checkedAt"`
	State     string    `json:"state"`
	// Primed tells that the feedback there before the babysitting started
	// was sorted: what the latest commit then came after was answered.
	Primed bool `json:"primed"`
	// HandledFeedback are the feedback entries already given to the agent.
	HandledFeedback []string `json:"handledFeedback"`
	// HandledChecks names the commit and failing checks the agent was told
	// of, HandledConflict the commit and base it was asked to rebase.
	HandledChecks   string `json:"handledChecks"`
	HandledConflict string `json:"handledConflict"`
	// PendingPrompt waits for the agent to be free.
	PendingPrompt string `json:"pendingPrompt"`
	// PendingSummary says what the pending prompt asks, for the history.
	PendingSummary string    `json:"pendingSummary"`
	PromptedAt     time.Time `json:"promptedAt"`
	Entries        []Entry   `json:"entries"`
}

func (current *watch) record(at time.Time, kind string, message string) {
	current.Entries = append(current.Entries, Entry{At: at, Kind: kind, Message: message})
	if excess := len(current.Entries) - historyLength; excess > 0 {
		current.Entries = current.Entries[excess:]
	}
}

func (current *watch) handled(feedbackID string) bool {
	return slices.Contains(current.HandledFeedback, feedbackID)
}

func (current watch) status(checking bool) Status {
	entries := append([]Entry{}, current.Entries...)
	return Status{
		TaskID:    current.TaskID,
		CheckedAt: current.CheckedAt,
		State:     current.State,
		Waiting:   current.PendingPrompt != "",
		Checking:  checking,
		Entries:   entries,
	}
}
