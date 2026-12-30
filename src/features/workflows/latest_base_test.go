package workflows

import (
	"strings"
	"testing"
)

// based is guarded with the latest base to bring in too.
func based(t *testing.T, change func(*Stage)) (*Service, *toldAgents, *heldChecks) {
	t.Helper()
	service, agents, checks := guarded(t)
	changed(t, service, func(stages map[string]*Stage) {
		stages["build"].LatestBase = true
		change(stages["build"])
	})
	return service, agents, checks
}

func lastMove(t *testing.T, service *Service) TaskMove {
	t.Helper()
	moves, err := service.Moves("task")
	must(t, err)
	return moves[len(moves)-1]
}

func TestTheNextAgentHearsOfTheMergedBase(t *testing.T) {
	for name, step := range map[string]BaseStep{
		"did not push that merge": {Unpushed: true}, "and pushed that merge": {}, "did not answer": {Unconfirmed: true},
	} {
		step.Result, step.Branch = BaseMerged, "origin/main"
		service, agents, checks := based(t, func(*Stage) {})
		if standing := finish(t, service, "Build", "Check"); !strings.Contains(standing.Advice, "latest base") {
			t.Fatalf("advice = %q", standing.Advice)
		}
		give(t, service, checks, CheckOutcome{Passed: true, Base: &step})
		if message := agents.told[0].Message; !strings.Contains(message, "Overdrive merged the latest “origin/main”") || !strings.Contains(message, name) {
			t.Fatalf("message = %q", message)
		}
		if move := lastMove(t, service); move.Base == nil || move.Base.Branch != "origin/main" || move.Checks != CheckPassed || move.ToStage != "Check" {
			t.Fatalf("move = %+v", move)
		}
	}
}

func TestABranchThatCannotTakeItsBaseGoesBackToTheAgent(t *testing.T) {
	cases := map[string]struct {
		base BaseStep
		told string
	}{
		"conflicts": {BaseStep{Result: BaseConflicts, Branch: "origin/main", Files: []string{"cart.go"}}, "- cart.go"},
		"blocked":   {BaseStep{Result: BaseBlocked, Branch: "origin/main"}, "Commit your work"},
		"unknown":   {BaseStep{Result: BaseUnknown}, "could not be read"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			service, agents, checks := based(t, func(stage *Stage) { stage.MaximumRounds = 1 })
			finish(t, service, "Build", "Check")
			give(t, service, checks, CheckOutcome{Base: &testCase.base})
			if stageOf(t, service) != "Build" {
				t.Fatal("the task moved on")
			}
			// The first arrival and this return make two rounds.
			if move := lastMove(t, service); move.Checks != "" || move.Base.Result != testCase.base.Result || !move.Stopped || len(agents.told) != 0 {
				t.Fatalf("move = %+v, told = %+v", move, agents.told)
			}

			service, agents, checks = based(t, func(*Stage) {})
			finish(t, service, "Build", "Check")
			give(t, service, checks, CheckOutcome{Base: &testCase.base})
			if len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, testCase.told) {
				t.Fatalf("told = %+v", agents.told)
			}
		})
	}
}

func TestTheBaseComesInWithoutChecks(t *testing.T) {
	cases := map[string]struct {
		asks bool
		want CheckResult
	}{"not asked for": {false, ""}, "without a command": {true, CheckMissing}}
	for name, testCase := range cases {
		service, _, checks := based(t, func(stage *Stage) { stage.Checks = testCase.asks })
		checks.missing = true
		finish(t, service, "Build", "Check")
		give(t, service, checks, CheckOutcome{Passed: true, Base: &BaseStep{Result: BaseUpToDate, Branch: "main"}})
		if move := lastMove(t, service); move.ToStage != "Check" || move.Checks != testCase.want {
			t.Fatalf("%s: move = %+v", name, move)
		}
		if checks.wanted != (WantedChecks{LatestBase: true}) {
			t.Fatalf("%s: wanted = %+v", name, checks.wanted)
		}
	}
}

func TestFailedChecksTellOfTheMergeBeforeThem(t *testing.T) {
	service, agents, checks := based(t, func(*Stage) {})
	finish(t, service, "Build", "Check")
	give(t, service, checks, CheckOutcome{Output: "2 tests failed", Base: &BaseStep{Result: BaseMerged, Branch: "origin/main", Unpushed: true}})
	if message := agents.told[0].Message; !strings.Contains(message, "2 tests failed") || !strings.Contains(message, "Overdrive merged the latest") {
		t.Fatalf("message = %q", message)
	}
}

func TestTheChecksKnowOfAnOpenPullRequest(t *testing.T) {
	for state, want := range map[string]bool{"": false, "open": true, "draft": true, "closed": false} {
		service, _, checks := based(t, func(*Stage) {})
		must(t, service.repository.savePullRequestState("task", state))
		finish(t, service, "Build", "Check")
		give(t, service, checks, CheckOutcome{Passed: true})
		if checks.wanted.PullRequest != want {
			t.Fatalf("%q: wanted = %+v", state, checks.wanted)
		}
	}
}

// Its state is saved only once the agent ends its turn.
func TestTheChecksKnowOfAPullRequestTheAgentJustOpened(t *testing.T) {
	service, agents, checks := based(t, func(*Stage) {})
	must(t, ObservePullRequest(service, "task", ""))
	agents.busy = true
	must(t, ObservePullRequest(service, "task", "open"))
	finish(t, service, "Build", "Check")
	give(t, service, checks, CheckOutcome{Passed: true})
	if !checks.wanted.PullRequest {
		t.Fatalf("wanted = %+v", checks.wanted)
	}
}

func TestAPullRequestClosedDuringTheTurnCountsNoMore(t *testing.T) {
	for _, closed := range []string{"closed", ""} {
		service, agents, checks := based(t, func(*Stage) {})
		must(t, ObservePullRequest(service, "task", closed))
		agents.busy = true
		must(t, ObservePullRequest(service, "task", "open"))
		must(t, ObservePullRequest(service, "task", closed))
		finish(t, service, "Build", "Check")
		give(t, service, checks, CheckOutcome{Passed: true})
		if checks.wanted.PullRequest {
			t.Fatalf("%q: wanted = %+v", closed, checks.wanted)
		}
	}
}
