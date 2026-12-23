package workflows

import (
	"strings"
	"testing"
)

// returned is staged with a link back from the review.
func returned(t *testing.T) (*Service, *toldAgents) {
	t.Helper()
	service, agents := staged(t)
	workflows, _ := service.List()
	workflow := workflows[0]
	workflow.Links = append(workflow.Links,
		Link{FromStageID: "build", ToStageID: "review"},
		Link{FromStageID: "review", ToStageID: "build", Condition: "changes"})
	if _, err := service.Save(workflow); err != nil {
		t.Fatal(err)
	}
	return service, agents
}

// A message written after the hand-over left the task in the review, as
// nothing told the agent, which could not have moved it anyway.
func TestTheAgentTakesATaskBackForChanges(t *testing.T) {
	for _, stage := range []string{"Review", "Done"} {
		service, agents := returned(t)
		if _, err := Move(service, "task", stage, false); err != nil {
			t.Fatal(err)
		}
		if err := service.Instruct(Instruction{TaskID: "task", Message: "Remove the file"}); err != nil {
			t.Fatal(err)
		}
		message := agents.told[0].Message
		if !strings.HasPrefix(message, "Remove the file\n\n") || !strings.Contains(message, "back to “Build”") ||
			!strings.Contains(message, "“Review” as the next stage") {
			t.Fatalf("%s: message = %q", stage, message)
		}
		standing, err := Move(service, "task", "Build", true)
		if err != nil || standing.Stage.Name != "Build" || standing.Advice == "" {
			t.Fatalf("%s: standing = %+v, %v", stage, standing, err)
		}
		if len(agents.told) != 1 {
			t.Fatalf("%s: told = %+v, want no instruction over the changes asked for", stage, agents.told)
		}
		if _, err := Finish(service, "task", "Build", "Review"); err != nil || stageOf(t, service) != "Review" {
			t.Fatalf("%s: the task did not come back to the review: %v", stage, err)
		}
	}
}

func TestTheAgentDoesNotApproveItsOwnWork(t *testing.T) {
	service, _ := returned(t)
	if _, err := Move(service, "task", "Review", false); err != nil {
		t.Fatal(err)
	}
	if _, err := Move(service, "task", "Done", true); err == nil {
		t.Fatal("the agent ended the review")
	}
}

func TestOnlyAMessageThatMayAskForChangesTellsTheWayBack(t *testing.T) {
	service, agents := returned(t)
	send := func(message string) string {
		if err := service.Instruct(Instruction{TaskID: "task", Message: message}); err != nil {
			t.Fatal(err)
		}
		return agents.told[len(agents.told)-1].Message
	}
	if message := send("Go on"); message != "Go on" {
		t.Errorf("message = %q in the stage of the agent", message)
	}
	if _, err := Move(service, "task", "Review", false); err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"/model opus", "!ls"} {
		if message := send(command); message != command {
			t.Errorf("message = %q, want the command alone", message)
		}
	}
}
