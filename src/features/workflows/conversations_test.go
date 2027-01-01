package workflows

import (
	"errors"
	"strings"
	"testing"
)

// changed saves the workflow of a service once its stages are changed.
func changed(t *testing.T, service *Service, change func(map[string]*Stage)) {
	t.Helper()
	workflows, err := service.List()
	must(t, err)
	stages := map[string]*Stage{}
	for index := range workflows[0].Stages {
		stages[workflows[0].Stages[index].ID] = &workflows[0].Stages[index]
	}
	change(stages)
	_, err = service.Save(workflows[0])
	must(t, err)
}

// reviewedApart is returned with a conversation of its own for “Check”.
func reviewedApart(t *testing.T) (*Service, *toldAgents) {
	t.Helper()
	service, agents := returned(t)
	changed(t, service, func(stages map[string]*Stage) { stages["check"].FreshSession = true })
	return service, agents
}

func current(t *testing.T, agents *toldAgents) string {
	t.Helper()
	session, err := agents.Session("task")
	must(t, err)
	return session.ID
}

func TestAStageWithItsOwnConversationNeedsAReport(t *testing.T) {
	service, agents := reviewedApart(t)
	if _, err := Finish(service, "task", "Build", "Check", " "); err == nil || !strings.Contains(err.Error(), "report") {
		t.Fatalf("error = %v, want a report asked for", err)
	}
	if stageOf(t, service) != "Build" {
		t.Fatal("the task moved without a report")
	}

	agents.busy = true
	standing, err := Finish(service, "task", "Build", "Check", "Changed a.go")
	must(t, err)
	if !strings.Contains(standing.Advice, "End your turn now") || len(agents.switched) != 0 {
		t.Fatalf("standing = %+v, switched = %+v", standing, agents.switched)
	}
	endTurn(service, agents)
	told := agents.told[len(agents.told)-1]
	if !told.StartFresh || !strings.Contains(told.Message, "Run the tests.") || !strings.Contains(told.Message, "Changed a.go") {
		t.Fatalf("told = %+v", told)
	}
	if standing, err := Standing(service, "task"); err != nil || standing.Report != "Changed a.go" {
		t.Fatalf("standing = %+v, %v", standing, err)
	}
}

func TestTheOtherStagesGoBackToTheConversationOfTheTask(t *testing.T) {
	service, agents := reviewedApart(t)
	first := current(t, agents)
	report := func(stage string, next string) {
		t.Helper()
		_, err := Finish(service, "task", stage, next, "Report of "+stage)
		must(t, err)
	}
	report("Build", "Check")
	reviewing := current(t, agents)
	if reviewing == first {
		t.Fatal("the review goes on in the conversation of the build")
	}
	// A message of the user does not start the conversation again.
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Look at the cart"}))
	if current(t, agents) != reviewing {
		t.Fatal("a message changed the conversation")
	}

	if _, err := Finish(service, "task", "Check", "Build", ""); err == nil {
		t.Fatal("the findings of the review were not asked for")
	}
	report("Check", "Build")
	if current(t, agents) != first || !strings.Contains(agents.told[len(agents.told)-1].Message, "Report of Check") {
		t.Fatalf("conversation %q, want %q", current(t, agents), first)
	}
	report("Build", "Check")
	if again := current(t, agents); again == first || again == reviewing {
		t.Fatalf("conversation %q, want a new one for each review", again)
	}

	// Through a stage of the user too.
	report("Check", "Review")
	if _, err := Move(service, "task", "Build", "", true); err == nil {
		t.Fatal("what the user asked for was lost")
	}
	_, err := Move(service, "task", "Build", "Rename it", true)
	must(t, err)
	if current(t, agents) != first || !strings.Contains(agents.told[len(agents.told)-1].Message, "Rename it") {
		t.Fatalf("conversation %q, told %+v", current(t, agents), agents.told)
	}
}

func TestAConversationHeldBackStartsWithTheNextMessage(t *testing.T) {
	service, agents := reviewedApart(t)
	workflows, _ := service.List()
	// The user drags the task: nothing is told until they write.
	must(t, service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "check"}))
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Check it"}))
	if len(agents.switched) != 1 || !agents.told[0].StartFresh {
		t.Fatalf("told = %+v", agents.told)
	}
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "And the cart"}))
	if len(agents.switched) != 1 {
		t.Fatalf("switched = %+v, want one new conversation", agents.switched)
	}
}

