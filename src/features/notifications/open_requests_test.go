package notifications

import (
	"encoding/json"
	"testing"
)

func TestOpenRequestTracker(t *testing.T) {
	type step struct{ event, payload string }
	cases := []struct {
		name  string
		steps []step
		open  bool
	}{
		{"nothing reported", nil, false},
		{"permission", []step{{HookEventPermission, `{"tool_name":"Bash"}`}}, true},
		{"permission, then the next tool", []step{{HookEventPermission, `{}`}, {hookEventToolStarted, `{"tool_name":"Read"}`}}, false},
		{"question tool", []step{{hookEventToolStarted, `{"tool_name":"AskUserQuestion"}`}}, true},
		{"question answered", []step{{hookEventToolStarted, `{"tool_name":"AskUserQuestion"}`}, {hookEventToolFinished, `{}`}}, false},
		{"a turn ending with a question", []step{{hookEventTurnCompleted, `{"last_assistant_message":"Shall I push?"}`}}, false},
		{"idle reminder", []step{{hookEventNeedsInput, `{"notification_type":"idle_prompt"}`}}, false},
		{"OpenCode permission", []step{{hookEventNeedsInput, ``}}, true},
		{"a subagent asks while the agent works", []step{{HookEventPermission, `{"agent_id":"one"}`}, {hookEventToolStarted, `{"tool_name":"Read"}`}, {hookEventTurnCompleted, `{}`}}, true},
		{"a subagent goes on", []step{{HookEventPermission, `{"agent_id":"one"}`}, {hookEventToolStarted, `{"agent_id":"one","tool_name":"Read"}`}}, false},
		{"a subagent ends", []step{{HookEventPermission, `{"agent_id":"one"}`}, {hookEventSubagentFinished, `{"agent_id":"one"}`}}, false},
		{"the user wrote", []step{{HookEventPermission, `{"agent_id":"one"}`}, {hookEventPromptSubmitted, `{"prompt":"go on"}`}}, false},
		{"a background task ended", []step{{HookEventPermission, `{"agent_id":"one"}`}, {hookEventPromptSubmitted, `{"prompt":"<task-notification>done"}`}}, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			tracker := NewOpenRequestTracker()
			for _, step := range testCase.steps {
				tracker.Observe(HookReport{TaskID: "task", AgentID: "terminal", Event: step.event, Payload: json.RawMessage(step.payload)})
			}
			if tracker.IsOpen("terminal") != testCase.open {
				t.Fatalf("IsOpen() = %v, want %v", !testCase.open, testCase.open)
			}
			tracker.ObserveExit("terminal", "task", 0)
			if tracker.IsOpen("terminal") {
				t.Fatal("the request outlived its agent")
			}
		})
	}
}
