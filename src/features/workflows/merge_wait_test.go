package workflows

import (
	"strings"
	"testing"
	"time"
)

// reviewedByAnAgent returns a service with a task in the review of an agent,
// which only the merge of its pull request follows.
func reviewedByAnAgent(t *testing.T) (*Service, *toldAgents) {
	t.Helper()
	service, connection := newTestService(t)
	addTask(t, connection, "task")
	workflow, err := service.Save(Workflow{
		Name: "Plan first",
		Stages: []Stage{
			{ID: "build", Name: "Build", Owner: OwnerAgent, Entry: EntryCreated},
			{ID: "review", Name: "Review", Owner: OwnerAgent, Entry: EntryPullRequestOpened, MaximumRounds: 1},
			{ID: "done", Name: "Done", Owner: OwnerAgent, Entry: EntryPullRequestMerged, Final: true},
			{ID: "dropped", Name: "Dropped", Owner: OwnerAgent, Entry: EntryManual, Final: true},
		},
		Links: []Link{
			{FromStageID: "build", ToStageID: "review"},
			{FromStageID: "review", ToStageID: "build", Condition: "changes"},
			{FromStageID: "review", ToStageID: "done", Condition: "good"},
			{FromStageID: "review", ToStageID: "dropped", Condition: "useless"},
		},
	})
	must(t, err)
	must(t, service.Place(Placement{TaskID: "task", WorkflowID: workflow.ID, StageID: "build"}))
	finish(t, service, "Build", "Review")
	return service, service.agents.(*toldAgents)
}

// read tells the service of the states of the pull request, one after another.
func read(t *testing.T, service *Service, states ...string) {
	t.Helper()
	for _, state := range states {
		must(t, ObservePullRequest(service, "task", state))
	}
}

func wantWaiting(t *testing.T, service *Service, standing bool) {
	t.Helper()
	got, err := Standing(service, "task")
	must(t, err)
	if got.Stage.Name != "Review" || got.Stage.ForUser != standing {
		t.Fatalf("standing = %+v, want the review, for the user: %v", got, standing)
	}
}

func TestAnAgentDoesNotEndATaskBeforeItsMerge(t *testing.T) {
	ways := map[string]func(*Service) (string, error){
		"finish": func(service *Service) (string, error) {
			standing, err := Finish(service, "task", "Review", "Done", "No bug found")
			return standing.Advice, err
		},
		"move": func(service *Service) (string, error) {
			standing, err := Move(service, "task", "Done", "No bug found", true)
			return standing.Advice, err
		},
	}
	for name, states := range map[string][]string{
		"never read": {}, "none": {""}, "open": {"", "open"}, "draft": {"", "draft"}, "closed": {"", "open", "closed"},
	} {
		for way, end := range ways {
			t.Run(name+" "+way, func(t *testing.T) {
				service, agents := reviewedByAnAgent(t)
				read(t, service, states...)
				advice, err := end(service)
				if err != nil || !strings.Contains(advice, "not known to be merged") || !strings.Contains(advice, "“Done”") {
					t.Fatalf("advice = %q, %v", advice, err)
				}
				wantWaiting(t, service, true)
				if lines := linesOf(t, service); lines[len(lines)-1] != "Review>Review agent " {
					t.Fatalf("history = %q", lines)
				}
				if standing, _ := Standing(service, "task"); standing.Report != "No bug found" {
					t.Fatalf("report = %q, want that of the review", standing.Report)
				}
				workflows, _ := service.List()
				if figures := figuresOf(t, service, workflows[0]); len(figures.FinishedTaskIDs) != 0 {
					t.Fatalf("finished = %q before the merge", figures.FinishedTaskIDs)
				}
				if _, err := end(service); err == nil || !strings.Contains(err.Error(), "end your turn") {
					t.Fatalf("error = %v, want the agent to end its turn", err)
				}
				read(t, service, "merged")
				if stageOf(t, service) != "Done" || len(agents.told) != 0 {
					t.Fatalf("stage %q after the merge, told %+v", stageOf(t, service), agents.told)
				}
				if figures := figuresOf(t, service, workflows[0]); len(figures.FinishedTaskIDs) != 1 || figures.FirstPass != 1 {
					t.Fatalf("figures = %+v, want the task right the first time", figures)
				}
			})
		}
	}
}

