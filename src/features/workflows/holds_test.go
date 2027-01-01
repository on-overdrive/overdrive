package workflows

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// clock moves the time of a service on.
func clock(service *Service) func(time.Duration) {
	now := time.Now()
	service.now, service.startedAt = func() time.Time { return now }, now
	return func(passed time.Duration) { now = now.Add(passed) }
}

func holdNow(t *testing.T, service *Service) HoldReason {
	t.Helper()
	holds, err := service.Holds()
	must(t, err)
	if len(holds) == 0 {
		return ""
	}
	return holds[0].Reason
}

func wantHold(t *testing.T, service *Service, want HoldReason) {
	t.Helper()
	if got := holdNow(t, service); got != want {
		t.Fatalf("hold = %q, want %q", got, want)
	}
}

// restarted is the service of the next start of the application.
func restarted(service *Service, agents *toldAgents) *Service {
	return NewService(service.repository, agents, service.settings, nil)
}

func TestAHandOverOutlivesTheApplication(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	finish(t, service, "Build", "Check")
	wantHold(t, service, "")

	service = restarted(service, agents)
	agents.busy, agents.stopped, agents.paused = false, true, errors.New("the agent does not run")
	service.watchHolds()
	wantHold(t, service, HoldStopped)
	if len(agents.told) != 0 {
		t.Fatalf("told = %+v without the user", agents.told)
	}
	must(t, service.Resume("task"))
	wantHold(t, service, "")
	if len(agents.switched) != 1 || agents.switched[0] != reviewer || !strings.Contains(agents.told[0].Message, "Run the tests.") {
		t.Fatalf("switched = %+v, told = %+v", agents.switched, agents.told)
	}
	if err := service.Resume("task"); err == nil {
		t.Fatal("a task was resumed twice")
	}
}

func TestAPausedTaskGoesOnByItselfOnce(t *testing.T) {
	for name, choice := range map[string]AgentChoice{"same agent": {}, "another agent": reviewer} {
		t.Run(name, func(t *testing.T) {
			service, agents := checkedBy(t, choice)
			agents.paused = PausedError{Reason: "the 5-hour usage is at 95%"}
			_, err := Move(service, "task", "Check", "", false)
			must(t, err)
			service.watchHolds()
			wantHold(t, service, HoldPaused)
			if len(agents.told) != 0 {
				t.Fatalf("told = %+v while paused", agents.told)
			}
			agents.paused = nil
			service.watchHolds()
			service.watchHolds()
			wantHold(t, service, "")
			if len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "Run the tests.") {
				t.Fatalf("told = %+v, want the instruction once", agents.told)
			}
		})
	}
}

func TestAPausedAgentTheUserStopsStaysStopped(t *testing.T) {
	service, agents := returned(t)
	agents.paused = PausedError{Reason: "paused"}
	_, err := Move(service, "task", "Check", "", false)
	must(t, err)
	agents.stopped, agents.paused = true, errors.New("the agent does not run")
	service.watchHolds()
	service.watchHolds()
	wantHold(t, service, HoldStopped)
	if len(agents.told) != 0 {
		t.Fatalf("told = %+v", agents.told)
	}
}

func TestAnInstructionThatCannotBeGivenIsKept(t *testing.T) {
	service, agents := returned(t)
	agents.refused = errors.New("it asks for a permission")
	_, err := Move(service, "task", "Check", "", false)
	must(t, err)
	holds, err := service.Holds()
	must(t, err)
	if len(holds) != 1 || holds[0].Reason != HoldNotTold || holds[0].Detail != "it asks for a permission" {
		t.Fatalf("holds = %+v", holds)
	}
	if err := service.Resume("task"); err == nil {
		t.Fatal("resumed an agent that cannot be told")
	}
	wantHold(t, service, HoldNotTold)
	agents.refused = nil
	must(t, service.Resume("task"))
	wantHold(t, service, "")
}

func TestAFailedResumeKeepsWhatTheNextAgentIsOwed(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.refused = errors.New("it cannot start")
	_, err := Move(service, "task", "Check", "", false)
	must(t, err)
	if err := service.Resume("task"); err == nil {
		t.Fatal("resumed an agent that cannot start")
	}
	agents.refused = nil
	must(t, service.Resume("task"))
	if len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "Run the tests.") {
		t.Fatalf("told = %+v", agents.told)
	}
}

func TestAnAgentThatRestsWithoutFinishingStalls(t *testing.T) {
	service, agents := returned(t)
	pass := clock(service)
	service.watchHolds()
	wantHold(t, service, "")

	pass(restLimit)
	agents.rest.InBackground = true
	service.watchHolds()
	wantHold(t, service, "")
	agents.rest = Rest{Since: service.now().Add(-time.Second)}
	service.watchHolds()
	wantHold(t, service, "")
	pass(restLimit)
	service.watchHolds()
	wantHold(t, service, HoldTurnEnded)

	must(t, service.Resume("task"))
	wantHold(t, service, "")
	if !strings.Contains(agents.told[0].Message, "still in the stage “Build”") {
		t.Fatalf("told = %+v", agents.told)
	}
	// The agent has a moment to start.
	service.watchHolds()
	wantHold(t, service, "")

	pass(restLimit)
	agents.stopped = true
	service.watchHolds()
	wantHold(t, service, HoldStopped)
	agents.busy = true
	ObserveAgentStatus(service, domain.AgentStatusChangedEvent{TaskID: "task", TerminalID: domain.AgentTerminalID("task"), Status: domain.TaskStatusRunning})
	agents.busy = false
	wantHold(t, service, "")
}

