package workflows

import (
	"context"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// heldChecks answers once the test says what the checks give.
type heldChecks struct {
	missing  bool
	outcomes chan CheckOutcome
	stopped  chan struct{}
	// wanted is what the last run was asked for.
	wanted WantedChecks
}

func (checks *heldChecks) Configured(string) (bool, error) { return !checks.missing, nil }

func (checks *heldChecks) Run(ctx context.Context, _ string, wanted WantedChecks) (CheckOutcome, error) {
	checks.wanted = wanted
	if ctx.Err() != nil {
		// Cancelled before it started: the outcome is for the run after it.
		close(checks.stopped)
		return CheckOutcome{}, ctx.Err()
	}
	select {
	case outcome := <-checks.outcomes:
		return outcome, nil
	case <-ctx.Done():
		close(checks.stopped)
		return CheckOutcome{}, ctx.Err()
	}
}

// guarded is returned with checks to pass before leaving “Build”.
func guarded(t *testing.T) (*Service, *toldAgents, *heldChecks) {
	t.Helper()
	service, agents := returned(t)
	changed(t, service, func(stages map[string]*Stage) { stages["build"].Checks = true })
	checks := &heldChecks{outcomes: make(chan CheckOutcome), stopped: make(chan struct{})}
	must(t, UseChecks(service, checks))
	return service, agents, checks
}

func give(t *testing.T, service *Service, checks *heldChecks, outcome CheckOutcome) {
	t.Helper()
	select {
	case checks.outcomes <- outcome:
	case <-time.After(5 * time.Second):
		t.Fatal("the checks do not run")
	}
	for deadline := time.Now().Add(5 * time.Second); len(service.Checking()) > 0; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the checks did not end")
		}
	}
	// Whoever ended them still holds the lock until the agent is told.
	service.moving.Lock()
	defer service.moving.Unlock()
}

func TestATaskMovesOnOnceItsChecksPass(t *testing.T) {
	service, agents, checks := guarded(t)
	standing, err := Finish(service, "task", "Build", "Check", "Added a cart")
	must(t, err)
	if standing.Stage.Name != "Build" || !strings.Contains(standing.Advice, "checks of the project run now") {
		t.Fatalf("standing = %+v", standing)
	}
	if _, err := Finish(service, "task", "Build", "Check", ""); err == nil || !strings.Contains(err.Error(), "already run") {
		t.Fatalf("error = %v", err)
	}
	give(t, service, checks, CheckOutcome{Passed: true})
	if stageOf(t, service) != "Check" || len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "Run the tests.") || !strings.Contains(agents.told[0].Message, "Added a cart") {
		t.Fatalf("stage %q, told %+v", stageOf(t, service), agents.told)
	}
	if lines := linesOf(t, service); lines[len(lines)-1] != "Build>Check agent passed" || len(lines) != 2 {
		t.Fatalf("history = %q", lines)
	}
	// The way back needs no check.
	finish(t, service, "Check", "Build")
	if stageOf(t, service) != "Build" {
		t.Fatal("the review could not send the work back")
	}
}

func TestFailedChecksGoBackToTheAgent(t *testing.T) {
	for name, testCase := range map[string]struct {
		outcome CheckOutcome
		line    string
		message string
	}{
		"failed":  {CheckOutcome{Output: "2 tests failed"}, "Build>Build checks failed", "2 tests failed"},
		"changed": {CheckOutcome{Passed: true, Changed: true}, "Build>Build checks changed", "changed while the checks"},
	} {
		t.Run(name, func(t *testing.T) {
			service, agents, checks := guarded(t)
			finish(t, service, "Build", "Review")
			give(t, service, checks, testCase.outcome)
			if stageOf(t, service) != "Build" || len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, testCase.message) {
				t.Fatalf("stage %q, told %+v", stageOf(t, service), agents.told)
			}
			if lines := linesOf(t, service); lines[len(lines)-1] != testCase.line {
				t.Fatalf("history = %q", lines)
			}
			finish(t, service, "Build", "Review")
			give(t, service, checks, CheckOutcome{Passed: true})
			if stageOf(t, service) != "Review" {
				t.Fatal("the work, once fixed, did not move on")
			}
		})
	}
}

