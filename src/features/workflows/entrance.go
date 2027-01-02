package workflows

import "time"

// Entrance is where a task created from the factory starts.
type Entrance struct {
	TaskID     string
	WorkflowID string
	StageID    string
	// Agent is how its agent starts.
	Agent AgentChoice
}

// Enter puts a new task in the factory before its agent starts, so the agent
// knows its stage. It is a package function over the repository, since tasks
// are created before the service of the workflows exists.
func Enter(repository *Repository, entrance Entrance) error {
	workflow, open, err := repository.findOpen(entrance.WorkflowID)
	if err != nil {
		return err
	}
	if !open {
		return conflict("this workflow is closed: open it again first")
	}
	stage, found := workflow.stage(entrance.StageID)
	if !found {
		return invalid("this stage is not in the workflow")
	}
	placement := Placement{TaskID: entrance.TaskID, WorkflowID: workflow.ID, StageID: stage.ID}
	move := TaskMove{
		WorkflowID: workflow.ID, ToStageID: stage.ID, ToStage: stage.Name,
		MovedAt: time.Now(), MovedBy: MoverUser, Agent: entrance.Agent.ProviderIdentifier,
	}
	if err := repository.placeWith(placement, move); err != nil {
		return err
	}
	if stage.Agent.ProviderIdentifier == "" || stage.Agent.ProviderIdentifier != entrance.Agent.ProviderIdentifier {
		return nil
	}
	// The other stages do not keep the model and the mode chosen for this one.
	own := AgentChoice{ProviderIdentifier: entrance.Agent.ProviderIdentifier}
	return repository.saveAgent(entrance.TaskID, taskAgent{own: own, current: entrance.Agent})
}

// TakeOut takes a task out of the factory: it has no stage any more, and its
// worktree and its agent stay as they are.
func (service *Service) TakeOut(taskID string) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	service.takeWaiting(taskID)
	service.dropChecks(taskID)
	if err := service.release(taskID); err != nil {
		return err
	}
	return service.repository.removePlacement(taskID)
}
