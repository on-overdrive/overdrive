package notifications

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// SubagentTracker counts the subagents the agents of each task run, from
// the hooks of Claude Code, and publishes the count of a task when it
// changes.
type SubagentTracker struct {
	publisher eventbus.Publisher
	stops     *subagentStops

	mutex sync.Mutex
	// working holds the subagents at work, by task, then by agent.
	working map[string]map[string]map[string]bool
	// anonymous counts, by task and agent, subagents started without an
	// identifier.
	anonymous map[string]map[string]int
}

// NewSubagentTracker returns a tracker publishing on the bus.
func NewSubagentTracker(publisher eventbus.Publisher) *SubagentTracker {
	return &SubagentTracker{
		publisher: publisher,
		stops:     newSubagentStops(),
		working:   map[string]map[string]map[string]bool{},
		anonymous: map[string]map[string]int{},
	}
}

// Subscribe forgets the subagents of a task whose agents stopped.
func (tracker *SubagentTracker) Subscribe(bus *eventbus.Bus) {
	bus.Subscribe(domain.EventTaskStatusChanged, func(event eventbus.Event) {
		change, ok := event.Payload.(domain.TaskStatusChangedEvent)
		if ok && (change.Status == domain.TaskStatusIdle || change.Status == domain.TaskStatusFailed) {
			tracker.forgetTask(change.TaskID)
		}
	})
	bus.Subscribe(domain.EventTaskRemoved, func(event eventbus.Event) {
		if removed, ok := event.Payload.(domain.TaskRemovedEvent); ok {
			tracker.forgetTask(removed.TaskID)
		}
	})
}

// Counts returns the number of subagents at work, by task, leaving out the
// tasks without any.
func (tracker *SubagentTracker) Counts() map[string]int {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	counts := map[string]int{}
	for taskID := range tracker.taskIDs() {
		if count := tracker.countOf(taskID); count > 0 {
			counts[taskID] = count
		}
	}
	return counts
}

// Observe counts a subagent starting or ending, and reports whether the
// report was about subagents. A new session or a finished turn of an agent
// ends the subagents it ran: one interrupted may never report its end.
func (tracker *SubagentTracker) Observe(report HookReport) bool {
	tracker.stops.observe(report)
	switch report.Event {
	case hookEventSubagentStarted:
		tracker.change(report.TaskID, func() {
			tracker.start(report.TaskID, report.AgentID, subagentIdentifierOf(report.Payload))
		})
		return true
	case hookEventSubagentFinished:
		tracker.change(report.TaskID, func() {
			tracker.finish(report.TaskID, report.AgentID, subagentIdentifierOf(report.Payload))
		})
		return true
	case hookEventSessionStarted, hookEventTurnCompleted:
		tracker.change(report.TaskID, func() {
			delete(tracker.working[report.TaskID], report.AgentID)
			delete(tracker.anonymous[report.TaskID], report.AgentID)
		})
	}
	return false
}

// Stop asks a subagent of the agent of a terminal to stop, which it does
// before its next action.
func (tracker *SubagentTracker) Stop(terminalID string, subagentID string) {
	tracker.stops.ask(terminalID, subagentID)
}

// StopsAction reports whether the action a report announces must not run, as
// the user stopped its subagent. Claude Code does not report the end of a
// subagent stopped this way, so it ends here.
func (tracker *SubagentTracker) StopsAction(report HookReport) bool {
	if !tracker.stops.deliver(report, time.Now()) {
		return false
	}
	tracker.change(report.TaskID, func() {
		delete(tracker.working[report.TaskID][report.AgentID], subagentIdentifierOf(report.Payload))
	})
	return true
}

func (tracker *SubagentTracker) forgetTask(taskID string) {
	tracker.change(taskID, func() {
		delete(tracker.working, taskID)
		delete(tracker.anonymous, taskID)
	})
}

// change applies an update and publishes the count of the task when it
// moved.
func (tracker *SubagentTracker) change(taskID string, update func()) {
	tracker.mutex.Lock()
	before := tracker.countOf(taskID)
	update()
	after := tracker.countOf(taskID)
	tracker.mutex.Unlock()
	if before != after && tracker.publisher != nil {
		tracker.publisher.Publish(domain.EventSubagentsChanged, domain.SubagentsChangedEvent{TaskID: taskID, Count: after})
	}
}

func (tracker *SubagentTracker) start(taskID string, agentID string, subagentID string) {
	if subagentID == "" {
		if tracker.anonymous[taskID] == nil {
			tracker.anonymous[taskID] = map[string]int{}
		}
		tracker.anonymous[taskID][agentID]++
		return
	}
	if tracker.working[taskID] == nil {
		tracker.working[taskID] = map[string]map[string]bool{}
	}
	if tracker.working[taskID][agentID] == nil {
		tracker.working[taskID][agentID] = map[string]bool{}
	}
	tracker.working[taskID][agentID][subagentID] = true
}

// finish ends a subagent; without an identifier, it ends one of the agent.
func (tracker *SubagentTracker) finish(taskID string, agentID string, subagentID string) {
	subagents := tracker.working[taskID][agentID]
	if subagentID != "" && subagents[subagentID] {
		delete(subagents, subagentID)
		return
	}
	if tracker.anonymous[taskID][agentID] > 0 {
		tracker.anonymous[taskID][agentID]--
		return
	}
	if subagentID == "" {
		for identifier := range subagents {
			delete(subagents, identifier)
			return
		}
	}
}

func (tracker *SubagentTracker) countOf(taskID string) int {
	count := 0
	for _, subagents := range tracker.working[taskID] {
		count += len(subagents)
	}
	for _, anonymous := range tracker.anonymous[taskID] {
		count += anonymous
	}
	return count
}

func (tracker *SubagentTracker) taskIDs() map[string]bool {
	taskIDs := map[string]bool{}
	for taskID := range tracker.working {
		taskIDs[taskID] = true
	}
	for taskID := range tracker.anonymous {
		taskIDs[taskID] = true
	}
	return taskIDs
}

// subagentIdentifierOf reads the identifier Claude Code gives a subagent in
// the payload of its hooks.
func subagentIdentifierOf(payload json.RawMessage) string {
	if len(payload) == 0 {
		return ""
	}
	var fields struct {
		AgentID string `json:"agent_id"`
	}
	if err := json.Unmarshal(payload, &fields); err != nil {
		return ""
	}
	return fields.AgentID
}
