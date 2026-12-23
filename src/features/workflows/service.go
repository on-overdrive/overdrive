package workflows

import (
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
	// waiting holds the instructions given once the agent of the task changes.
	waitingMutex sync.Mutex
	waiting      map[string]handOver
}

// NewService returns the workflows service.
func NewService(repository *Repository, agents Agents, settings Settings, publisher eventbus.Publisher) *Service {
	return &Service{repository: repository, agents: agents, settings: settings, publisher: publisher, now: time.Now, waiting: map[string]handOver{}}
}

// List returns every workflow, oldest first.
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
	}
	return workflow, service.repository.Save(workflow)
}

// Delete forgets a workflow. Its tasks stay, and follow their pull request in
// the workflows left.
func (service *Service) Delete(id string) error {
	return service.repository.Delete(id)
}

// Placements returns the place of every task the user put somewhere.
func (service *Service) Placements() ([]Placement, error) {
	return service.repository.Placements()
}

// Place puts a task in a stage. It tells its agent nothing.
func (service *Service) Place(placement Placement) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	workflow, err := service.repository.Find(placement.WorkflowID)
	if err != nil {
		return err
	}
	if _, found := workflow.stage(placement.StageID); !found {
		return invalid("this stage is not in the workflow")
	}
	switch placement.Owner {
	case "", OwnerAgent, OwnerHuman:
		return service.repository.Place(placement)
	default:
		return invalid("a task is for an agent or for a human")
	}
}
