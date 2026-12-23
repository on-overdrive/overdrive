package workflows

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

var (
	taskOwn  = AgentChoice{ProviderIdentifier: "claude-code", Model: "sonnet"}
	reviewer = AgentChoice{ProviderIdentifier: "codex", Effort: "high"}
)

// checkedBy is staged with an agent of its own for the stage “Check”.
func checkedBy(t *testing.T, choice AgentChoice) (*Service, *toldAgents) {
	t.Helper()
	service, agents := returned(t)
	workflows, _ := service.List()
	workflow := workflows[0]
	workflow.Stages[1].Agent = choice
	if _, err := service.Save(workflow); err != nil {
		t.Fatal(err)
	}
	return service, agents
}

func endTurn(service *Service, agents *toldAgents) {
	agents.busy = false
	ObserveAgentStatus(service, domain.AgentStatusChangedEvent{
		TaskID: "task", TerminalID: domain.AgentTerminalID("task"), Status: domain.TaskStatusCompleted,
	})
}

func finish(t *testing.T, service *Service, stage string, next string) domain.WorkflowStanding {
	t.Helper()
	standing, err := Finish(service, "task", stage, next)
	if err != nil {
		t.Fatal(err)
	}
	return standing
}

func TestTheAgentOfAStageTakesOverOnceTheTurnEnds(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	standing := finish(t, service, "Build", "Check")
	if standing.Stage.Instruction != "" || !strings.Contains(standing.Advice, "End your turn now") {
		t.Fatalf("standing = %+v, want the agent to leave the work", standing)
	}
	if len(agents.switched) != 0 {
		t.Fatal("the agent was stopped in the middle of its turn")
	}
	endTurn(service, agents)
	if !slices.Equal(agents.switched, []AgentChoice{reviewer}) || !strings.Contains(agents.told[0].Message, "Run the tests.") {
		t.Fatalf("switched = %+v, told = %+v", agents.switched, agents.told)
	}
	endTurn(service, agents)
	if len(agents.switched) != 1 {
		t.Fatal("the agent took over twice")
	}

	// The next stage has no agent of its own: that of the task comes back.
	agents.busy = true
	finish(t, service, "Check", "Build")
	endTurn(service, agents)
	if agents.switched[1] != taskOwn {
		t.Fatalf("switched to %+v, want %+v", agents.switched[1], taskOwn)
	}
}

func TestAStageKeepsWhatItDoesNotChoose(t *testing.T) {
	service, agents := checkedBy(t, AgentChoice{ProviderIdentifier: "claude-code", Effort: "max"})
	finish(t, service, "Build", "Check")
	if want := (AgentChoice{ProviderIdentifier: "claude-code", Model: "sonnet", Effort: "max"}); !slices.Equal(agents.switched, []AgentChoice{want}) {
		t.Fatalf("switched = %+v, want %+v", agents.switched, want)
	}
	// The agent already runs so: it is only told.
	if err := service.Instruct(Instruction{TaskID: "task", Message: "Go on"}); err != nil {
		t.Fatal(err)
	}
	if len(agents.switched) != 1 || len(agents.told) != 2 {
		t.Fatalf("switched = %+v, told = %+v", agents.switched, agents.told)
	}
}

func TestATaskMovedMeanwhileKeepsItsAgent(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	finish(t, service, "Build", "Check")
	workflows, _ := service.List()
	if err := service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "review"}); err != nil {
		t.Fatal(err)
	}
	endTurn(service, agents)
	if len(agents.switched) != 0 {
		t.Fatalf("switched = %+v in a stage of the user", agents.switched)
	}
}

func TestAPausedAgentDoesNotTakeOver(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	finish(t, service, "Build", "Check")
	agents.paused = errors.New("paused")
	endTurn(service, agents)
	if len(agents.switched) != 0 {
		t.Fatal("an agent started while automatic work is paused")
	}
	// What the user sends themselves starts it.
	if err := service.Instruct(Instruction{TaskID: "task", Message: "Check it"}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(agents.switched, []AgentChoice{reviewer}) {
		t.Fatalf("switched = %+v", agents.switched)
	}
}

func TestMessagesWaitTogetherForTheAgentOfTheStage(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	finish(t, service, "Build", "Check")
	if err := service.Instruct(Instruction{TaskID: "task", Message: "Look at the cart"}); err != nil {
		t.Fatal(err)
	}
	endTurn(service, agents)
	if len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "Run the tests.") || !strings.Contains(agents.told[0].Message, "Look at the cart") {
		t.Fatalf("told = %+v", agents.told)
	}
}

func TestChangesGoBackToTheAgentOfTheirStage(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	finish(t, service, "Build", "Check")
	finish(t, service, "Check", "Review")
	if len(agents.switched) != 1 {
		t.Fatalf("switched = %+v, want the last agent kept for the user", agents.switched)
	}
	agents.busy = true
	standing, err := Move(service, "task", "Build", true)
	if err != nil || !strings.Contains(standing.Advice, "End your turn now") {
		t.Fatalf("standing = %+v, %v", standing, err)
	}
	endTurn(service, agents)
	if len(agents.switched) != 2 || agents.switched[1] != taskOwn || !strings.Contains(agents.told[len(agents.told)-1].Message, "asked for changes") {
		t.Fatalf("switched = %+v, told = %+v", agents.switched, agents.told)
	}
}

func TestAMessageTakesItsTaskToAStage(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	if err := service.Instruct(Instruction{TaskID: "task", Message: "Fix it", StageID: "gone"}); err == nil {
		t.Fatal("sent to a stage that does not exist")
	}
	if err := service.Instruct(Instruction{TaskID: "task", Message: "Fix it", StageID: "check"}); err != nil {
		t.Fatal(err)
	}
	if stageOf(t, service) != "Check" || !slices.Equal(agents.switched, []AgentChoice{reviewer}) || agents.told[0].Message != "Fix it" {
		t.Fatalf("stage %q, switched = %+v, told = %+v", stageOf(t, service), agents.switched, agents.told)
	}
}

func TestATaskStartedForAStageDoesNotKeepItsModel(t *testing.T) {
	service, agents := checkedBy(t, AgentChoice{ProviderIdentifier: "claude-code", Effort: "max"})
	if err := service.StartedAs("task", AgentChoice{ProviderIdentifier: "claude-code", Model: "sonnet", Mode: "plan"}); err != nil {
		t.Fatal(err)
	}
	finish(t, service, "Build", "Check")
	if want := (AgentChoice{ProviderIdentifier: "claude-code", Effort: "max"}); agents.switched[0] != want {
		t.Fatalf("switched to %+v, want %+v", agents.switched[0], want)
	}
}
