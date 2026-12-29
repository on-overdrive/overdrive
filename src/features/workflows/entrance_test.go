package workflows

import (
	"database/sql"
	"strings"
	"testing"
)

func TestATaskMadeElsewhereIsNotInTheFactory(t *testing.T) {
	service, agents := staged(t)
	addTask(t, databaseOf(service), "elsewhere")
	if standing, err := StandingOf(service.repository, service.settings, "elsewhere"); err != nil || standing != nil {
		t.Fatalf("standing = %+v, %v, want none", standing, err)
	}
	if _, err := Finish(service, "elsewhere", "Build", "", ""); err == nil || !strings.Contains(err.Error(), "not in the factory") {
		t.Fatalf("error = %v", err)
	}
	for _, state := range []string{"", "open"} {
		must(t, ObservePullRequest(service, "elsewhere", state))
	}
	if placements, _ := service.Placements(); len(placements) != 1 || len(agents.told) != 0 {
		t.Fatalf("placements = %+v, told = %+v", placements, agents.told)
	}
}

func TestANewTaskEntersItsStageWithTheAgentOfTheStage(t *testing.T) {
	service, agents := checkedBy(t, AgentChoice{ProviderIdentifier: "claude-code", Effort: "max"})
	addTask(t, databaseOf(service), "new")
	workflows, _ := service.List()
	enter := func(stageID string) error {
		return Enter(service.repository, Entrance{
			TaskID: "new", WorkflowID: workflows[0].ID, StageID: stageID,
			Agent: AgentChoice{ProviderIdentifier: "claude-code", Model: "sonnet", Mode: "plan"},
		})
	}
	if enter("gone") == nil {
		t.Fatal("entered a stage that does not exist")
	}
	must(t, enter("check"))
	if standing, err := StandingOf(service.repository, service.settings, "new"); err != nil || standing.Stage.Name != "Check" {
		t.Fatalf("standing = %+v, %v", standing, err)
	}
	// The next stage keeps neither the model nor the mode of this one.
	_, err := Finish(service, "new", "Check", "Build", "")
	must(t, err)
	if want := (AgentChoice{ProviderIdentifier: "claude-code"}); len(agents.switched) != 1 || agents.switched[0] != want {
		t.Fatalf("switched to %+v, want %+v", agents.switched, want)
	}
}

func TestATaskLeavesTheFactory(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	finish(t, service, "Build", "Check")
	must(t, service.TakeOut("task"))
	endTurn(service, agents)
	if _, err := Standing(service, "task"); err == nil || len(agents.switched) != 0 {
		t.Fatalf("error = %v, switched = %+v", err, agents.switched)
	}
}

func TestTheTasksOfAClosedWorkflowComeBackWithIt(t *testing.T) {
	service, _ := returned(t)
	workflows, _ := service.List()
	must(t, service.Close(workflows[0].ID))
	if _, err := Standing(service, "task"); err == nil {
		t.Fatal("the task of a closed workflow has a stage")
	}
	_, err := service.Reopen(workflows[0].ID)
	must(t, err)
	if stageOf(t, service) != "Build" {
		t.Fatal("the task did not come back")
	}
}

func databaseOf(service *Service) *sql.DB { return service.repository.database }

func TestAPullRequestMergedWhileItsWorkflowIsClosedMovesItsTaskLater(t *testing.T) {
	service, _ := returned(t)
	workflows, _ := service.List()
	must(t, ObservePullRequest(service, "task", "open"))
	must(t, service.Close(workflows[0].ID))
	must(t, ObservePullRequest(service, "task", "merged"))
	_, err := service.Reopen(workflows[0].ID)
	must(t, err)
	must(t, ObservePullRequest(service, "task", "merged"))
	if stage := stageOf(t, service); stage != "Done" {
		t.Fatalf("stage %q, want the merge followed", stage)
	}
}
