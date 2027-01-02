package workflows

import (
	"cmp"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// Service manages the workflows for the frontend.
type Service struct {
	repository *Repository
	agents     Agents
	settings   Settings
	publisher  eventbus.Publisher
	now        func() time.Time
	// moving orders the moves, each of which reads where the task is first.
	moving sync.Mutex
	// waitingMutex orders the changes of the instructions that wait for the
	// agent of a task to change, and guards touched.
	waitingMutex sync.Mutex
	// touched tells when each task last moved or its agent was last told
	// something, and startedAt when the service started.
	touched   map[string]time.Time
	startedAt time.Time
	// checks is nil until UseChecks; checking holds those that run, by task.
	checks   Checks
	checking map[string]runningChecks
	// lastRuns holds, by task, what closes once the last checks started have
	// really ended: cancelled ones take a moment to stop.
	lastRuns map[string]chan struct{}
	// tests is nil until UseTests.
	tests   *TestService
	history keptHistory
}

// NewService returns the workflows service.
func NewService(repository *Repository, agents Agents, settings Settings, publisher eventbus.Publisher) *Service {
	return &Service{
		repository: repository, agents: agents, settings: settings, publisher: publisher, now: time.Now,
		touched: map[string]time.Time{}, startedAt: time.Now(), checking: map[string]runningChecks{},
		lastRuns: map[string]chan struct{}{},
	}
}

// List returns the workflows of the factory, oldest first.
func (service *Service) List() ([]Workflow, error) {
	return service.repository.List()
}

// Save creates the workflow, when it has no identifier, or replaces it.
func (service *Service) Save(workflow Workflow) (Workflow, error) {
	workflow.Name = strings.TrimSpace(workflow.Name)
	if workflow.Links == nil {
		workflow.Links = []Link{}
	}
	if err := workflow.validate(); err != nil {
		return Workflow{}, err
	}
	if workflow.ID == "" {
		workflow.ID, workflow.CreatedAt = domain.NewIdentifier(), service.now()
	} else {
		existing, err := service.repository.Find(workflow.ID)
		if err != nil {
			return Workflow{}, err
		}
		workflow.CreatedAt = existing.CreatedAt
		if reflect.DeepEqual(workflow, existing) {
			return workflow, nil
		}
		if err := service.repository.recordChange(workflow.ID, service.now()); err != nil {
			return Workflow{}, err
		}
	}
	return workflow, service.repository.Save(workflow)
}

// Placements returns the place of every task the user put somewhere.
func (service *Service) Placements() ([]Placement, error) {
	return service.repository.Placements()
}

// handing is what the user does by giving a task to another owner where it is.
func handing(to Owner) Act {
	if to == OwnerHuman {
		return ActTaken
	}
	return ActGivenBack
}

// Place puts a task in a stage. It tells its agent nothing.
func (service *Service) Place(placement Placement) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	workflow, err := service.repository.Find(placement.WorkflowID)
	if err != nil {
		return err
	}
	if closed, err := service.repository.isClosed(workflow.ID); err != nil {
		return err
	} else if closed {
		return conflict("this workflow is closed: open it again first")
	}
	stage, found := workflow.stage(placement.StageID)
	if !found {
		return invalid("this stage is not in the workflow")
	}
	switch placement.Owner {
	case "", OwnerAgent, OwnerHuman:
	default:
		return invalid("a task is for an agent or for a human")
	}
	move := TaskMove{
		WorkflowID: workflow.ID, ToStageID: stage.ID, ToStage: stage.Name,
		MovedAt: service.now(), MovedBy: MoverUser, session: service.sessionOf(placement.TaskID),
		Agent: service.providerOf(placement.TaskID),
	}
	if current, found, err := locate(service.repository, placement.TaskID); err != nil {
		return err
	} else if found {
		move.FromStage = current.stage.Name
		if current.isAt(place{workflow: workflow, stage: stage, owner: cmp.Or(placement.Owner, stage.Owner)}) {
			return service.repository.Place(placement)
		}
		// Two workflows may give the same identifier to their stages.
		if current.workflow.ID == workflow.ID {
			move.FromStageID = current.stage.ID
			if current.stage.ID == stage.ID {
				move.Act = handing(cmp.Or(placement.Owner, stage.Owner))
			}
		}
	}
	service.dropChecks(placement.TaskID)
	service.touch(placement.TaskID)
	if err := service.repository.placeWith(placement, move); err != nil {
		return err
	}
	service.followTests(place{taskID: placement.TaskID, workflow: workflow, stage: stage, owner: cmp.Or(placement.Owner, stage.Owner)})
	return nil
}
