package contexts

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestTheContextTellsTheStageAndHowToFinishIt(t *testing.T) {
	standing := domain.WorkflowStanding{
		Workflow: "Simple", Stages: []string{"Build", "Review"},
		Stage: domain.WorkflowStage{Name: "Build", Instruction: "Run the tests."},
		Next:  []domain.WorkflowStage{{Name: "Review", ForUser: true, Condition: "tests pass"}},
	}
	rendered := Render(RenderRequest{TaskTitle: "Fix", Branch: "fix", Workflow: &standing})
	for _, expected := range []string{"“Build”, which is yours", "Run the tests.", "“Review”, for the user, when: tests pass", "stage_finish", "take it back to your stage"} {
		if !strings.Contains(rendered, expected) {
			t.Errorf("the context misses %q:\n%s", expected, rendered)
		}
	}
	standing.Stage.ForUser = true
	if rendered := Render(RenderRequest{Workflow: &standing}); strings.Contains(rendered, "Run the tests.") {
		t.Errorf("the agent is given the work of the user:\n%s", rendered)
	}
}