func TestMessagesDoNotCancelAConversationThatWaits(t *testing.T) {
	service, agents := reviewedApart(t)
	agents.busy = true
	_, err := Finish(service, "task", "Build", "Check", "Done")
	must(t, err)
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Look at the cart"}))
	endTurn(service, agents)
	if len(agents.told) != 1 || !agents.told[0].StartFresh || !strings.Contains(agents.told[0].Message, "Look at the cart") {
		t.Fatalf("told = %+v", agents.told)
	}
}

func TestAConversationTheNextStageWentOnWithIsTheOneToComeBackTo(t *testing.T) {
	workflow := Workflow{Stages: []Stage{
		{ID: "plan", Owner: OwnerAgent, FreshSession: true}, {ID: "build", Owner: OwnerAgent}, {ID: "review", Owner: OwnerAgent, FreshSession: true},
	}}
	planned, reviewed := Session{ID: "planned", ProviderIdentifier: "claude-code"}, Session{ID: "reviewed", ProviderIdentifier: "claude-code"}
	history := []TaskMove{
		{FromStageID: "plan", ToStageID: "build", session: planned},
		{FromStageID: "build", ToStageID: "review", session: planned},
		{FromStageID: "review", ToStageID: "build", session: reviewed},
	}
	build, _ := workflow.stage("build")
	wanted := place{workflow: workflow, stage: build, owner: OwnerAgent}.conversationAt(history, reviewed, "claude-code")
	if wanted.fresh || wanted.sessionID != planned.ID {
		t.Fatalf("wanted = %+v, want the conversation the build went on with", wanted)
	}
}

func TestAReportHeldBackComesWithTheNextMessage(t *testing.T) {
	service, agents := reviewedApart(t)
	agents.paused = errors.New("paused")
	_, err := Finish(service, "task", "Build", "Check", "Changed a.go")
	must(t, err)
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Review it"}))
	if len(agents.told) != 1 || !agents.told[0].StartFresh || !strings.Contains(agents.told[0].Message, "Changed a.go") {
		t.Fatalf("told = %+v", agents.told)
	}
}

func TestOnlyTheConversationsAgentsWorkedInAreSharedOrApart(t *testing.T) {
	workflow := Workflow{Stages: []Stage{
		{ID: "build", Owner: OwnerAgent}, {ID: "review", Owner: OwnerAgent, FreshSession: true},
		{ID: "approval", Owner: OwnerHuman}, {ID: "done", Owner: OwnerAgent, Final: true},
	}}
	session := func(id string) Session { return Session{ID: id, ProviderIdentifier: "claude-code"} }
	build, _ := workflow.stage("build")
	for name, testCase := range map[string]struct {
		history []TaskMove
		latest  string
	}{
		"back from the final stage": {[]TaskMove{
			{FromStageID: "build", ToStageID: "review", session: session("built")},
			{FromStageID: "review", ToStageID: "approval", session: session("reviewed")},
			{FromStageID: "approval", ToStageID: "done", session: session("reviewed")},
			{FromStageID: "done", ToStageID: "build", session: session("reviewed")},
		}, "reviewed"},
		"after a review whose checks failed": {[]TaskMove{
			{FromStageID: "build", ToStageID: "review", session: session("built")},
			{FromStageID: "review", ToStageID: "review", Checks: CheckFailed, session: session("abandoned")},
			{FromStageID: "review", ToStageID: "build", session: session("reviewed")},
		}, "reviewed"},
		"built in another workflow": {[]TaskMove{
			{FromStageID: "", ToStageID: "review", session: session("built")},
			{FromStageID: "review", ToStageID: "build", session: session("reviewed")},
		}, "reviewed"},
		"built with the user": {[]TaskMove{
			{FromStageID: "approval", ToStageID: "review", session: session("built")},
			{FromStageID: "review", ToStageID: "build", session: session("reviewed")},
		}, "reviewed"},
	} {
		wanted := place{workflow: workflow, stage: build, owner: OwnerAgent}.conversationAt(testCase.history, session(testCase.latest), "claude-code")
		if wanted.sessionID != "built" {
			t.Errorf("%s: wanted = %+v, want the conversation of the build", name, wanted)
		}
	}
}
