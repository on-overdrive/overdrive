package app

import (
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/power"
)

// systemPower keeps the computer awake with the tools of the system.
type systemPower struct{}

func (systemPower) KeepAwake() (func(), error) {
	release, err := power.KeepAwake()
	return release, err
}

func (systemPower) TurnScreenOff() error { return power.TurnScreenOff() }
func (systemPower) LockScreen() error    { return power.LockScreen() }
func (systemPower) Sleep() error         { return power.Sleep() }

func (systemPower) Supported() bool { return power.Supported }

// workingAgents counts the agents at work in every task.
type workingAgents struct {
	orchestrator *tasks.Orchestrator
}

func (agents workingAgents) Working() int { return agents.orchestrator.WorkingAgents() }
