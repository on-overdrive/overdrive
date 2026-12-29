package workflows

import (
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
