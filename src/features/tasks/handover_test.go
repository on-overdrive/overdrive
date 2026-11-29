package tasks

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestAgentsTakenOverKeepTheirSessionAndStatusAndAreNotResumed(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Fix login", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	terminalID := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return len(environment.orchestrator.runningAgentsOf(task.ID)) == 1 })
	environment.orchestrator.SetAgentStatus(task.ID, terminalID, domain.TaskStatusRunning)
	if err := environment.orchestrator.SetAutoResume(true); err != nil {
		t.Fatal(err)
	}
	if err := environment.orchestrator.RememberRunningAgents(); err != nil {
		t.Fatal(err)
	}
	handover := environment.orchestrator.HandOver()

	for name, kept := range map[string]bool{"terminal found again": true, "terminal lost": false} {
		t.Run(name, func(t *testing.T) {
			// Each case starts from the state left by the application that quit.
			if err := environment.orchestrator.saveRunningAgents(); err != nil {
				t.Fatal(err)
			}
			next := NewOrchestrator(environment.orchestrator.dependencies)
			next.TakeOver(handover, map[string]bool{terminalID: kept})
			if err := next.RecoverAfterRestart(); err != nil {
				t.Fatal(err)
			}

			session := environment.sessions.all()[0]
			current, err := environment.repository.Find(task.ID)
			if err != nil {
				t.Fatal(err)
			}
			running := len(next.runningAgentsOf(task.ID))
			if kept && (session.EndedAt != nil || current.Status != domain.TaskStatusRunning || running != 1) {
				t.Fatalf("session ended %v, status %q, %d agents; want the agent followed", session.EndedAt, current.Status, running)
			}
			if !kept && (session.EndedAt == nil || current.Status != domain.TaskStatusIdle || running != 0) {
				t.Fatalf("session ended %v, status %q, %d agents; want the agent gone", session.EndedAt, current.Status, running)
			}
		})
	}
}
