package terminals

import (
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// programCheckInterval is how often shells are checked for an agent the user
// started by hand.
const programCheckInterval = time.Second

// StartProgramWatch checks every shell for an agent running in its
// foreground and announces when one starts or ends, until Shutdown.
func (manager *Manager) StartProgramWatch(identifier ProgramIdentifier) {
	manager.mutex.Lock()
	if manager.stopWatch != nil {
		manager.mutex.Unlock()
		return
	}
	stop := make(chan struct{})
	manager.stopWatch = stop
	manager.mutex.Unlock()

	go func() {
		ticker := time.NewTicker(programCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				manager.checkPrograms(identifier)
			case <-stop:
				return
			}
		}
	}()
}

func (manager *Manager) stopProgramWatch() {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	if manager.stopWatch != nil {
		close(manager.stopWatch)
		manager.stopWatch = nil
	}
}

func (manager *Manager) checkPrograms(identifier ProgramIdentifier) {
	manager.mutex.RLock()
	shells := make([]*pseudoTerminal, 0, len(manager.terminals))
	for _, pseudo := range manager.terminals {
		if pseudo.description.Role != domain.TerminalRoleAgent {
			shells = append(shells, pseudo)
		}
	}
	manager.mutex.RUnlock()

	for _, pseudo := range shells {
		provider := identifier.IdentifyAgent(pseudo.process.ForegroundArguments())
		if pseudo.updateDetectedProvider(provider) {
			manager.publisher.Publish(domain.EventTerminalProgramChanged, domain.TerminalProgramChangedEvent{
				TerminalID:         pseudo.description.ID,
				TaskID:             pseudo.description.TaskID,
				ProviderIdentifier: provider,
			})
		}
	}
}
