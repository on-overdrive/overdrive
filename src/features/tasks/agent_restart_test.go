package tasks

import (
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// exitWhenClosed reports the exit of an agent once its terminal is closed, as
// the terminals do after the process ends.
func exitWhenClosed(environment testEnvironment, taskID string, terminalID string) {
	go func() {
		for environment.terminals.IsRunning(terminalID) {
			time.Sleep(time.Millisecond)
		}
		environment.orchestrator.ObserveExit(terminalID, taskID, stoppedExitCode)
	}()
}

func TestRestartingAnAgentInASandboxResumesItsSessionThere(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Sandbox me", ProviderIdentifier: "claude-code"})
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agent) })
	if sessions := environment.sessions.all(); len(sessions) != 1 || sessions[0].Sandbox != domain.SandboxChoiceOff {
		t.Fatalf("sessions = %+v, want one run out of the sandbox", sessions)
	}

	exitWhenClosed(environment, task.ID, agent)
	if err := environment.orchestrator.RestartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: agent, Sandbox: domain.SandboxChoiceOn}); err != nil {
		t.Fatal(err)
	}

	sessions := environment.sessions.all()
	if len(sessions) != 1 || sessions[0].Sandbox != domain.SandboxChoiceOn || sessions[0].EndedAt != nil {
		t.Fatalf("sessions = %+v, want the same session running in the sandbox", sessions)
	}
	if environment.orchestrator.RunningSession(agent) != sessions[0].ID {
		t.Fatal("the restarted agent is not recorded as running")
	}
	started := environment.terminals.startedTerminals()
	if last := started[len(started)-1]; len(last.Command) < 2 || last.Command[1] != "--resume" {
		t.Fatalf("command = %q, want a resume", last.Command)
	}
}

func TestAResumedSessionKeepsItsSandbox(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Keep it", ProviderIdentifier: "claude-code"})
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agent) })
	exitWhenClosed(environment, task.ID, agent)
	if err := environment.orchestrator.RestartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: agent, Sandbox: domain.SandboxChoiceOn}); err != nil {
		t.Fatal(err)
	}
	_ = environment.terminals.Close(agent)
	environment.orchestrator.ObserveExit(agent, task.ID, 0)

	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: agent, Resume: true}); err != nil {
		t.Fatal(err)
	}

	if sessions := environment.sessions.all(); len(sessions) != 1 || sessions[0].Sandbox != domain.SandboxChoiceOn {
		t.Fatalf("sessions = %+v, want the sandbox kept", sessions)
	}
}

func TestRestartingAnAgentInAnotherModeKeepsTheModelItRunsWith(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	agents := &recordingAgents{}
	environment.orchestrator.dependencies.Agents = agents
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Switch mode", ProviderIdentifier: "claude-code", Model: "opus"})
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agent) })

	exitWhenClosed(environment, task.ID, agent)
	request := AgentStartRequest{TaskID: task.ID, TerminalID: agent, Mode: "auto", Model: "claude-haiku-5-5", Effort: "low"}
	if err := environment.orchestrator.RestartAgent(request); err != nil {
		t.Fatal(err)
	}
	last := agents.specifications[len(agents.specifications)-1]
	if last.Choice != (domain.ModelChoice{Model: "claude-haiku-5-5", Effort: "low"}) || last.Mode != "auto" {
		t.Fatalf("specification = %+v, want the model the agent ran with, in auto mode", last)
	}
}
