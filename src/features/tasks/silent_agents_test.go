package tasks

import (
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

func statusOfAgent(orchestrator *Orchestrator, taskID string) domain.TaskStatus {
	return orchestrator.AgentStatuses(taskID)[domain.AgentTerminalID(taskID)]
}

func TestASilentAgentSaidToWorkIsSettled(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	orchestrator := environment.orchestrator
	orchestrator.SetAgentStatus(task.ID, "", domain.TaskStatusRunning)

	orchestrator.settleSilentAgents(time.Now().Add(silentAgentDelay / 2))
	if status := statusOfAgent(orchestrator, task.ID); status != domain.TaskStatusRunning {
		t.Fatalf("an agent working for a moment was settled: %s", status)
	}
	orchestrator.settleSilentAgents(time.Now().Add(2 * silentAgentDelay))
	if status := statusOfAgent(orchestrator, task.ID); status != domain.TaskStatusIdle {
		t.Fatalf("a silent agent is still said to work: %s", status)
	}
}

func TestAnAgentStillPrintingKeepsWorking(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	orchestrator := environment.orchestrator
	orchestrator.SetAgentStatus(task.ID, "", domain.TaskStatusRunning)
	settle(orchestrator, task.ID)

	orchestrator.ObserveOutput(domain.AgentTerminalID(task.ID), task.ID, []byte("✻ Thinking… (42s)"))
	orchestrator.settleSilentAgents(time.Now().Add(silentAgentDelay / 2))
	if status := statusOfAgent(orchestrator, task.ID); status != domain.TaskStatusRunning {
		t.Fatalf("an agent redrawing its spinner was settled: %s", status)
	}
}

func TestAWorkingStatusCarriedOverARestartIsSettledWhenSilent(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	orchestrator := environment.orchestrator
	terminalID := domain.AgentTerminalID(task.ID)
	// A handover sets the statuses without a time.
	orchestrator.mutex.Lock()
	orchestrator.agentStatuses[task.ID][terminalID] = domain.TaskStatusRunning
	delete(orchestrator.agentStatusSince[task.ID], terminalID)
	orchestrator.mutex.Unlock()

	orchestrator.settleSilentAgents(time.Now())
	if status := statusOfAgent(orchestrator, task.ID); status != domain.TaskStatusIdle {
		t.Fatalf("a silent agent carried over a restart is still said to work: %s", status)
	}
}

func TestAWorkingStatusWithoutATerminalIsSettled(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	orchestrator := environment.orchestrator
	orchestrator.SetDetectedAgent(task.ID, "closed-shell", "claude-code")
	orchestrator.SetAgentStatus(task.ID, "closed-shell", domain.TaskStatusRunning)

	orchestrator.settleSilentAgents(time.Now().Add(2 * silentAgentDelay))
	if status := orchestrator.AgentStatuses(task.ID)["closed-shell"]; status != domain.TaskStatusIdle {
		t.Fatalf("an agent without a terminal is still said to work: %s", status)
	}
}