func TestChecksThatKeepFailingGoToTheUser(t *testing.T) {
	service, agents, checks := guarded(t)
	changed(t, service, func(stages map[string]*Stage) { stages["build"].MaximumRounds = 2 })
	for range 2 {
		finish(t, service, "Build", "Check")
		give(t, service, checks, CheckOutcome{Output: "broken"})
	}
	if standing, _ := Standing(service, "task"); !standing.Stage.ForUser || len(agents.told) != 1 {
		t.Fatalf("standing = %+v, told = %+v", standing, agents.told)
	}
}

func TestAProjectWithoutChecksIsNotHeld(t *testing.T) {
	service, _, checks := guarded(t)
	checks.missing = true
	finish(t, service, "Build", "Check")
	if lines := linesOf(t, service); stageOf(t, service) != "Check" || lines[len(lines)-1] != "Build>Check agent missing" {
		t.Fatalf("history = %q", lines)
	}
}

func TestAPullRequestWaitsForTheChecksButAMergeDoesNot(t *testing.T) {
	service, _, checks := guarded(t)
	must(t, ObservePullRequest(service, "task", ""))
	must(t, ObservePullRequest(service, "task", "open"))
	if stageOf(t, service) != "Build" {
		t.Fatal("the pull request went round the checks")
	}
	give(t, service, checks, CheckOutcome{Passed: true})
	if lines := linesOf(t, service); lines[len(lines)-1] != "Build>Check pullRequest passed" {
		t.Fatalf("history = %q", lines)
	}
	finish(t, service, "Check", "Build")
	must(t, ObservePullRequest(service, "task", "merged"))
	if stageOf(t, service) != "Done" {
		t.Fatal("a merged task did not end")
	}
}

func TestMovingOrCancellingStopsTheChecks(t *testing.T) {
	workflowOf := func(service *Service) string {
		workflows, _ := service.List()
		return workflows[0].ID
	}
	for name, stop := range map[string]func(*Service) error{
		"cancelled": func(service *Service) error { service.CancelChecks("task"); return nil },
		"moved": func(service *Service) error {
			return service.Place(Placement{TaskID: "task", WorkflowID: workflowOf(service), StageID: "review"})
		},
		"taken out": func(service *Service) error { return service.TakeOut("task") },
	} {
		t.Run(name, func(t *testing.T) {
			service, _, checks := guarded(t)
			finish(t, service, "Build", "Check")
			must(t, stop(service))
			select {
			case <-checks.stopped:
			case <-time.After(5 * time.Second):
				t.Fatal("the checks still run")
			}
			if lines := linesOf(t, service); !slices.Contains(lines, "Build>Build checks cancelled") || len(service.Checking()) != 0 {
				t.Fatalf("history = %q", lines)
			}
		})
	}
}

func TestChecksInterruptedByTheEndOfTheApplicationSaySo(t *testing.T) {
	service, _, checks := guarded(t)
	finish(t, service, "Build", "Check")
	StopChecks(service)
	<-checks.stopped
	must(t, UseChecks(service, checks))
	if lines := linesOf(t, service); lines[len(lines)-1] != "Build>Build checks interrupted" || stageOf(t, service) != "Build" {
		t.Fatalf("history = %q", lines)
	}
}

func TestClosingTheApplicationWaitsForTheChecksToStop(t *testing.T) {
	service, _, _ := guarded(t)
	checks := &slowChecks{}
	must(t, UseChecks(service, checks))
	for name, stopFirst := range map[string]func(){
		"running":           func() {},
		"already cancelled": func() { service.CancelChecks("task") },
	} {
		runs := checks.runs.Load()
		finish(t, service, "Build", "Check")
		checks.waitForRuns(t, runs+1)
		stopFirst()
		StopChecks(service)
		if checks.running.Load() != 0 {
			t.Fatalf("%s: the checks outlive the application", name)
		}
	}
}

