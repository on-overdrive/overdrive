package workflows

import (
	"cmp"
	"errors"
	"log/slog"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// AgentChoice is the agent that works in a stage, and how it runs; empty for
// the agent of the task, as it started.
type AgentChoice struct {
	ProviderIdentifier string `json:"providerIdentifier"`
	Model              string `json:"model"`
	Effort             string `json:"effort"`
	// Mode is the permission mode.
	Mode string `json:"mode"`
}

// over completes a choice with how the agent of the task runs on its own,
// which says nothing of another agent.
func (choice AgentChoice) over(own AgentChoice) AgentChoice {
	switch choice.ProviderIdentifier {
	case "":
		return own
	case own.ProviderIdentifier:
		return AgentChoice{
			ProviderIdentifier: own.ProviderIdentifier,
			Model:              cmp.Or(choice.Model, own.Model),
			Effort:             cmp.Or(choice.Effort, own.Effort),
			Mode:               cmp.Or(choice.Mode, own.Mode),
		}
	default:
		return choice
	}
}

// taskAgent is how the agent of a task runs.
type taskAgent struct {
	// own is how it ran before a stage changed it.
	own AgentChoice
	// current is how it runs now.
	current AgentChoice
}

// handOver is the work of a stage waiting for the agent of the stage before
// to end its turn.
type handOver struct {
	arrived     place
	instruction Instruction
	automatic   bool
	// restarts tells that the agent changes conversation, even set up the same.
	restarts bool
}

// ObserveAgentStatus hands a task over to the agent of its stage, once the
// previous one ends its turn.
func ObserveAgentStatus(service *Service, change domain.AgentStatusChangedEvent) {
	if change.TerminalID != domain.AgentTerminalID(change.TaskID) {
		return
	}
	if service.agents.Busy(change.TaskID) {
		if err := service.releaseWorking(change.TaskID); err != nil {
			slog.Error("releasing a task whose agent works", "task", change.TaskID, "error", err)
		}
		return
	}
	service.followTestsAfterTurn(change.TaskID)
	next, found := service.takeWaiting(change.TaskID)
	if !found || !service.isStill(next.arrived) {
		return
	}
	if err := service.handOver(next); err != nil {
		slog.Warn("handing a task over to the agent of its stage", "task", change.TaskID, "error", err)
		service.holdBackThere(next, err)
		service.announce(next.arrived, failures.Text(err))
	}
}

// deliver gives an instruction to the agent that works where the task is,
// which takes over from the previous one between two turns.
func (service *Service) deliver(next handOver) error {
	arrived, instruction, automatic := next.arrived, next.instruction, next.automatic
	changes, err := service.changesAgent(arrived)
	if err != nil {
		return err
	}
	if !changes && !next.restarts && !service.waitsToRestart(arrived) {
		// A task that came back before its agent changed keeps it.
		service.takeWaiting(arrived.taskID)
		service.touch(arrived.taskID)
		tell := service.agents.Tell
		if automatic {
			tell = service.agents.TellAutomatically
		}
		if err := tell(instruction); err != nil {
			return err
		}
		return service.releaseIn(arrived)
	}
	if automatic {
		if err := service.agents.MayWorkAlone(arrived.taskID); err != nil {
			return err
		}
	}
	// Waiting first, then looking: a turn that ends meanwhile is not missed.
	if err := service.wait(next); err != nil {
		return err
	}
	if service.agents.Busy(arrived.taskID) {
		return nil
	}
	if next, found := service.takeWaiting(arrived.taskID); found {
		return service.handOver(next)
	}
	return nil
}

// isStill reports whether a task is where it arrived: the user may have moved
// it before its agent ended its turn.
func (service *Service) isStill(arrived place) bool {
	service.moving.Lock()
	defer service.moving.Unlock()
	current, err := service.located(arrived.taskID)
	return err == nil && current.isAt(arrived)
}

func (service *Service) handOver(next handOver) error {
	taskID := next.arrived.taskID
	if next.automatic {
		if err := service.agents.MayWorkAlone(taskID); err != nil {
			return err
		}
	}
	agent, err := service.agentOf(taskID)
	if err != nil {
		return err
	}
	wanted := next.arrived.agentOver(agent)
	service.touch(taskID)
	if err := service.agents.Switch(next.instruction, wanted); err != nil {
		return err
	}
	return errors.Join(service.repository.saveAgent(taskID, taskAgent{own: agent.own, current: wanted}), service.releaseIn(next.arrived))
}

// changesAgent reports whether the stage of a task wants another agent than
// the one that runs, or the same one set up another way.
func (service *Service) changesAgent(arrived place) (bool, error) {
	agent, err := service.agentOf(arrived.taskID)
	return err == nil && arrived.agentOver(agent) != agent.current, err
}

// agentOver is the agent that works where the task is: in a stage of the
// user and at the end, the one that worked last.
func (current place) agentOver(agent taskAgent) AgentChoice {
	if current.forUser() || current.stage.Final {
		return agent.current
	}
	return current.stage.Agent.over(agent.own)
}

func (service *Service) agentOf(taskID string) (taskAgent, error) {
	running, err := service.agents.Choice(taskID)
	if err != nil {
		return taskAgent{}, err
	}
	agent, found, err := service.repository.agent(taskID)
	if err != nil || !found {
		return taskAgent{own: running, current: running}, err
	}
	if agent.current.ProviderIdentifier != running.ProviderIdentifier {
		// The user started another agent meanwhile.
		agent.current = running
	}
	return agent, nil
}

// wait keeps an instruction for the end of the turn, with those already
// waiting for the same stage. The database holds it, so it outlives Overdrive.
func (service *Service) wait(next handOver) error {
	service.waitingMutex.Lock()
	defer service.waitingMutex.Unlock()
	earlier, found, err := service.waitingFor(next.arrived.taskID)
	if err != nil {
		return err
	}
	if found && earlier.arrived.stage.ID == next.arrived.stage.ID {
		next.instruction.Message = earlier.instruction.Message + "\n\n" + next.instruction.Message
		next.instruction.StartFresh = next.instruction.StartFresh || earlier.instruction.StartFresh
		next.instruction.SessionID = cmp.Or(next.instruction.SessionID, earlier.instruction.SessionID)
		next.automatic = next.automatic && earlier.automatic
		next.restarts = next.restarts || earlier.restarts
	}
	return service.repository.saveHold(holdOf(next, HoldHandOver, service.now()))
}

// waitsToRestart reports whether the agent of a stage waits to work there in
// another conversation.
func (service *Service) waitsToRestart(arrived place) bool {
	service.waitingMutex.Lock()
	defer service.waitingMutex.Unlock()
	next, found, err := service.waitingFor(arrived.taskID)
	if err != nil {
		slog.Error("reading the instruction of a stage", "task", arrived.taskID, "error", err)
	}
	return found && next.restarts && next.arrived.isAt(arrived)
}

func (service *Service) takeWaiting(taskID string) (handOver, bool) {
	service.waitingMutex.Lock()
	defer service.waitingMutex.Unlock()
	next, found, err := service.waitingFor(taskID)
	if err == nil {
		var removed bool
		removed, err = service.repository.removeHandOver(taskID)
		found = found && removed
	}
	if err != nil {
		slog.Error("taking the instruction of a stage", "task", taskID, "error", err)
		return handOver{}, false
	}
	return next, found
}

// waitingFor returns the instruction that waits for the end of a turn, where
// its stage is still in the workflow.
func (service *Service) waitingFor(taskID string) (handOver, bool, error) {
	held, found, err := service.repository.hold(taskID)
	if err != nil || !found || held.reason != HoldHandOver || held.owed == nil {
		return handOver{}, false, err
	}
	workflow, err := service.repository.Find(held.workflowID)
	if err != nil {
		return handOver{}, false, err
	}
	stage, exists := workflow.stage(held.stageID)
	if !exists {
		return handOver{}, false, nil
	}
	return held.owed.handOver(place{taskID: taskID, workflow: workflow, stage: stage, owner: held.owed.Owner}), true, nil
}
