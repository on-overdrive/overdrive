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
	SetStatus(taskID string, status domain.TaskStatus)
	RecordProviderSession(taskID string, identifier string)
	TaskUsesHooks(taskID string) bool
}

// UsageSink receives the status line reports of Claude Code.
type UsageSink interface {
	RecordStatusLine(taskID string, payload json.RawMessage)
}

// SettingsStore keeps the notification preferences.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}
