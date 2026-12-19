package teams

import (
	"strings"
	"testing"
)

func workingAgent(terminalID string, name string) WorkingAgent {
	return WorkingAgent{Recipient: Recipient{TaskID: "alone", TerminalID: terminalID}, Name: name}
}

// startWorking has the coordinator look at the folder of the task alone, as
// when one of its agents starts a turn.
func startWorking(coordinator *Coordinator) {
	coordinator.shared["alone"] = true
	coordinator.introduce()
}

func TestAgentsAtWorkInAFolderHearAboutEachOtherOnce(t *testing.T) {
	coordinator, agents := newTeam(t)
	agents.active = []WorkingAgent{workingAgent(":one", "Claude Code")}
	agents.requests[":one"] = SaidMessage{Text: "Add a dev\nchannel", Time: "1"}
	startWorking(coordinator)
	if len(agents.told) != 0 {
		t.Fatalf("an agent alone was told %v", agents.told)
	}

	agents.active = append(agents.active, workingAgent(":two", "Codex"))
	agents.requests[":two"] = SaidMessage{Text: "Turn an agent off", Time: "2"}
	startWorking(coordinator)
	startWorking(coordinator)
	first, second := agents.told["alone:one"], agents.told["alone:two"]
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("told = %v, want each once", agents.told)
	}
	for _, expected := range []string{"Codex", "“Turn an agent off”", "task send alone --terminal :two", "not from the user"} {
		if !strings.Contains(first[0], expected) {
			t.Errorf("the first agent was told %q, without %q", first[0], expected)
		}
	}
	if !strings.Contains(second[0], "“Add a dev channel”") {
		t.Errorf("the second agent was told %q", second[0])
	}
	if len(agents.introductions) != 2 || agents.introductions[0].TerminalID != ":one" || agents.introductions[0].NeighbourTerminalIDs[0] != ":two" {
		t.Errorf("introductions = %+v", agents.introductions)
	}

	// Only the neighbour of the agent asked something new hears about it.
	agents.requests[":one"] = SaidMessage{Text: "Now commit", Time: "3"}
	startWorking(coordinator)
	if len(agents.told["alone:one"]) != 1 || len(agents.told["alone:two"]) != 2 {
		t.Fatalf("told = %v, want the news for the second agent only", agents.told)
	}

	// A new conversation in the same terminal knows nothing.
	agents.active[0].SessionID = "new"
	startWorking(coordinator)
	if len(agents.told["alone:one"]) != 2 {
		t.Fatalf("the new conversation was told %v", agents.told["alone:one"])
	}
}

func TestABusyNeighbourHearsLaterUnlessTheWorkEnded(t *testing.T) {
	coordinator, agents := newTeam(t)
	agents.active = []WorkingAgent{workingAgent(":one", "Claude Code"), workingAgent(":two", "Codex")}
	agents.busy["alone:one"] = true
	startWorking(coordinator)
	if len(agents.told["alone:one"]) != 0 || len(agents.told["alone:two"]) != 1 {
		t.Fatalf("told = %v", agents.told)
	}
	agents.busy["alone:one"] = false
	coordinator.introduce()
	if len(agents.told["alone:one"]) != 1 || len(coordinator.shared) != 0 {
		t.Fatalf("told = %v, still shared %v", agents.told, coordinator.shared)
	}

	agents.requests[":two"] = SaidMessage{Text: "Something else", Time: "2"}
	agents.busy["alone:one"] = true
	startWorking(coordinator)
	agents.active, agents.busy["alone:one"] = agents.active[:1], false
	coordinator.introduce()
	if len(agents.told["alone:one"]) != 1 || len(coordinator.shared) != 0 {
		t.Fatalf("told = %v once the neighbour was done", agents.told)
	}
}

func TestAgentsOutsideGitOrOutOfReachAreLeftAlone(t *testing.T) {
	coordinator, agents := newTeam(t)
	agents.active = []WorkingAgent{workingAgent(":one", "Claude Code"), workingAgent(":two", "Codex")}
	// The task back has no branch, as the folder of a bot.
	coordinator.shared["back"] = true
	coordinator.shared["deleted"] = true
	coordinator.introduce()
	agents.unwritten = true
	startWorking(coordinator)
	if len(agents.told) != 0 || len(coordinator.shared) != 0 {
		t.Fatalf("told = %v, still shared %v", agents.told, coordinator.shared)
	}
}
