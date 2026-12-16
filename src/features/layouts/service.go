package layouts

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Service lets the frontend read and save the tabs and panes of a task.
type Service struct {
	repository *Repository
	terminals  Terminals
}

// NewService returns the layouts service.
func NewService(repository *Repository, terminals Terminals) *Service {
	return &Service{repository: repository, terminals: terminals}
}

// Get returns the layout of a task, or the default layout showing only the
// agent terminal. The scripts whose terminal is gone are left out.
func (service *Service) Get(taskID string) (domain.TerminalLayout, error) {
	layout, found, err := service.repository.Find(taskID)
	if err != nil {
		return domain.TerminalLayout{}, err
	}
	if !found || layout.Validate() != nil {
		return DefaultLayout(taskID), nil
	}
	return withoutLostScripts(layout, service.terminals), nil
}

// Save stores the layout of a task after checking its structure.
func (service *Service) Save(layout domain.TerminalLayout) error {
	if err := layout.Validate(); err != nil {
		return failures.Wrap(failures.KindInvalidInput, "invalid terminal layout", err)
	}
	return service.repository.Save(layout)
}

// DefaultLayout shows the agent terminal of the task in one tab.
func DefaultLayout(taskID string) domain.TerminalLayout {
	return domain.SingleTabLayout(taskID, defaultTabTitle,
		domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: domain.AgentTerminalID(taskID), Role: domain.TerminalRoleAgent})
}
