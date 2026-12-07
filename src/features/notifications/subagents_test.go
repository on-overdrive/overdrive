package notifications

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

func TestSubagentTrackerCountsTheSubagentsAtWork(t *testing.T) {
	bus := eventbus.New()
	published := []int{}
	bus.Subscribe(domain.EventSubagentsChanged, func(event eventbus.Event) {
		published = append(published, event.Payload.(domain.SubagentsChangedEvent).Count)
	})
	tracker := NewSubagentTracker(bus)
	report := func(agentID string, event string, subagentID string) bool {
		payload, _ := json.Marshal(map[string]string{"agent_id": subagentID})
		return tracker.Observe(HookReport{TaskID: "task", AgentID: agentID, Event: event, Payload: payload})
	}
	if !report("main", hookEventSubagentStarted, "first") {
		t.Fatal("a subagent report was not taken")
	}
	report("main", hookEventSubagentStarted, "second")
	report("other", hookEventSubagentStarted, "")
	report("main", hookEventSubagentStarted, "second")
	if counts := tracker.Counts(); !reflect.DeepEqual(counts, map[string]int{"task": 3}) {
		t.Fatalf("Counts() = %v, want 3 for the task", counts)
	}
	report("main", hookEventSubagentFinished, "first")
	report("other", hookEventSubagentFinished, "unknown")
	if report("main", hookEventTurnCompleted, "") {
		t.Fatal("a finished turn must still change the status")
	}
	if counts := tracker.Counts(); len(counts) != 0 {
		t.Fatalf("Counts() = %v once every subagent ended, want none", counts)
	}
	if want := []int{1, 2, 3, 2, 1, 0}; !reflect.DeepEqual(published, want) {
		t.Errorf("published %v, want %v", published, want)
	}
}
