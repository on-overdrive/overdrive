package workflows

import (
	"context"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

type fakeAssistants struct{ arguments []string }

func (assistants fakeAssistants) Command(_ string, model string, effort string) (oneshot.Command, error) {
	return oneshot.Command{AgentName: "Fake", Arguments: append(slices.Clone(assistants.arguments), model, effort)}, nil
}

func (fakeAssistants) Options() []AgentOption {
	return []AgentOption{{
		Identifier: "claude-code", Models: []string{"opus"}, Efforts: []string{"high"},
		Modes: []ModeOption{{Identifier: "plan"}, {Identifier: "bypass", Dangerous: true}},
	}}
}

func improvable() Workflow {
	return Workflow{
		ID: "simple", Name: "Simple", Icon: "code", CreatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Stages: []Stage{
			{ID: "build", Name: "Build", Owner: OwnerAgent, Entry: EntryCreated, X: 30, Y: 40, Agent: AgentChoice{ProviderIdentifier: "removed"}},
			{ID: "review", Name: "Review", Owner: OwnerHuman, Entry: EntryManual, X: 30, Y: 220},
		},
		Links: []Link{{FromStageID: "build", ToStageID: "review"}},
		Input: &Input{Source: InputJira, X: 5, Y: 6},
	}
}

func proposal(stages string) string {
	return "Added tests.\n\n```json\n{\"overdriveWorkflow\":1,\"name\":\"Simple\",\"icon\":\"code\",\"stages\":[" + stages + "],\"links\":[],\"input\":{\"source\":\"linear\",\"x\":0,\"y\":0}}\n```\n"
}

const keptStage = `{"id":"build","name":"Code","owner":"agent","entry":"created","x":999,"y":999,"agent":{"providerIdentifier":"removed"}}`

func TestAnImprovementKeepsWhatTheAgentDoesNotDecide(t *testing.T) {
	added := `{"id":"tests","name":"Tests","owner":"agent","entry":"manual","agent":{"providerIdentifier":"claude-code","effort":"high","mode":"plan"}}`
	before := improvable()
	improvement, err := readImprovement(proposal(keptStage+","+added), before, fakeAssistants{}.Options())
	if err != nil {
		t.Fatal(err)
	}
	changed := improvement.Workflow
	if improvement.Explanation != "Added tests." || changed.ID != "simple" || !changed.CreatedAt.Equal(before.CreatedAt) {
		t.Fatalf("improvement = %+v", improvement)
	}
	if build := changed.Stages[0]; build.Name != "Code" || build.X != 30 || build.Y != 40 {
		t.Fatalf("the stage that stays = %+v", build)
	}
	if *changed.Input != (Input{Source: InputLinear, X: 5, Y: 6}) {
		t.Fatalf("the input = %+v", *changed.Input)
	}
}

func TestAnImprovementThatDoesNotWorkIsRefused(t *testing.T) {
	stage := func(agent string) string {
		return `{"id":"new","name":"New","owner":"agent","entry":"created","agent":` + agent + `}`
	}
	for name, stages := range map[string]string{
		"no stage":         "",
		"unknown owner":    `{"id":"new","name":"New","owner":"robot","entry":"created"}`,
		"unknown agent":    stage(`{"providerIdentifier":"other"}`),
		"unknown mode":     stage(`{"providerIdentifier":"claude-code","mode":"yolo"}`),
		"unknown effort":   stage(`{"providerIdentifier":"claude-code","effort":"huge"}`),
		"mode of no agent": stage(`{"mode":"plan"}`),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := readImprovement(proposal(stages), improvable(), fakeAssistants{}.Options()); !failures.Is(err, failures.KindInvalidInput) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestAReplyWithoutAWorkflowChangesNothing(t *testing.T) {
	reply := "Write this:\n```sh\nnpm test\n```"
	improvement, err := readImprovement(reply, improvable(), nil)
	if err != nil || improvement.Workflow != nil || improvement.Explanation != reply {
		t.Fatalf("improvement = %+v, %v", improvement, err)
	}
}

func TestImproveGivesTheAgentTheWorkflowAndWhatWasSaid(t *testing.T) {
	prompt, err := improvementPrompt(ImprovementRequest{
		Workflow: improvable(), Question: " add tests ", Exchanges: []Exchange{{Question: "shorter names", Explanation: "Done."}},
	}, fakeAssistants{}.Options(), []string{"Review"})
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{`"id": "build"`, "bypass (dangerous)", "Stages where there are tasks: Review.", "shorter names", "Request:\nadd tests"} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("the prompt misses %q", expected)
		}
	}
}

func TestImproveAsksTheAgent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs echo")
	}
	service, _ := newTestService(t)
	assistant := NewAssistantService(service.repository, fakeAssistants{arguments: []string{"echo", "It looks fine."}})
	improvement, err := assistant.Improve(context.Background(), ImprovementRequest{Workflow: improvable(), Question: "is it good?", Model: "opus", Effort: "high"})
	if err != nil || improvement.Explanation != "It looks fine. opus high" || improvement.Workflow != nil {
		t.Fatalf("improvement = %+v, %v", improvement, err)
	}
	if _, err := assistant.Improve(context.Background(), ImprovementRequest{Workflow: improvable()}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("an empty request gave %v", err)
	}
}
