package tasks

import (
	"errors"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

// recordingFactory records the tasks that enter it, and whether their agent
// already ran.
type recordingFactory struct {
	terminals *fakeTerminals
	entered   map[string]FactoryStage
	agent     AgentStartRequest
	late      bool
	problem   error
}

func (factory *recordingFactory) Enter(taskID string, stage FactoryStage, agent AgentStartRequest) error {
	factory.late = factory.late || factory.terminals.IsRunning(domain.AgentTerminalID(taskID))
	factory.entered[taskID], factory.agent = stage, agent
	return factory.problem
}

func TestATaskOfTheFactoryIsInItsStageBeforeItsAgentStarts(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	factory := &recordingFactory{terminals: environment.terminals, entered: map[string]FactoryStage{}}
	environment.orchestrator.dependencies.Factory = factory
	stage := FactoryStage{WorkflowID: "simple", StageID: "build"}

	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Built", ProviderIdentifier: "claude-code", Model: "sonnet", Mode: "plan", FactoryStage: &stage})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })
	if factory.late || factory.entered[task.ID] != stage || factory.agent.Choice.Model != "sonnet" || factory.agent.Mode != "plan" {
		t.Fatalf("factory = %+v", factory)
	}

	elsewhere, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Elsewhere", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	if _, entered := factory.entered[elsewhere.ID]; entered {
		t.Fatal("a task made elsewhere entered the factory")
	}
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(elsewhere.ID)) })
}

func TestATaskTheFactoryRefusesIsNotCreated(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	environment.orchestrator.dependencies.Factory = &recordingFactory{
		terminals: environment.terminals, entered: map[string]FactoryStage{}, problem: errors.New("closed"),
	}
	_, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Built", ProviderIdentifier: "claude-code", FactoryStage: &FactoryStage{}})
	if tasks, _ := environment.repository.List(); err == nil || len(tasks) != 0 {
		t.Fatalf("error = %v, tasks = %+v", err, tasks)
	}
}

type recordingChecks struct{ stopped, resumed []string }

func (checks *recordingChecks) Stop(taskID string) func() {
	checks.stopped = append(checks.stopped, taskID)
	return func() { checks.resumed = append(checks.resumed, taskID) }
}

func TestDeletingATaskStopsItsChecks(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	checks := &recordingChecks{}
	environment.orchestrator.dependencies.Checks = checks
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Built", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })
	environment.worktrees.removalFailure = errors.New("uncommitted files")
	if err := environment.orchestrator.Delete(DeleteRequest{TaskID: task.ID}); err == nil || len(checks.resumed) != 1 {
		t.Fatalf("error = %v, resumed = %q, want the checks of a task that stays to go on", err, checks.resumed)
	}
	environment.worktrees.missing = true
	if err := environment.orchestrator.Delete(DeleteRequest{TaskID: task.ID}); err == nil || len(checks.resumed) != 1 {
		t.Fatalf("error = %v, resumed = %q, want no checks without a worktree", err, checks.resumed)
	}
	environment.worktrees.missing, environment.worktrees.removalFailure = false, nil
	if err := environment.orchestrator.Delete(DeleteRequest{TaskID: task.ID}); err != nil {
		t.Fatal(err)
	}
	if len(checks.stopped) != 3 || checks.stopped[2] != task.ID || len(checks.resumed) != 1 {
		t.Fatalf("stopped = %q, resumed = %q", checks.stopped, checks.resumed)
	}
}
