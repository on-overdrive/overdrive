package tasks

import (
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// readyTask creates a task and waits for its agent to run.
func readyTask(t *testing.T, environment testEnvironment) domain.Task {
	t.Helper()
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Babysat", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		return environment.publisher.has(domain.EventWorktreeCreationProgress + ":" + string(domain.WorktreeCreationStepReady))
	})
	return task
}

// settle makes the agent's status as old as a quiet agent's.
func settle(orchestrator *Orchestrator, taskID string) {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	for agentID := range orchestrator.agentStatusSince[taskID] {
		orchestrator.agentStatusSince[taskID][agentID] = time.Now().Add(-2 * agentQuietPeriod)
	}
}

func TestSendPromptPastesAtTheIdleAgentsPrompt(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	terminalID := domain.AgentTerminalID(task.ID)

	if delivered, err := environment.orchestrator.SendPrompt(task.ID, "fix the lint"); err != nil || delivered {
		t.Fatalf("an agent that only just started got the prompt: %v, %v", delivered, err)
	}
	settle(environment.orchestrator, task.ID)
	delivered, err := environment.orchestrator.SendPrompt(task.ID, "fix the lint\nthen push")
	if err != nil || !delivered {
		t.Fatalf("SendPrompt() = %v, %v", delivered, err)
	}
	if written := environment.terminals.written[terminalID]; written != pasteStart+"fix the lint\nthen push"+pasteEnd+"\r" {
		t.Fatalf("written = %q", written)
	}
}

func TestSendPromptWaitsForAWorkingAgent(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	environment.orchestrator.SetAgentStatus(task.ID, "", domain.TaskStatusRunning)
	settle(environment.orchestrator, task.ID)

	if delivered, err := environment.orchestrator.SendPrompt(task.ID, "fix the lint"); err != nil || delivered {
		t.Fatalf("a working agent got the prompt: %v, %v", delivered, err)
	}
	if written := environment.terminals.written; len(written) != 0 {
		t.Fatalf("written = %q", written)
	}
}

func TestSendPromptResumesAStoppedAgentFirst(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	terminalID := domain.AgentTerminalID(task.ID)
	_ = environment.terminals.Close(terminalID)
	started := len(environment.terminals.startedTerminals())

	if delivered, err := environment.orchestrator.SendPrompt(task.ID, "fix the lint"); err != nil || delivered {
		t.Fatalf("SendPrompt() = %v, %v, want the agent resumed and the prompt kept", delivered, err)
	}
	if len(environment.terminals.startedTerminals()) != started+1 || !environment.terminals.IsRunning(terminalID) {
		t.Fatal("the stopped agent was not resumed")
	}
}
