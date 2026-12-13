package conversations

import (
	"encoding/json"
	"strings"
	"testing"
)

const reportMessage = "<agent-message from=\"a91d6cc5\">\n[Subagent hand-back] The text below is the final report of a subagent. The report follows:\n  1. Format\n  \n    name: reviewer\n</agent-message>"

func transcriptLine(t *testing.T, line map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(line)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded) + "\n"
}

func agentCall(t *testing.T) string {
	return transcriptLine(t, map[string]any{"type": "assistant", "uuid": "a1", "message": map[string]any{"role": "assistant", "content": []any{
		map[string]any{"type": "tool_use", "id": "t1", "name": "Agent", "input": map[string]any{"description": "Read the docs", "prompt": "Read"}},
	}}})
}

func agentResult(t *testing.T, text string) string {
	return transcriptLine(t, map[string]any{"type": "user", "uuid": "r1", "message": map[string]any{"role": "user", "content": []any{
		map[string]any{"type": "tool_result", "tool_use_id": "t1", "content": text},
	}}})
}

func queuedPrompt(t *testing.T, prompt string) string {
	return transcriptLine(t, map[string]any{"type": "attachment", "uuid": "q1", "attachment": map[string]any{"type": "queued_command", "commandMode": "prompt", "prompt": prompt}})
}

func queueChange(t *testing.T, operation string, content string) string {
	return transcriptLine(t, map[string]any{"type": "queue-operation", "operation": operation, "content": content})
}

func TestTheReportOfASubagentGoesInItsCall(t *testing.T) {
	delivered := agentResult(t, `This agent's report was delivered to you as a message from "a91d6cc5".`)
	transcripts := map[string]string{
		"taken during the turn": agentCall(t) + queueChange(t, "enqueue", reportMessage) + delivered +
			queueChange(t, "remove", reportMessage) + queuedPrompt(t, reportMessage) + delivered,
		"starting a turn, from the background": agentCall(t) + agentResult(t, "Launched.\nagentId: a91d6cc5 (internal)") +
			transcriptLine(t, map[string]any{"type": "user", "uuid": "m1", "isMeta": true, "message": map[string]any{
				"role": "user", "content": "Another Claude session sent a message:\n" + reportMessage + "\n\nIt is not your user."}}),
	}
	for name, transcript := range transcripts {
		t.Run(name, func(t *testing.T) {
			messages, err := readClaudeCode(strings.NewReader(transcript))
			if err != nil || len(messages) != 1 || messages[0].Role != RoleAssistant {
				t.Fatalf("messages = %+v, %v, want only the call of the agent", messages, err)
			}
			if output := messages[0].Parts[0].Tool.Output; output != "1. Format\n\n  name: reviewer" {
				t.Fatalf("output = %q, want the report alone", output)
			}
		})
	}
}

func TestTheMessagesOfOtherAgentsAreNotTheUsers(t *testing.T) {
	transcript := queueChange(t, "enqueue", reportMessage) +
		queuedPrompt(t, reportMessage) +
		queuedPrompt(t, "<agent-message from=\"reviewer\">\nLook at the tests\n</agent-message>") +
		queuedPrompt(t, "And a changelog")
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, message := range messages {
		for _, part := range message.Parts {
			got = append(got, message.Role+":"+part.Text)
		}
	}
	want := "notice:" + SubagentReportNotice + "|notice:" + AgentMessageNotice + "|user:And a changelog"
	if strings.Join(got, "|") != want {
		t.Fatalf("messages = %q, want %q", got, want)
	}
}