func TestChecksThatDoNotStopDoNotKeepTheApplicationOpen(t *testing.T) {
	ended := make(chan struct{})
	runs := map[string]chan struct{}{"task": ended}
	if haveEnded(runs, time.Millisecond) {
		t.Fatal("checks that still run count as ended")
	}
	close(ended)
	if !haveEnded(runs, 5*time.Second) {
		t.Fatal("checks that ended count as running")
	}
}

func TestATaskArrivesInTheStageAsItIsOnceItsChecksPass(t *testing.T) {
	service, agents, checks := guarded(t)
	finish(t, service, "Build", "Check")
	changed(t, service, func(stages map[string]*Stage) {
		stages["check"].Name, stages["check"].Instruction = "Verify", "Run the new tests."
	})
	give(t, service, checks, CheckOutcome{Passed: true})
	if stageOf(t, service) != "Verify" || len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "Run the new tests.") {
		t.Fatalf("stage %q, told %+v", stageOf(t, service), agents.told)
	}
	if lines := linesOf(t, service); lines[len(lines)-1] != "Build>Verify agent passed" {
		t.Fatalf("history = %q", lines)
	}
}

func TestATaskGoesToTheUserWhoTookTheNextStageDuringTheChecks(t *testing.T) {
	service, agents, checks := guarded(t)
	finish(t, service, "Build", "Check")
	changed(t, service, func(stages map[string]*Stage) { stages["check"].Owner = OwnerHuman })
	give(t, service, checks, CheckOutcome{Passed: true})
	if standing, _ := Standing(service, "task"); standing.Stage.Name != "Check" || !standing.Stage.ForUser || len(agents.told) != 0 {
		t.Fatalf("standing = %+v, told %+v", standing, agents.told)
	}
}

func TestATaskStaysWhenItsNextStageIsDeletedDuringTheChecks(t *testing.T) {
	service, agents, checks := guarded(t)
	finish(t, service, "Build", "Check")
	workflows, _ := service.List()
	workflow := workflows[0]
	workflow.Stages = slices.DeleteFunc(workflow.Stages, func(stage Stage) bool { return stage.ID == "check" })
	workflow.Links = slices.DeleteFunc(workflow.Links, func(link Link) bool {
		return link.FromStageID == "check" || link.ToStageID == "check"
	})
	_, err := service.Save(workflow)
	must(t, err)
	give(t, service, checks, CheckOutcome{Passed: true})
	placements, err := service.Placements()
	must(t, err)
	if len(placements) != 1 || placements[0].StageID != "build" {
		t.Fatalf("placements = %+v, want the task in a stage that exists", placements)
	}
	if len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "“Check” is no longer in the workflow") {
		t.Fatalf("told %+v", agents.told)
	}
	if lines := linesOf(t, service); lines[len(lines)-1] != "Build>Build checks passed" {
		t.Fatalf("history = %q", lines)
	}
	finish(t, service, "Build", "Review")
	give(t, service, checks, CheckOutcome{Passed: true})
	if stageOf(t, service) != "Review" {
		t.Fatal("the task could not go on to another stage")
	}
}

func TestOnlyALinkMarkedAsAReturnNeedsNoChecks(t *testing.T) {
	stages := []Stage{
		{ID: "build", Owner: OwnerAgent, Entry: EntryCreated}, {ID: "review", Owner: OwnerAgent, Checks: true},
		{ID: "fix", Owner: OwnerAgent, Checks: true}, {ID: "approval", Owner: OwnerHuman, Entry: EntryPullRequestOpened}, {ID: "done", Final: true},
	}
	workflow := Workflow{Stages: stages, Links: []Link{
		{FromStageID: "build", ToStageID: "review"}, {FromStageID: "review", ToStageID: "build", Returns: true},
		{FromStageID: "review", ToStageID: "fix"}, {FromStageID: "fix", ToStageID: "review"}, {FromStageID: "fix", ToStageID: "done"},
		{FromStageID: "review", ToStageID: "approval"},
	}}
	for _, testCase := range []struct {
		from, to string
		want     bool
	}{
		{"review", "build", false}, {"review", "fix", true}, {"fix", "review", true}, {"fix", "done", true},
		// Without a link, as when a pull request opens.
		{"fix", "approval", true}, {"build", "review", false},
	} {
		from, _ := workflow.stage(testCase.from)
		to, _ := workflow.stage(testCase.to)
		if got := (place{workflow: workflow, stage: from}).mustCheck(to); got != testCase.want {
			t.Errorf("%s to %s: mustCheck = %v", testCase.from, testCase.to, got)
		}
	}
}

