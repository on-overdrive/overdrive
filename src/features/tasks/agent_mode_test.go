package tasks

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

// startedAgent runs an agent in the mode of its options.
func startedAgent(t *testing.T) (testEnvironment, string, string) {
	t.Helper()
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Modes", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.orchestrator.RunningSession(agent) != "" })
	return environment, task.ID, agent
}

// resumed stops the agent, then resumes it as the application does.
func resumed(t *testing.T, environment testEnvironment, taskID string, agent string) domain.AgentSession {
	t.Helper()
	_ = environment.terminals.Close(agent)
	environment.orchestrator.ObserveExit(agent, taskID, 0)
	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: taskID, TerminalID: agent, Resume: true}); err != nil {
		t.Fatal(err)
	}
	return environment.sessions.all()[0]
}

func TestAChosenModeIsKeptAndFollowsTheAgent(t *testing.T) {
	environment, taskID, agent := startedAgent(t)
	exitWhenClosed(environment, taskID, agent)
	if err := environment.orchestrator.RestartAgent(AgentStartRequest{TaskID: taskID, TerminalID: agent, Mode: "plan"}); err != nil {
		t.Fatal(err)
	}
	if sessions := environment.sessions.all(); len(sessions) != 1 || sessions[0].Mode != "plan" || !sessions[0].ModeChosen {
		t.Fatalf("sessions = %+v, want the same one in the plan mode", sessions)
	}
	if session := resumed(t, environment, taskID, agent); session.Mode != "plan" {
		t.Fatalf("mode = %q once resumed, want plan", session.Mode)
	}

	// The user approved the plan.
	environment.orchestrator.RecordAgentMode(taskID, agent, "auto")
	if session := resumed(t, environment, taskID, agent); session.Mode != "auto" {
		t.Fatalf("mode = %q once resumed, want the one the agent went on in", session.Mode)
	}
}

func TestAModeNobodyChoseFollowsTheOptions(t *testing.T) {
	environment, taskID, agent := startedAgent(t)
	environment.orchestrator.RecordAgentMode(taskID, agent, "plan")
	if mode := environment.sessions.all()[0].Mode; mode != "plan" {
		t.Fatalf("mode = %q, want the reported one", mode)
	}
	environment.orchestrator.RecordAgentMode(taskID, agent, "unknown")
	if mode := environment.sessions.all()[0].Mode; mode != "plan" {
		t.Fatalf("mode = %q after an unknown report, want plan", mode)
	}
	if session := resumed(t, environment, taskID, agent); session.Mode != "default" || session.ModeChosen {
		t.Fatalf("session = %+v, want the mode of the options", session)
	}
}
