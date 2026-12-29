package workflows

import (
	"strings"
	"testing"
)

// staged returns a service with a workflow and one task in its first stage.
func staged(t *testing.T) (*Service, *toldAgents) {
	t.Helper()
	service, connection := newTestService(t)
	addTask(t, connection, "task")
	if _, err := service.Save(Workflow{
		Name: "Full",
		Stages: []Stage{
			{ID: "build", Name: "Build", Owner: OwnerAgent, Entry: EntryCreated},
			{ID: "check", Name: "Check", Owner: OwnerAgent, Entry: EntryPullRequestOpened, Instruction: "Run the tests."},
			{ID: "review", Name: "Review", Owner: OwnerHuman, Entry: EntryManual},
			{ID: "done", Name: "Done", Owner: OwnerAgent, Entry: EntryPullRequestMerged, Final: true},
		},
		Links: []Link{
			{FromStageID: "build", ToStageID: "check"},
			{FromStageID: "check", ToStageID: "build", Condition: "tests fail"},
			{FromStageID: "check", ToStageID: "review", Condition: "tests pass"},
			{FromStageID: "review", ToStageID: "done"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	workflows, _ := service.List()
	if err := service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "build"}); err != nil {
		t.Fatal(err)
	}
	return service, service.agents.(*toldAgents)
}

func stageOf(t *testing.T, service *Service) string {
	t.Helper()
	standing, err := Standing(service, "task")
	if err != nil {
		t.Fatal(err)
	}
	return standing.Stage.Name
}

func TestAnAgentFinishesItsStages(t *testing.T) {
	service, agents := staged(t)
	standing, err := Finish(service, "task", "build", "", "")
	if err != nil || standing.Stage.Name != "Check" || standing.Stage.Instruction != "Run the tests." || standing.Advice == "" {
		t.Fatalf("standing = %+v, %v", standing, err)
	}
	if len(agents.told) != 0 {
		t.Fatalf("told = %+v, want the instruction in the answer only", agents.told)
	}
	if _, err := Finish(service, "task", "Build", "", ""); err == nil {
		t.Fatal("a stage already left was finished again")
	}
	if _, err := Finish(service, "task", "Check", "", ""); err == nil || !strings.Contains(err.Error(), "Review (tests pass)") {
		t.Fatalf("error = %v, want the stages to choose from", err)
	}
	if _, err := Finish(service, "task", "Check", "Done", ""); err == nil {
		t.Fatal("the agent skipped the review")
	}
	if standing, err := Finish(service, "task", "Check", "Review", ""); err != nil || !standing.Stage.ForUser {
		t.Fatalf("standing = %+v, %v", standing, err)
	}
	for name, move := range map[string]func() error{
		"finish": func() error { _, err := Finish(service, "task", "Review", "", ""); return err },
		"move":   func() error { _, err := Move(service, "task", "Done", "", true); return err },
	} {
		if move() == nil {
			t.Errorf("%s: the agent ended the stage of the user", name)
		}
	}
	if _, err := Move(service, "task", "Done", "", false); err != nil || stageOf(t, service) != "Done" {
		t.Fatalf("the user could not move the task: %v", err)
	}
}

func TestATaskGivenToTheUserStays(t *testing.T) {
	service, _ := staged(t)
	workflows, _ := service.List()
	if err := service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "build", Owner: OwnerHuman}); err != nil {
		t.Fatal(err)
	}
	if _, err := Finish(service, "task", "Build", "", ""); err == nil {
		t.Fatal("the agent moved a task the user kept")
	}
}

func TestMoveTellsTheAgentOfTheTask(t *testing.T) {
	service, agents := staged(t)
	if _, err := Move(service, "task", "Check", "", true); err != nil {
		t.Fatal(err)
	}
	if len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "Run the tests.") {
		t.Fatalf("told = %+v", agents.told)
	}
}

func TestThePullRequestMovesItsTaskOnce(t *testing.T) {
	service, agents := staged(t)
	observe := func(state string, want string, told int) {
		t.Helper()
		if err := ObservePullRequest(service, "task", state); err != nil {
			t.Fatal(err)
		}
		if stage := stageOf(t, service); stage != want || len(agents.told) != told {
			t.Fatalf("after %q: stage %q, told %d times, want %q and %d", state, stage, len(agents.told), want, told)
		}
	}
	observe("", "Build", 0)
	observe("open", "Check", 1)
	if _, err := Finish(service, "task", "Check", "Build", ""); err != nil {
		t.Fatal(err)
	}
	observe("open", "Build", 1)
	// A reading without the pull request does not make it open again.
	observe("", "Build", 1)
	observe("open", "Build", 1)
	observe("merged", "Done", 1)
}

func TestAPullRequestAlreadyOpenTellsNothing(t *testing.T) {
	service, agents := staged(t)
	if err := ObservePullRequest(service, "task", "open"); err != nil {
		t.Fatal(err)
	}
	if stage := stageOf(t, service); stage != "Build" || len(agents.told) != 0 {
		t.Fatalf("stage %q, told %+v", stage, agents.told)
	}
}
