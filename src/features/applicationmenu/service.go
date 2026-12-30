package applicationmenu

import (
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// MenuBar is the menu bar of the system.
type MenuBar interface {
	// Supported is false where the application has no menu bar.
	Supported() bool
	// Replace draws the menus anew, and calls choose with the command of the
	// entry the user picks.
	Replace(menus []Item, choose func(command string))
	// Enable changes what is enabled in the menus last drawn, which may be
	// open: they are not drawn again.
	Enable(menus []Item)
}

// Service shows the menus the interface describes, which knows the commands,
// their shortcuts and the language of the user.
type Service struct {
	menuBar   MenuBar
	publisher eventbus.Publisher
	mutex     sync.Mutex
	shown     []Item
}

// NewService returns a service drawing in the given menu bar.
func NewService(menuBar MenuBar, publisher eventbus.Publisher) *Service {
	return &Service{menuBar: menuBar, publisher: publisher}
}

// Show replaces the menus of the menu bar, or only what is enabled there when
// nothing else changed. It does nothing outside macOS.
func (service *Service) Show(menus []Item) {
	if !service.menuBar.Supported() || len(menus) == 0 {
		return
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if sameEntries(service.shown, menus) {
		service.menuBar.Enable(menus)
	} else {
		service.menuBar.Replace(menus, service.choose)
	}
	service.shown = menus
}

func (service *Service) choose(command string) {
	service.publisher.Publish(domain.EventMenuCommandChosen, domain.MenuCommandChosenEvent{Command: command})
}
