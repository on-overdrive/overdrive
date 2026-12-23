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
	// Choice is how the first agent of a task runs.
	Choice(taskID string) (AgentChoice, error)
	// Busy reports whether that agent is in a turn, or asks the user something.
	Busy(taskID string) bool
	// MayWorkAlone returns why the agent cannot be given work nobody sends by
	// hand: the user stopped it, or pauses automatic work.
	MayWorkAlone(taskID string) error
	// Switch restarts the agent of a task as chosen, on an instruction.
	Switch(instruction Instruction, choice AgentChoice) error
}

// Instruction is a message of the user for the agent of a task.
type Instruction struct {
	TaskID  string `json:"taskId"`
	Message string `json:"message"`
	// StartFresh gives it to a new session, for an agent that does not run.
	StartFresh bool `json:"startFresh"`
	// StageID is the stage the task goes to with the message, such as that of
	// the agent asked for changes; empty leaves the task where it is.
	StageID string `json:"stageId"`
}

// AgentRuns reports whether the agent of a task runs, so the interface can
// ask before it resumes a costly conversation.
func (service *Service) AgentRuns(taskID string) (bool, error) {
	return service.agents.Runs(taskID)
}

// Instruct sends a message of the user to the agent of a task: the one of
// its stage, when it has its own.
func (service *Service) Instruct(instruction Instruction) error {
	instruction.Message = strings.TrimSpace(instruction.Message)
	if instruction.Message == "" {
		return invalid("write a message first")
	}
	service.moving.Lock()
	defer service.moving.Unlock()
	current, found, err := locate(service.repository, instruction.TaskID)
	if err != nil {
		return err
	}
	if !found {
		return service.agents.Tell(instruction)
	}
	if instruction.StageID != "" {
		return service.sendTo(current, instruction)
	}
	if isCommand(instruction.Message) {
		return service.agents.Tell(instruction)
	}
	instruction.Message = current.withWayBack(instruction.Message)
	return service.deliver(current, instruction, false)
}

// sendTo gives a message to the agent of another stage, then puts the task
// there: a message that cannot be given leaves it where it is.
func (service *Service) sendTo(current place, instruction Instruction) error {
	target, found := current.workflow.stage(instruction.StageID)
	if !found {
		return invalid("this stage is not in the workflow")
	}
	arrived := current
	arrived.stage, arrived.owner = target, target.Owner
	if err := service.deliver(arrived, instruction, false); err != nil {
		return err
	}
	_, err := service.moveTo(current, target)
	return err
}
