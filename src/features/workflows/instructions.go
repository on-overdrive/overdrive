package workflows

import "strings"

// Agents writes to the agents of the tasks for the user.
type Agents interface {
	// Runs reports whether the first agent of a task runs.
	Runs(taskID string) (bool, error)
	// Tell gives a message of the user to the first agent of a task, which
	// starts again with it when it does not run.
	Tell(instruction Instruction) error
	// TellAutomatically is Tell for a message nobody sends by hand, held back
	// while the user pauses automatic work.
	TellAutomatically(instruction Instruction) error
}

// Instruction is a message of the user for the agent of a task.
type Instruction struct {
	TaskID  string `json:"taskId"`
	Message string `json:"message"`
	// StartFresh gives it to a new session, for an agent that does not run.
	StartFresh bool `json:"startFresh"`
}

// AgentRuns reports whether the agent of a task runs, so the interface can
// ask before it resumes a costly conversation.
func (service *Service) AgentRuns(taskID string) (bool, error) {
	return service.agents.Runs(taskID)
}

// Instruct sends a message of the user to the agent of a task.
func (service *Service) Instruct(instruction Instruction) error {
	instruction.Message = strings.TrimSpace(instruction.Message)
	if instruction.Message == "" {
		return invalid("write a message first")
	}
	instruction.Message = service.withWayBack(instruction)
	return service.agents.Tell(instruction)
}