func TestOnlyTheStagesOfTheAgentsStall(t *testing.T) {
	service, _ := returned(t)
	pass := clock(service)
	for _, stage := range []string{"Review", "Done"} {
		_, err := Move(service, "task", stage, "", false)
		must(t, err)
		pass(time.Hour)
		service.watchHolds()
		wantHold(t, service, "")
	}
}

func TestATaskIsNotHeldOnceItMovesOrLeaves(t *testing.T) {
	for name, leave := range map[string]func(*Service) error{
		"moved":     func(service *Service) error { _, err := Move(service, "task", "Review", "", false); return err },
		"taken out": func(service *Service) error { return service.TakeOut("task") },
	} {
		service, _ := returned(t)
		clock(service)(time.Hour)
		service.watchHolds()
		wantHold(t, service, HoldTurnEnded)
		must(t, leave(service))
		if _, found, err := service.repository.hold("task"); found || err != nil {
			t.Fatalf("%s: still held, %v", name, err)
		}
	}
}

func TestChecksHoldNothingUntilTheyAreInterrupted(t *testing.T) {
	service, agents, checks := guarded(t)
	pass := clock(service)
	finish(t, service, "Build", "Check")
	pass(time.Hour)
	service.watchHolds()
	wantHold(t, service, "")
	StopChecks(service)
	<-checks.stopped

	service = restarted(service, agents)
	must(t, UseChecks(service, checks))
	wantHold(t, service, HoldInterrupted)
	must(t, service.Resume("task"))
	if !strings.Contains(agents.told[0].Message, "Finish this stage again") {
		t.Fatalf("told = %+v", agents.told)
	}
}

// The agent that finishes a stage is still in its turn when the next one is
// held back.
func TestAWorkingAgentKeepsWhatTheNextOneIsOwed(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy, agents.paused = true, PausedError{Reason: "paused"}
	_, err := Finish(service, "task", "Build", "Check", "Added a cart")
	must(t, err)
	service.watchHolds()
	ObserveAgentStatus(service, domain.AgentStatusChangedEvent{TaskID: "task", TerminalID: domain.AgentTerminalID("task"), Status: domain.TaskStatusRunning})
	wantHold(t, service, HoldPaused)

	endTurn(service, agents)
	agents.paused = nil
	service.watchHolds()
	wantHold(t, service, "")
	if len(agents.told) != 1 || !strings.Contains(agents.told[0].Message, "Run the tests.") || !strings.Contains(agents.told[0].Message, "Added a cart") {
		t.Fatalf("told = %+v", agents.told)
	}
}

func TestAHandOverTheEventMissedIsGivenOnce(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	finish(t, service, "Build", "Check")
	service = restarted(service, agents)
	agents.busy = false
	service.watchHolds()
	endTurn(service, agents)
	service.watchHolds()
	if len(agents.switched) != 1 || len(agents.told) != 1 || strings.Count(agents.told[0].Message, "Run the tests.") != 1 {
		t.Fatalf("switched = %+v, told = %+v", agents.switched, agents.told)
	}
}

func TestAMessageOfTheUserTakesAlongWhatIsOwed(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.refused = errors.New("it cannot start")
	_, err := Move(service, "task", "Check", "Added a cart", false)
	must(t, err)
	message := Instruction{TaskID: "task", Message: "Look at the prices"}
	if err := service.Instruct(message); err == nil {
		t.Fatal("told an agent that cannot start")
	}
	wantHold(t, service, HoldNotTold)
	agents.refused = nil
	must(t, service.Instruct(message))
	wantHold(t, service, "")
	for _, part := range []string{"Run the tests.", "Added a cart", "Look at the prices"} {
		if len(agents.told) != 1 || strings.Count(agents.told[0].Message, part) != 1 {
			t.Fatalf("told = %+v, want %q once", agents.told, part)
		}
	}
}

// movedAgents has something happen while an agent takes over.
type movedAgents struct {
	*toldAgents
	during func() error
}

func (agents movedAgents) Switch(instruction Instruction, choice AgentChoice) error {
	if err := agents.during(); err != nil {
		return err
	}
	return agents.toldAgents.Switch(instruction, choice)
}

func TestATaskMovedDuringATakeOverKeepsWhatItsNewStageOwes(t *testing.T) {
	for name, failure := range map[string]error{"taken over": nil, "failed": errors.New("it cannot start")} {
		service, agents := checkedBy(t, reviewer)
		changed(t, service, func(stages map[string]*Stage) { stages["build"].Instruction = "Fix the code." })
		agents.busy = true
		finish(t, service, "Build", "Check")
		service.agents = movedAgents{agents, func() error {
			agents.paused = PausedError{Reason: "paused"}
			_, err := Move(service, "task", "Build", "", false)
			must(t, err)
			return failure
		}}
		endTurn(service, agents)
		held, found, err := service.repository.hold("task")
		must(t, err)
		if !found || held.stageID != "build" || held.owed == nil || !strings.Contains(held.owed.Message, "Fix the code.") {
			t.Fatalf("%s: held = %+v, %v", name, held, found)
		}
	}
}
