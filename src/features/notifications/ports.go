// Package notifications learns what each agent is doing, from its hooks or
// from its terminal output, and tells the user when an agent needs them:
// a question, a finished turn or a failure.
package notifications

import (
	"context"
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
	// RecordAgentMode receives the permission mode an agent reports.
	RecordAgentMode(taskID string, agentID string, mode string)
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

// RequestDesk holds a question or a permission request of an agent until the
// user answers it in the chat. It returns the output for the agent's hook,
// or false when the user answers in the terminal instead.
type RequestDesk interface {
	Ask(ctx context.Context, taskID string, agentID string, event string, payload json.RawMessage) (json.RawMessage, bool)
}
