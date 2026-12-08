// Package notifications learns what each agent is doing, from its hooks or
// from its terminal output, and tells the user when an agent needs them:
// a question, a finished turn or a failure.
package notifications

import (
	"encoding/json"

	"github.com/overdrive-app/overdrive/src/domain"
)

// StatusSink receives the statuses the hooks and the detector infer; the
// tasks orchestrator implements it.
type StatusSink interface {
	SetAgentStatus(taskID string, agentID string, status domain.TaskStatus)
	RecordProviderSession(taskID string, agentID string, identifier string)
	AgentUsesHooks(taskID string, agentID string) bool
	IsDetectedAgent(terminalID string) bool
}

// UsageSink receives the status line reports of Claude Code.
type UsageSink interface {
	RecordStatusLine(taskID string, agentID string, payload json.RawMessage)
}

// SettingsStore keeps the notification preferences.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// HistoryStore keeps the notifications shown, for the bell of the interface.
type HistoryStore interface {
	Add(entry Entry) (Entry, error)
	List() ([]Entry, error)
	MarkRead(id string) error
	MarkAllRead() error
	MarkTaskRead(taskID string) (bool, error)
	Clear() error
	Unread() (int, error)
}
