package layouts

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Service lets the frontend read and save the terminal layout of a task.
type Service struct {
	repository *Repository
}

// NewService returns the layouts service.
func NewService(repository *Repository) *Service {
	return &Service{repository: repository}
}

// Get returns the layout of a task, or the default layout showing only the
// agent terminal.
func (service *Service) Get(taskID string) (domain.TerminalLayout, error) {
	layout, found, err := service.repository.Find(taskID)
	if err != nil {
		return domain.TerminalLayout{}, err
	}
	if !found || layout.Root.Validate() != nil {
		return DefaultLayout(taskID), nil
	}
	return layout, nil
}

// Save stores the layout of a task after checking its structure.
func (service *Service) Save(layout domain.TerminalLayout) error {
	if err := layout.Root.Validate(); err != nil {
		return failures.Wrap(failures.KindInvalidInput, "invalid terminal layout", err)
	}
	return service.repository.Save(layout)
}

// DefaultLayout shows only the agent terminal of the task.
func DefaultLayout(taskID string) domain.TerminalLayout {
	return domain.TerminalLayout{
		TaskID: taskID,
		Root:   domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: domain.AgentTerminalID(taskID), Role: domain.TerminalRoleAgent},
	}
}