func TestAReviewWithChecksSendsBrokenWorkBack(t *testing.T) {
	service, _, _ := guarded(t)
	changed(t, service, func(stages map[string]*Stage) { stages["build"].Checks, stages["check"].Checks = false, true })
	finish(t, service, "Build", "Check")
	workflows, _ := service.List()
	workflow := workflows[0]
	for index, link := range workflow.Links {
		workflow.Links[index].Returns = link.FromStageID == "check" && link.ToStageID == "build"
	}
	_, err := service.Save(workflow)
	must(t, err)
	finish(t, service, "Check", "Build")
	if stage := stageOf(t, service); stage != "Build" || len(service.Checking()) != 0 {
		t.Fatalf("stage %q, checking %q, want the work sent back at once", stage, service.Checking())
	}
}

func TestThePullRequestOfAWorkingAgentWaitsForItsReport(t *testing.T) {
	service, agents, checks := guarded(t)
	must(t, ObservePullRequest(service, "task", ""))
	agents.busy = true
	must(t, ObservePullRequest(service, "task", "open"))
	if len(service.Checking()) != 0 {
		t.Fatal("the checks started while the agent works")
	}
	// Its turn ends without finishing the stage: the next reading moves it.
	agents.busy = false
	must(t, ObservePullRequest(service, "task", "open"))
	if len(service.Checking()) != 1 {
		t.Fatal("the pull request was forgotten")
	}
	// The agent finishes the stage after all: its report counts.
	_, err := Finish(service, "task", "Build", "Check", "Added a cart")
	must(t, err)
	give(t, service, checks, CheckOutcome{Passed: true})
	if standing, err := Standing(service, "task"); err != nil || standing.Stage.Name != "Check" || standing.Report != "Added a cart" {
		t.Fatalf("standing = %+v, %v", standing, err)
	}
}

func TestFailedChecksLeaveATaskToTheUserWhoHasIt(t *testing.T) {
	service, agents, checks := guarded(t)
	workflows, _ := service.List()
	must(t, service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "build", Owner: OwnerHuman}))
	must(t, ObservePullRequest(service, "task", ""))
	must(t, ObservePullRequest(service, "task", "open"))
	give(t, service, checks, CheckOutcome{Output: "broken"})
	if standing, _ := Standing(service, "task"); !standing.Stage.ForUser || standing.Stage.Name != "Build" || len(agents.told) != 0 {
		t.Fatalf("standing = %+v, told = %+v", standing, agents.told)
	}
}

func TestStoppingTheChecksOfATaskWaitsForTheirEnd(t *testing.T) {
	service, _, checks := guarded(t)
	StopChecksOf(service, "task")
	finish(t, service, "Build", "Check")
	StopChecksOf(service, "task")
	select {
	case <-checks.stopped:
	default:
		t.Fatal("the checks still run")
	}
}

func TestAnOpeningThatWaitedDoesNotBringATaskBack(t *testing.T) {
	service, agents, checks := guarded(t)
	changed(t, service, func(stages map[string]*Stage) { stages["review"].Entry = EntryPullRequestOpened })
	must(t, ObservePullRequest(service, "task", ""))
	agents.busy = true
	must(t, ObservePullRequest(service, "task", "open"))
	_, err := Finish(service, "task", "Build", "Check", "Added a cart")
	must(t, err)
	give(t, service, checks, CheckOutcome{Passed: true})
	agents.busy = false
	// Overdrive restarts before the next reading.
	service = NewService(service.repository, agents, service.settings, service.publisher)
	must(t, ObservePullRequest(service, "task", "open"))
	if stage := stageOf(t, service); stage != "Check" {
		t.Fatalf("stage %q, want where the agent sent the task", stage)
	}
}

