package workflows

import (
	"cmp"
	"log/slog"

	"github.com/overdrive-app/overdrive/src/domain"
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
}

// StartedAs records that a new task started with the agent of its stage: the
// other stages do not keep the model and the mode chosen for this one.
func (service *Service) StartedAs(taskID string, choice AgentChoice) error {
	own := AgentChoice{ProviderIdentifier: choice.ProviderIdentifier}
	return service.repository.saveAgent(taskID, taskAgent{own: own, current: choice})
}

// ObserveAgentStatus hands a task over to the agent of its stage, once the
// previous one ends its turn.
func ObserveAgentStatus(service *Service, change domain.AgentStatusChangedEvent) {
	if change.TerminalID != domain.AgentTerminalID(change.TaskID) || service.agents.Busy(change.TaskID) {
		return
	}
	next, found := service.takeWaiting(change.TaskID)
	if !found || !service.isStill(next.arrived) {
		return
	}
	if err := service.handOver(next); err != nil {
		slog.Warn("handing a task over to the agent of its stage", "task", change.TaskID, "error", err)
		service.announce(next.arrived, err.Error())
	}
}

// deliver gives an instruction to the agent that works where the task is,
// which takes over from the previous one between two turns.
func (service *Service) deliver(arrived place, instruction Instruction, automatic bool) error {
	changes, err := service.changesAgent(arrived)
	if err != nil {
		return err
	}
	if !changes {
		// A task that came back before its agent changed keeps it.
		service.takeWaiting(arrived.taskID)
		if automatic {
			return service.agents.TellAutomatically(instruction)
		}
		return service.agents.Tell(instruction)
	}
	if automatic {
		if err := service.agents.MayWorkAlone(arrived.taskID); err != nil {
			return err
		}
	}
	// Waiting first, then looking: a turn that ends meanwhile is not missed.
	service.wait(handOver{arrived: arrived, instruction: instruction, automatic: automatic})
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
	return err == nil && current.workflow.ID == arrived.workflow.ID && current.stage.ID == arrived.stage.ID && current.owner == arrived.owner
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
	if err := service.agents.Switch(next.instruction, wanted); err != nil {
		return err
	}
	return service.repository.saveAgent(taskID, taskAgent{own: agent.own, current: wanted})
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
// waiting for the same stage.
func (service *Service) wait(next handOver) {
	service.waitingMutex.Lock()
	defer service.waitingMutex.Unlock()
	taskID := next.arrived.taskID
	if earlier, found := service.waiting[taskID]; found && earlier.arrived.stage.ID == next.arrived.stage.ID {
		next.instruction.Message = earlier.instruction.Message + "\n\n" + next.instruction.Message
		next.automatic = next.automatic && earlier.automatic
	}
	service.waiting[taskID] = next
}

func (service *Service) takeWaiting(taskID string) (handOver, bool) {
	service.waitingMutex.Lock()
	defer service.waitingMutex.Unlock()
	next, found := service.waiting[taskID]
	delete(service.waiting, taskID)
	return next, found
}
