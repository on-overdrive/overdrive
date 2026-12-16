package notifications

import (
	"encoding/json"
	"sync"
	"time"
)

// stopDeliveryWindow is how long a stopped subagent is told so: it may ask for
// several actions at once, each with its own hook. Later, its agent may have
// given it new work.
const stopDeliveryWindow = 5 * time.Second

// subagentStopReason is what Claude Code records as the cause of the stop.
const subagentStopReason = "The user stopped this subagent."

// subagentStops holds the subagents the user asked to stop. Claude Code has no
// way to stop one from outside: the hook of its next action refuses it and
// ends the subagent, whose agent goes on.
type subagentStops struct {
	mutex sync.Mutex
	// asked holds when each stop was first delivered, zero before that.
	asked map[subagentKey]time.Time
}

type subagentKey struct{ terminalID, subagentID string }

func newSubagentStops() *subagentStops {
	return &subagentStops{asked: map[subagentKey]time.Time{}}
}

func (stops *subagentStops) ask(terminalID string, subagentID string) {
	stops.mutex.Lock()
	defer stops.mutex.Unlock()
	stops.asked[subagentKey{terminalID, subagentID}] = time.Time{}
}

// observe forgets the stop of a subagent that ended on its own, and those of
// an agent that starts again.
func (stops *subagentStops) observe(report HookReport) {
	stops.mutex.Lock()
	defer stops.mutex.Unlock()
	switch report.Event {
	case hookEventSubagentFinished:
		delete(stops.asked, subagentKey{report.AgentID, subagentIdentifierOf(report.Payload)})
	case hookEventSessionStarted:
		for key := range stops.asked {
			if key.terminalID == report.AgentID {
				delete(stops.asked, key)
			}
		}
	}
}

// deliver reports whether the action a subagent is about to take must stop it.
func (stops *subagentStops) deliver(report HookReport, now time.Time) bool {
	if report.Event != hookEventToolStarted {
		return false
	}
	key := subagentKey{report.AgentID, subagentIdentifierOf(report.Payload)}
	stops.mutex.Lock()
	defer stops.mutex.Unlock()
	deliveredAt, asked := stops.asked[key]
	if !asked || key.subagentID == "" {
		return false
	}
	if deliveredAt.IsZero() {
		stops.asked[key] = now
		return true
	}
	if now.Sub(deliveredAt) < stopDeliveryWindow {
		return true
	}
	delete(stops.asked, key)
	return false
}

// subagentStopOutput is what the hook of an action prints to refuse it and to
// end the subagent. Without the refusal, the action would still run.
func subagentStopOutput() json.RawMessage {
	output, _ := json.Marshal(map[string]any{
		"continue":   false,
		"stopReason": subagentStopReason,
		"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": subagentStopReason,
		},
	})
	return output
}
