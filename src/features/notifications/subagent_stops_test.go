package notifications

import (
	"encoding/json"
	"testing"
	"time"
)

func TestAStoppedSubagentIsToldSoAtItsNextAction(t *testing.T) {
	listener, err := NewHookListener(&recordingSink{})
	if err != nil {
		t.Fatal(err)
	}
	tracker := NewSubagentTracker(nil)
	listener.SetSubagentTracker(tracker)
	if err := listener.Start(); err != nil {
		t.Fatal(err)
	}
	defer listener.Stop()
	for name, value := range listener.Environment("task", "task:agent") {
		t.Setenv(name, value)
	}
	send := func(event string, payload string) json.RawMessage {
		output, err := SendHookReport(event, json.RawMessage(payload))
		if err != nil {
			t.Fatal(err)
		}
		return output
	}
	send(hookEventSubagentStarted, `{"agent_id":"one"}`)
	send(hookEventSubagentStarted, `{"agent_id":"two"}`)
	if err := NewService(nil, tracker).StopSubagent("task", "task:agent", "one"); err != nil {
		t.Fatal(err)
	}

	for _, payload := range []string{`{"tool_name":"Bash"}`, `{"tool_name":"Bash","agent_id":"two"}`} {
		if output := send(hookEventToolStarted, payload); output != nil {
			t.Fatalf("%s was stopped: %s", payload, output)
		}
	}
	var told struct {
		Continue bool `json:"continue"`
		Output   struct {
			Decision string `json:"permissionDecision"`
		} `json:"hookSpecificOutput"`
	}
	told.Continue = true
	if err := json.Unmarshal(send(hookEventToolStarted, `{"tool_name":"Bash","agent_id":"one"}`), &told); err != nil {
		t.Fatal(err)
	}
	if told.Continue || told.Output.Decision != "deny" {
		t.Fatalf("the subagent was told %+v, want its action refused and its end", told)
	}
	// Claude Code does not report the end of a subagent stopped this way.
	if counts := tracker.Counts(); counts["task"] != 1 {
		t.Fatalf("Counts() = %v, want the other subagent alone", counts)
	}
}

func TestAStopLastsNoLongerThanItsSubagent(t *testing.T) {
	now := time.Now()
	action := HookReport{AgentID: "terminal", Event: hookEventToolStarted, Payload: json.RawMessage(`{"agent_id":"one"}`)}

	stops := newSubagentStops()
	stops.ask("terminal", "one")
	if !stops.deliver(action, now) || !stops.deliver(action, now.Add(time.Second)) {
		t.Fatal("actions asked together must all be refused")
	}
	if stops.deliver(action, now.Add(time.Minute)) {
		t.Fatal("a subagent given new work was stopped again")
	}

	stops.ask("terminal", "one")
	stops.observe(HookReport{AgentID: "terminal", Event: hookEventSubagentFinished, Payload: action.Payload})
	if stops.deliver(action, now) {
		t.Fatal("the stop outlived the subagent")
	}
	stops.ask("terminal", "one")
	stops.observe(HookReport{AgentID: "terminal", Event: hookEventSessionStarted})
	if stops.deliver(action, now) {
		t.Fatal("the stop outlived the session")
	}
}
