package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

type recordedStages struct{ calls *[]string }

func (stages recordedStages) Standing(taskID string) (domain.WorkflowStanding, error) {
	*stages.calls = append(*stages.calls, "show "+taskID)
	return domain.WorkflowStanding{Stage: domain.WorkflowStage{Name: "Build"}, Stages: []string{"Build", "Review"}}, nil
}

func (stages recordedStages) Finish(taskID string, finished string, next string, report string) (domain.WorkflowStanding, error) {
	*stages.calls = append(*stages.calls, fmt.Sprintf("finish %s %s>%s %s", taskID, finished, next, report))
	return domain.WorkflowStanding{}, nil
}

func (stages recordedStages) Move(taskID string, stage string, report string, byAgent bool) (domain.WorkflowStanding, error) {
	*stages.calls = append(*stages.calls, fmt.Sprintf("move %s %s %v %s", taskID, stage, byAgent, report))
	return domain.WorkflowStanding{}, nil
}

func TestStageCommands(t *testing.T) {
	calls := []string{}
	operation := newCommands(Ports{Callers: trustingCallers{}, Stages: recordedStages{&calls}, Tasks: fakeTasks{tasks: []domain.Task{
		{ID: "mine", Kind: domain.TaskKindWorktree, Title: "Mine"},
		{ID: "other", Kind: domain.TaskKindWorktree, Title: "Other"},
		{ID: "folder", Kind: domain.TaskKindMain, Title: "main"},
	}}})
	cases := []struct {
		caller, tool, arguments, want string
	}{
		{"mine", "stage_show", `{}`, "show mine"},
		{"mine", "stage_finish", `{"stage":"Build"}`, "finish mine Build> "},
		{"mine", "stage_finish", `{"stage":"Build","next":"Review"}`, "finish mine Build>Review "},
		{"mine", "stage_finish", `{"stage":"Build","report":"Done, see a.go"}`, "finish mine Build> Done, see a.go"},
		{"mine", "stage_move", `{"task":"Other","stage":"Review"}`, "move other Review true "},
		{"mine", "stage_move", `{"stage":"Build"}`, "move mine Build true "},
		{"mine", "stage_move", `{"stage":"Build","report":"Rename it"}`, "move mine Build true Rename it"},
		{"mine", "stage_finish", `{}`, ""},
		{"folder", "stage_finish", `{"stage":"Build"}`, ""},
	}
	for _, testCase := range cases {
		calls = calls[:0]
		arguments, err := commandForTool(testCase.tool, []byte(testCase.arguments))
		if err != nil {
			t.Fatal(err)
		}
		_, err = operation.run(context.Background(), Invocation{Arguments: arguments, TaskID: testCase.caller})
		if testCase.want == "" {
			if err == nil || len(calls) != 0 {
				t.Errorf("%s %s = %v, %v, want a refusal", testCase.tool, testCase.arguments, calls, err)
			}
		} else if err != nil || len(calls) != 1 || calls[0] != testCase.want {
			t.Errorf("%s %s = %v, %v, want %q", testCase.tool, testCase.arguments, calls, err, testCase.want)
		}
	}
}

// Without a known agent, the user decides, whether a sandbox was ever used or
// not. No answer comes back as an error too.
func TestAMoveWithoutAnAgentAsksTheUser(t *testing.T) {
	for name, testCase := range map[string]struct {
		stage  string
		answer error
		asked  bool
		moved  bool
	}{
		"allowed":            {"review", nil, true, true},
		"denied":             {"Review", errors.New("no"), true, false},
		"an unknown stage":   {"Nowhere", nil, false, false},
		"the stage it is in": {"Build", nil, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			calls, questions := []string{}, &recordedQuestions{answer: testCase.answer}
			_, err := newCommands(Ports{
				Callers: trustingCallers{}, Questions: questions, Stages: recordedStages{&calls},
				Tasks: fakeTasks{tasks: []domain.Task{{ID: "other", Kind: domain.TaskKindWorktree, Title: "Other"}}},
			}).run(context.Background(), Invocation{Arguments: []string{"stage", "move", "other", "--to", testCase.stage, "--report", "Merged by hand"}})
			if (len(questions.asked) == 1) != testCase.asked || (err == nil) != testCase.moved {
				t.Errorf("asked %+v, %v", questions.asked, err)
			}
			if testCase.asked && (questions.asked[0].Subject != "Other" || questions.asked[0].Detail != "Build → Review\n\nMerged by hand") {
				t.Errorf("asked %+v", questions.asked[0])
			}
			if moved := slices.Contains(calls, "move other "+testCase.stage+" false Merged by hand"); moved != testCase.moved {
				t.Errorf("calls = %v", calls)
			}
		})
	}
}
