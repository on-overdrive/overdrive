package notifications

import (
	"encoding/json"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// idleNotification is the reminder Claude Code sends a while after a turn
// ends, which asks nothing new.
const idleNotification = "idle_prompt"

// permissionNotification tells that Claude Code asks for a permission, which
// its permission hook reports too.
const permissionNotification = "permission_prompt"

// questionTools are the tools of Claude Code that wait for the user.
var questionTools = map[string]bool{"AskUserQuestion": true, "ExitPlanMode": true}

// questionMarks end a question in the languages of the application.
var questionMarks = []string{"?", "？", "؟"}

// hookPayload is what the payload of a hook tells about the status: Claude
// Code names its fields with underscores, Codex with hyphens.
type hookPayload struct {
	ToolName             string `json:"tool_name"`
	NotificationType     string `json:"notification_type"`
	LastAssistantMessage string `json:"last_assistant_message"`
	CodexLastMessage     string `json:"last-assistant-message"`
}

// statusOfHook turns a hook event into a status; false when it changes
// nothing.
func statusOfHook(event string, payload json.RawMessage) (domain.TaskStatus, bool) {
	var details hookPayload
	// A payload that cannot be read leaves the event alone to decide.
	_ = json.Unmarshal(payload, &details)
	switch event {
	case hookEventPromptSubmitted, hookEventToolFinished:
		return domain.TaskStatusRunning, true
	case hookEventToolStarted:
		if questionTools[details.ToolName] {
			return domain.TaskStatusWaitingForInput, true
		}
		return domain.TaskStatusRunning, true
	case HookEventPermission:
		return domain.TaskStatusWaitingForInput, true
	case hookEventNeedsInput:
		return domain.TaskStatusWaitingForInput, details.NotificationType != idleNotification
	case hookEventTurnCompleted:
		if endsWithQuestion(details.LastAssistantMessage) || endsWithQuestion(details.CodexLastMessage) {
			return domain.TaskStatusWaitingForInput, true
		}
		return domain.TaskStatusCompleted, true
	case hookEventTurnFailed:
		// The agent goes on when only one of its subagents failed.
		return domain.TaskStatusFailed, subagentIdentifierOf(payload) == ""
	default:
		return "", false
	}
}

// endsWithQuestion reports whether the last line of a reply asks something.
func endsWithQuestion(reply string) bool {
	reply = strings.TrimRight(reply, " \t\r\n*_\"')»”")
	for _, mark := range questionMarks {
		if strings.HasSuffix(reply, mark) {
			return true
		}
	}
	return false
}
