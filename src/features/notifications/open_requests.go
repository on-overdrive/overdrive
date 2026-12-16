package notifications

import (
	"encoding/json"
	"strings"
	"sync"
)

// backgroundTaskNotice opens the prompt Claude Code gives itself when a
// background task ends: nobody typed it, so a request may still be open.
const backgroundTaskNotice = "<task-notification"

// OpenRequestTracker knows which agents ask for a permission or an answer in
// their terminal, where an Enter would give it. The status of an agent does
// not tell: it also waits for the user after a turn that ends with a question,
// and one of its subagents may ask while it works.
type OpenRequestTracker struct {
	mutex sync.Mutex
	// open holds, by terminal, the subagents that ask; the agent itself has an
	// empty identifier.
	open map[string]map[string]bool
}

// NewOpenRequestTracker returns a tracker knowing no request.
func NewOpenRequestTracker() *OpenRequestTracker {
	return &OpenRequestTracker{open: map[string]map[string]bool{}}
}

// IsOpen reports whether the agent of a terminal, or one of its subagents,
// asks for something.
func (tracker *OpenRequestTracker) IsOpen(terminalID string) bool {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	return len(tracker.open[terminalID]) > 0
}

// AgentAsks reports whether the agent of a terminal itself, not one of its
// subagents, asks for something.
func (tracker *OpenRequestTracker) AgentAsks(terminalID string) bool {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	return tracker.open[terminalID][""]
}

// Observe follows the requests through the hook reports.
func (tracker *OpenRequestTracker) Observe(report HookReport) {
	var details struct {
		ToolName         string `json:"tool_name"`
		NotificationType string `json:"notification_type"`
		Prompt           string `json:"prompt"`
	}
	// A payload that cannot be read leaves the event alone to decide.
	_ = json.Unmarshal(report.Payload, &details)
	subagentID := subagentIdentifierOf(report.Payload)

	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	switch report.Event {
	case HookEventPermission, HookEventQuestion:
		tracker.ask(report.AgentID, subagentID)
	case hookEventNeedsInput:
		// A permission was reported on its own, with the subagent asking.
		if details.NotificationType != idleNotification && details.NotificationType != permissionNotification {
			tracker.ask(report.AgentID, subagentID)
		}
	case hookEventToolStarted:
		if questionTools[details.ToolName] {
			tracker.ask(report.AgentID, subagentID)
			return
		}
		tracker.settle(report.AgentID, subagentID)
	case hookEventToolFinished, hookEventTurnCompleted, hookEventTurnFailed, hookEventSubagentFinished:
		tracker.settle(report.AgentID, subagentID)
	case hookEventPromptSubmitted:
		if strings.HasPrefix(strings.TrimSpace(details.Prompt), backgroundTaskNotice) {
			return
		}
		// The user typed at the prompt: nothing covers it any more.
		delete(tracker.open, report.AgentID)
	}
}

// Settle forgets the request of a report, answered in the chat.
func (tracker *OpenRequestTracker) Settle(report HookReport) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	tracker.settle(report.AgentID, subagentIdentifierOf(report.Payload))
}

// ObserveOutput is not used: requests come from the hooks.
func (tracker *OpenRequestTracker) ObserveOutput(string, string, []byte) {}

// ObserveExit forgets the requests of an agent that ended.
func (tracker *OpenRequestTracker) ObserveExit(terminalID string, _ string, _ int) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	delete(tracker.open, terminalID)
}

func (tracker *OpenRequestTracker) ask(terminalID string, subagentID string) {
	if tracker.open[terminalID] == nil {
		tracker.open[terminalID] = map[string]bool{}
	}
	tracker.open[terminalID][subagentID] = true
}

func (tracker *OpenRequestTracker) settle(terminalID string, subagentID string) {
	delete(tracker.open[terminalID], subagentID)
	if len(tracker.open[terminalID]) == 0 {
		delete(tracker.open, terminalID)
	}
}
