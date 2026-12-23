package tasks

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestSwitchingAgentsHandsTheWorkOverAndBack(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	agents := &recordingAgents{}
	environment.orchestrator.dependencies.Agents = agents
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Review me", ProviderIdentifier: "claude-code", Model: "sonnet", Mode: "plan"})
	terminal := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.orchestrator.RunningSession(terminal) != "" })
	if first := agents.specifications[0]; first.Mode != "plan" {
		t.Fatalf("specification = %+v, want the mode chosen for the task", first)
	}
	change := func(provider string, choice domain.ModelChoice) AgentSpecification {
		t.Helper()
		exitWhenClosed(environment, task.ID, terminal)
		if err := environment.orchestrator.switchAgent(AgentStartRequest{TaskID: task.ID, ProviderIdentifier: provider, Prompt: "Check it", Choice: choice}); err != nil {
			t.Fatal(err)
		}
		return agents.specifications[len(agents.specifications)-1]
	}

	if last := change("claude-code", domain.ModelChoice{Effort: "max"}); last.Prompt != "Check it" || last.Choice != (domain.ModelChoice{Effort: "max"}) || last.Mode != "" {
		t.Fatalf("specification = %+v, want the same session set up another way", last)
	}
	if sessions := environment.sessions.all(); len(sessions) != 1 || sessions[0].Choice.Effort != "max" {
		t.Fatalf("sessions = %+v, want one that resumes as it now runs", sessions)
	}
	if last := change("codex", domain.ModelChoice{}); !strings.HasPrefix(last.Prompt, "Take over") || !strings.HasSuffix(last.Prompt, "Check it") {
		t.Fatalf("prompt = %q", last.Prompt)
	}
	change("claude-code", domain.ModelChoice{Model: "sonnet"})
	sessions := environment.sessions.all()
	if len(sessions) != 2 || environment.orchestrator.RunningSession(terminal) != sessions[0].ID {
		t.Fatalf("sessions = %+v, want the first one resumed", sessions)
	}
	if err := environment.orchestrator.switchAgent(AgentStartRequest{TaskID: task.ID, ProviderIdentifier: "silent", Prompt: "Check it"}); err == nil || !environment.terminals.IsRunning(terminal) {
		t.Fatal("an agent without prompt must be refused before the running one stops")
	}
}
