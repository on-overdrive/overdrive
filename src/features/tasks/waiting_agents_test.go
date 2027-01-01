package tasks

import (
	"maps"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestWaitingAgentsCountsThoseThatAskUntilTheirTaskGoes(t *testing.T) {
	environment, taskID, agent := startedAgent(t)
	shell := taskID + ":agent-2"
	environment.orchestrator.SetAgentStatus(taskID, agent, domain.TaskStatusWaitingForInput)
	environment.orchestrator.SetAgentStatus(taskID, shell, domain.TaskStatusWaitingForInput)
	if waiting := environment.orchestrator.WaitingAgents(); !maps.Equal(waiting, map[string]int{taskID: 2}) {
		t.Fatalf("waiting = %v, want two agents", waiting)
	}
	environment.orchestrator.SetAgentStatus(taskID, shell, domain.TaskStatusRunning)
	if waiting := environment.orchestrator.WaitingAgents(); waiting[taskID] != 1 {
		t.Fatalf("waiting = %v, want one agent once the other was answered", waiting)
	}
	if err := environment.orchestrator.Delete(DeleteRequest{TaskID: taskID, Force: true}); err != nil {
		t.Fatal(err)
	}
	if waiting := environment.orchestrator.WaitingAgents(); len(waiting) != 0 {
		t.Fatalf("waiting = %v once the task is deleted", waiting)
	}
}
