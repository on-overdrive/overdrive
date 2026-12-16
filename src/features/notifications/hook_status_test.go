package notifications

import (
	"encoding/json"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestStatusOfHook(t *testing.T) {
	cases := []struct {
		name    string
		event   string
		payload string
		status  domain.TaskStatus
		known   bool
	}{
		{"tool", hookEventToolStarted, `{"tool_name":"Bash"}`, domain.TaskStatusRunning, true},
		{"question tool", hookEventToolStarted, `{"tool_name":"AskUserQuestion"}`, domain.TaskStatusWaitingForInput, true},
		{"question answered", hookEventToolFinished, `{"tool_name":"AskUserQuestion"}`, domain.TaskStatusRunning, true},
		{"permission", hookEventNeedsInput, `{"notification_type":"permission_prompt"}`, domain.TaskStatusWaitingForInput, true},
		{"idle reminder", hookEventNeedsInput, `{"notification_type":"idle_prompt"}`, domain.TaskStatusWaitingForInput, false},
		{"finished", hookEventTurnCompleted, `{"last_assistant_message":"Done."}`, domain.TaskStatusCompleted, true},
		{"ends with a question", hookEventTurnCompleted, `{"last_assistant_message":"Done.\n\n**Shall I push?**\n"}`, domain.TaskStatusWaitingForInput, true},
		{"question earlier", hookEventTurnCompleted, `{"last_assistant_message":"Why? Because."}`, domain.TaskStatusCompleted, true},
		{"codex question", hookEventTurnCompleted, `{"last-assistant-message":"Which one?"}`, domain.TaskStatusWaitingForInput, true},
		{"usage limit reached", hookEventTurnFailed, `{"error":"rate_limit","last_assistant_message":"You've hit your 5-hour limit"}`, domain.TaskStatusFailed, true},
		{"a subagent failed", hookEventTurnFailed, `{"error":"rate_limit","agent_id":"one"}`, domain.TaskStatusFailed, false},
		{"no payload", hookEventTurnCompleted, ``, domain.TaskStatusCompleted, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			status, known := statusOfHook(testCase.event, json.RawMessage(testCase.payload))
			if known != testCase.known || (known && status != testCase.status) {
				t.Fatalf("statusOfHook() = %q, %v", status, known)
			}
		})
	}
}
