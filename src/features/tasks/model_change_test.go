package tasks

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestARunningAgentGoesOnWithAnotherModel(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Model", ProviderIdentifier: "claude-code"})
	agentTerminal := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return len(environment.orchestrator.runningAgentsOf(task.ID)) == 1 })
	environment.terminals.mutex.Lock()
	environment.terminals.closed = func(terminalID string) {
		environment.orchestrator.ObserveExit(terminalID, task.ID, stoppedExitCode)
	}
	environment.terminals.mutex.Unlock()
	environment.orchestrator.SetAgentStatus(task.ID, agentTerminal, domain.TaskStatusRunning)

	change := ModelChange{TaskID: task.ID, Model: "sonnet", Effort: "low"}
	if err := environment.orchestrator.ChangeModel(change); err != nil {
		t.Fatal(err)
	}
	started := environment.terminals.startedTerminals()
	last := started[len(started)-1]
	if len(started) != 2 || last.Environment["MODEL"] != "sonnet" || !environment.terminals.IsRunning(agentTerminal) {
		t.Fatalf("restarted = %d, environment %v", len(started), last.Environment)
	}
	if last.Command[1] != "--resume" {
		t.Fatalf("command = %v, want the conversation resumed", last.Command)
	}
	session, _ := environment.sessions.LatestForAgent(task.ID, agentTerminal)
	if session.Choice != (domain.ModelChoice{Model: "sonnet", Effort: "low"}) || session.EndedAt != nil {
		t.Fatalf("session = %+v", session)
	}
}

func TestAStoppedAgentTakesTheModelWhenItStartsAgain(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Model", ProviderIdentifier: "claude-code"})
	agentTerminal := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agentTerminal) })
	_ = environment.terminals.Close(agentTerminal)
	environment.orchestrator.ObserveExit(agentTerminal, task.ID, 0)

	if err := environment.orchestrator.ChangeModel(ModelChange{TaskID: task.ID, Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if environment.terminals.IsRunning(agentTerminal) {
		t.Fatal("a stopped agent started")
	}
	if err := environment.orchestrator.Resume(task.ID); err != nil {
		t.Fatal(err)
	}
	started := environment.terminals.startedTerminals()
	if model := started[len(started)-1].Environment["MODEL"]; model != "sonnet" {
		t.Fatalf("model = %q", model)
	}
	if err := environment.orchestrator.ChangeModel(ModelChange{TaskID: task.ID, TerminalID: "other:agent", Model: "sonnet"}); err == nil {
		t.Fatal("the agent of another task took a model")
	}
}