func TestAStoppedTaskStaysStoppedWhenItsChecksFail(t *testing.T) {
	service, _, checks := guarded(t)
	changed(t, service, func(stages map[string]*Stage) { stages["build"].MaximumRounds = 1 })
	must(t, ObservePullRequest(service, "task", ""))
	for round := 0; round < 2; round++ {
		if standing, _ := Standing(service, "task"); standing.Stage.ForUser {
			break
		}
		finish(t, service, "Build", "Check")
		give(t, service, checks, CheckOutcome{Output: "broken"})
	}
	isStopped := func() bool {
		current, _, err := service.locate("task")
		must(t, err)
		return current.stopped
	}
	if !isStopped() {
		t.Fatal("the task was not stopped")
	}
	must(t, ObservePullRequest(service, "task", "open"))
	give(t, service, checks, CheckOutcome{Output: "broken"})
	if !isStopped() {
		t.Fatal("the task is no longer stopped")
	}
}

func TestFailedChecksLeaveTheOwnerToTheStage(t *testing.T) {
	service, _, checks := guarded(t)
	finish(t, service, "Build", "Check")
	give(t, service, checks, CheckOutcome{Output: "broken"})
	changed(t, service, func(stages map[string]*Stage) { stages["build"].Owner = OwnerHuman })
	if standing, _ := Standing(service, "task"); !standing.Stage.ForUser {
		t.Fatalf("standing = %+v, want the owner of the stage", standing)
	}
}

// slowChecks take a moment to stop, and tell when two of them run at once.
type slowChecks struct {
	running, overlaps, runs atomic.Int32
}

func (checks *slowChecks) Configured(string) (bool, error) { return true, nil }

func (checks *slowChecks) Run(ctx context.Context, _ string, _ WantedChecks) (CheckOutcome, error) {
	checks.runs.Add(1)
	if checks.running.Add(1) > 1 {
		checks.overlaps.Add(1)
	}
	<-ctx.Done()
	time.Sleep(50 * time.Millisecond)
	checks.running.Add(-1)
	return CheckOutcome{}, ctx.Err()
}

func (checks *slowChecks) waitForRuns(t *testing.T, runs int32) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); checks.runs.Load() < runs; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%d runs, want %d", checks.runs.Load(), runs)
		}
	}
}

func TestTheChecksOfATaskNeverOverlap(t *testing.T) {
	service, _, _ := guarded(t)
	checks := &slowChecks{}
	must(t, UseChecks(service, checks))
	finish(t, service, "Build", "Check")
	checks.waitForRuns(t, 1)
	service.CancelChecks("task")
	finish(t, service, "Build", "Check")
	checks.waitForRuns(t, 2)
	// Cancelled first, they are waited for all the same.
	service.CancelChecks("task")
	StopChecksOf(service, "task")()
	if checks.running.Load() != 0 || checks.overlaps.Load() != 0 || len(service.Checking()) != 0 {
		t.Fatalf("%d run, %d overlapped, checking %q", checks.running.Load(), checks.overlaps.Load(), service.Checking())
	}
	finish(t, service, "Build", "Check")
	checks.waitForRuns(t, 3)
	resume := StopChecksOf(service, "task")
	if len(service.Checking()) != 0 {
		t.Fatal("the checks still run")
	}
	resume()
	checks.waitForRuns(t, 4)
	StopChecksOf(service, "task")
}

func TestTheHistoryTellsWhichChecksRanOutsideTheSandbox(t *testing.T) {
	service, _, checks := guarded(t)
	for _, outcome := range []CheckOutcome{{Output: "broken"}, {Output: "broken", Unconfined: true}, {Passed: true, Unconfined: true}} {
		finish(t, service, "Build", "Check")
		give(t, service, checks, outcome)
		moves, err := service.Moves("task")
		must(t, err)
		if last := moves[len(moves)-1]; last.Unconfined != outcome.Unconfined {
			t.Errorf("%+v is recorded as %+v", outcome, last)
		}
	}
	if stageOf(t, service) != "Check" {
		t.Errorf("stage %q", stageOf(t, service))
	}
}
