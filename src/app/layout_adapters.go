package app

import "github.com/overdrive-app/overdrive/src/features/terminals"

// layoutTerminals tells the layouts which terminals exist.
type layoutTerminals struct {
	manager *terminals.Manager
}

func (adapter layoutTerminals) Exists(terminalID string) bool {
	_, err := adapter.manager.Describe(terminalID)
	return err == nil
}
