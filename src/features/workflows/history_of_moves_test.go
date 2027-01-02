package workflows

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func linesOf(t *testing.T, service *Service) []string {
	t.Helper()
	moves, err := service.Moves("task")
	must(t, err)
	lines := []string{}
	for _, move := range moves {
		lines = append(lines, fmt.Sprintf("%s>%s %s %s", move.FromStage, move.ToStage, move.MovedBy, move.Checks))
	}
	return lines
}

func TestEveryMoveIsKept(t *testing.T) {
	service, _ := returned(t)
	finish(t, service, "Build", "Check")
	must(t, ObservePullRequest(service, "task", ""))
	_, err := Move(service, "task", "Build", "", false)
	must(t, err)
	must(t, ObservePullRequest(service, "task", "open"))
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Fix it", StageID: "build"}))
	want := []string{">Build user ", "Build>Check agent ", "Check>Build user ", "Build>Check pullRequest ", "Check>Build user "}
	if lines := linesOf(t, service); !slices.Equal(lines, want) {
		t.Fatalf("history = %q, want %q", lines, want)
	}
}

func TestATaskThatComesBackTooOftenGoesToTheUser(t *testing.T) {
	service, agents := returned(t)
	changed(t, service, func(stages map[string]*Stage) { stages["build"].MaximumRounds = 2 })
	round := func() {
		t.Helper()
		finish(t, service, "Build", "Check")
		finish(t, service, "Check", "Build")
	}
	round()
	if standing, _ := Standing(service, "task"); standing.Stage.ForUser {
		t.Fatal("stopped before its limit")
	}
	round()
	standing, err := Standing(service, "task")
	if err != nil || standing.Stage.Name != "Build" || !standing.Stage.ForUser {
		t.Fatalf("standing = %+v, %v, want the task for the user", standing, err)
	}
	for _, stage := range []string{"Check", "Build"} {
		if _, err := Move(service, "task", stage, "why", true); err == nil && stage == "Check" {
			t.Fatal("the agent took a stopped task back")
		}
	}
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "What blocks?"}))
	if message := agents.told[len(agents.told)-1].Message; message != "What blocks?" {
		t.Fatalf("told %q, want no way back", message)
	}

	// Giving it back starts the rounds again.
	workflows, _ := service.List()
	must(t, service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "build"}))
	round()
	if standing, _ := Standing(service, "task"); standing.Stage.ForUser {
		t.Fatal("the rounds did not start again")
	}
}

func actsOf(t *testing.T, service *Service) []Act {
	t.Helper()
	moves, err := service.Moves("task")
	must(t, err)
	acts := []Act{}
	for _, move := range moves {
		acts = append(acts, move.Act)
	}
	return acts
}

func TestTheHistoryTellsWhatTheUserDidInAStage(t *testing.T) {
	service, agents := returned(t)
	workflows, _ := service.List()
	build := Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "build"}
	taken := build
	taken.Owner = OwnerHuman
	// The second time changes nothing, and adds nothing.
	for _, placement := range []Placement{taken, taken, build} {
		must(t, service.Place(placement))
	}
	agents.refused = errors.New("it asks for a permission")
	_, err := Move(service, "task", "Check", "", false)
	must(t, err)
	if err := service.Resume("task"); err == nil {
		t.Fatal("resumed an agent that cannot be told")
	}
	agents.refused = nil
	must(t, service.Resume("task"))
	want := []Act{"", ActTaken, ActGivenBack, "", ActResumed}
	if acts := actsOf(t, service); !slices.Equal(acts, want) {
		t.Fatalf("acts = %q, want %q", acts, want)
	}
}

func TestResumingAnAgentLeavesItsRoundsCounted(t *testing.T) {
	stage := Stage{ID: "build", Owner: OwnerAgent, MaximumRounds: 2}
	history := []TaskMove{
		{FromStageID: "check", ToStageID: "build", MovedBy: MoverAgent},
		{FromStageID: "check", ToStageID: "build", MovedBy: MoverAgent},
		{FromStageID: "build", ToStageID: "build", MovedBy: MoverUser, Act: ActResumed},
	}
	if rounds := stage.rounds(history); rounds != 2 {
		t.Fatalf("rounds = %d, want 2", rounds)
	}
	history[2].Act = ActGivenBack
	if rounds := stage.rounds(history); rounds != 1 {
		t.Fatalf("rounds = %d once the task was given back, want 1", rounds)
	}
}
