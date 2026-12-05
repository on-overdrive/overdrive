package tasks

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestWorkingAgentsCountsOnlyTheAgentsAtWork(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	orchestrator := environment.orchestrator
	statuses := []struct {
		agentID string
		status  domain.TaskStatus
	}{
		{"first", domain.TaskStatusRunning},
		{"second", domain.TaskStatusWaitingForInput},
		{"third", domain.TaskStatusCompleted},
		{"fourth", domain.TaskStatusRunning},
	}
	for _, agent := range statuses {
		orchestrator.SetAgentStatus(task.ID, agent.agentID, agent.status)
	}
	if working := orchestrator.WorkingAgents(); working != 2 {
		t.Fatalf("working agents = %d, want 2", working)
	}
	orchestrator.SetAgentStatus(task.ID, "first", domain.TaskStatusCompleted)
	orchestrator.SetAgentStatus(task.ID, "fourth", domain.TaskStatusIdle)
	if working := orchestrator.WorkingAgents(); working != 0 {
		t.Fatalf("working agents = %d once done, want 0", working)
	}
}