func TestAnAgentEndsATaskOnceMerged(t *testing.T) {
	service, _ := reviewedByAnAgent(t)
	// Read first as merged: it moves nothing by itself, and is known.
	read(t, service, "merged")
	wantWaiting(t, service, false)
	finish(t, service, "Review", "Done")
	if stageOf(t, service) != "Done" {
		t.Fatal("the task of a merged pull request did not end")
	}
}

func TestOnlyAMergeHoldsTheEndOfATask(t *testing.T) {
	service, _ := reviewedByAnAgent(t)
	read(t, service, "", "open")
	finish(t, service, "Review", "Dropped")
	if stageOf(t, service) != "Dropped" {
		t.Fatal("a final stage that asks for no merge held the task")
	}
}

func TestTheUserEndsATaskWithoutItsMerge(t *testing.T) {
	service, _ := reviewedByAnAgent(t)
	read(t, service, "", "open")
	finish(t, service, "Review", "Done")
	_, err := Move(service, "task", "Done", "", false)
	must(t, err)
	if stageOf(t, service) != "Done" {
		t.Fatal("the user could not end the task")
	}
}

func TestATaskThatWaitsForItsMergeDoesNotStall(t *testing.T) {
	service, agents := reviewedByAnAgent(t)
	pass := clock(service)
	read(t, service, "", "open")
	finish(t, service, "Review", "Done")
	agents.rest = Rest{Runs: true}
	pass(time.Hour)
	service.watchHolds()
	wantHold(t, service, "")
	if err := service.Resume("task"); err == nil {
		t.Fatal("a task that waits for its merge was resumed")
	}
	if len(agents.told) != 0 {
		t.Fatalf("told = %+v, want its agent left alone", agents.told)
	}
}

func TestChangesAskedForBeforeTheMergeGoBackToTheAgent(t *testing.T) {
	service, agents := reviewedByAnAgent(t)
	read(t, service, "", "open")
	finish(t, service, "Review", "Done")
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Remove the file"}))
	if !strings.Contains(agents.told[0].Message, "back to “Build”") {
		t.Fatalf("told = %+v", agents.told)
	}
	_, err := Move(service, "task", "Build", "Remove the file", true)
	must(t, err)
	finish(t, service, "Build", "Review")
	// The user had a hand in it: the rounds started again.
	wantWaiting(t, service, false)
	finish(t, service, "Review", "Done")
	wantWaiting(t, service, true)
}

func TestTheFirstReadingMovesOnlyATaskThatWaitsForItsMerge(t *testing.T) {
	service, _ := reviewedByAnAgent(t)
	workflows, _ := service.List()
	// Given to the user by hand, it waits for no merge.
	must(t, service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "review", Owner: OwnerHuman}))
	read(t, service, "merged")
	wantWaiting(t, service, true)

	waiting, _ := reviewedByAnAgent(t)
	finish(t, waiting, "Review", "Done")
	read(t, waiting, "open")
	wantWaiting(t, waiting, true)
	read(t, waiting, "merged")
	if stageOf(t, waiting) != "Done" {
		t.Fatal("the merge did not end the task")
	}
}

func TestTheChecksRunBeforeTheWaitForTheMerge(t *testing.T) {
	for name, merged := range map[string]bool{"open": false, "merged meanwhile": true} {
		t.Run(name, func(t *testing.T) {
			service, agents := reviewedByAnAgent(t)
			changed(t, service, func(stages map[string]*Stage) { stages["review"].Checks = true })
			checks := &heldChecks{outcomes: make(chan CheckOutcome), stopped: make(chan struct{})}
			must(t, UseChecks(service, checks))
			read(t, service, "", "open")
			if standing := finish(t, service, "Review", "Done"); !strings.Contains(standing.Advice, "once they pass and its pull request is merged") {
				t.Fatalf("advice = %q", standing.Advice)
			}
			if merged {
				read(t, service, "merged")
				<-checks.stopped
				if stageOf(t, service) != "Done" {
					t.Fatal("the merge waited for the checks")
				}
				return
			}
			give(t, service, checks, CheckOutcome{Passed: true})
			wantWaiting(t, service, true)
			if lines := linesOf(t, service); lines[len(lines)-1] != "Review>Review agent passed" || len(agents.told) != 0 {
				t.Fatalf("history = %q, told = %+v", lines, agents.told)
			}
			read(t, service, "merged")
			if stageOf(t, service) != "Done" {
				t.Fatal("the merge did not end the task")
			}
		})
	}
}
