package workflows

import "strings"

// Agents writes to the agents of the tasks for the user.
type Agents interface {
	// Runs reports whether the first agent of a task runs.
	Runs(taskID string) (bool, error)
	// TakesMessages reports whether that agent can be given one: some only take
	// them in their terminal.
	TakesMessages(taskID string) (bool, error)
	// Tell gives a message of the user to the first agent of a task, which
	// starts again with it when it does not run.
	Tell(instruction Instruction) error
	// TellAutomatically is Tell for a message nobody sends by hand, held back
	// while the user pauses automatic work.
	TellAutomatically(instruction Instruction) error
	// Rest tells how that agent rests, and whether it does: not while it works,
	// asks something, is being prepared, or leads others at work.
	Rest(taskID string) (Rest, bool)
	// Choice is how the first agent of a task runs.
	Choice(taskID string) (AgentChoice, error)
	// Busy reports whether that agent is in a turn, or asks the user something.
	Busy(taskID string) bool
	// MayWorkAlone returns why the agent cannot be given work nobody sends by
	// hand: the user stopped it, or pauses automatic work, a PausedError.
	MayWorkAlone(taskID string) error
	// Session is the last conversation of that agent; empty without one that
	// can be resumed.
	Session(taskID string) (Session, error)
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
	// SessionID is the conversation of the task to resume; empty for the last.
	SessionID string `json:"-"`
}

// AgentRuns reports whether the agent of a task runs, so the interface can
// ask before it resumes a costly conversation.
func (service *Service) AgentRuns(taskID string) (bool, error) {
	return service.agents.Runs(taskID)
}

// TakesMessages reports whether the agent of a task can be written to from the
// factory, so that the interface offers no field that always fails.
func (service *Service) TakesMessages(taskID string) (bool, error) {
	return service.agents.TakesMessages(taskID)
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
	current, found, err := service.locate(instruction.TaskID)
	if err != nil {
		return err
	}
	if !found {
		return service.agents.Tell(instruction)
	}
	if instruction.StageID == "" && isCommand(instruction.Message) {
		return service.agents.Tell(instruction)
	}
	instruction.Message = service.withFailures(current, instruction)
	if err := service.instructIn(current, instruction); err != nil {
		return err
	}
	return service.toldFailures(current.taskID)
}

// instructIn gives a message to the agent of the stage a task is in, or of the
// one it goes to with the message.
func (service *Service) instructIn(current place, instruction Instruction) error {
	if instruction.StageID != "" {
		return service.sendTo(current, instruction)
	}
	if next, held, owed, err := service.withOwed(current, instruction); err != nil || owed {
		if err != nil {
			return err
		}
		return service.deliverOwed(next, held)
	}
	// An agent held back when the task arrived has its conversation to start.
	wanted, err := service.conversationIn(current, nil, service.sessionOf(current.taskID))
	if err != nil {
		return err
	}
	if wanted.isOther() && !service.waitsToRestart(current) {
		// The report was in the instruction held back.
		history, err := service.repository.moves(current.taskID)
		if err != nil {
			return err
		}
		if arrival, found := lastArrival(history); found {
			instruction.Message = withReport(instruction.Message, arrival.FromStage, arrival.Report)
		}
	}
	return service.deliver(handOver{arrived: current, instruction: wanted.in(instruction), restarts: wanted.isOther()})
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
	added := step{by: MoverUser, session: service.sessionOf(current.taskID)}
	wanted, err := service.conversationIn(arrived, &current, added.session)
	if err != nil {
		return err
	}
	if err := service.deliver(handOver{arrived: arrived, instruction: wanted.in(instruction), restarts: wanted.isOther()}); err != nil {
		return err
	}
	_, err = service.moveTo(current, target, added)
	return err
}
