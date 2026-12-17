package cli

import (
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

func (operation *commands) showTeam(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	return operation.ports.Teams.Team(task.ID)
}

// raiseTeamSignal tells the team of the agent running the command that
// something is ready, or failed.
func (operation *commands) raiseTeamSignal(current *call) (any, error) {
	message := current.flags.String("message", "", "")
	failed := current.flags.Bool("failed", false, "")
	task, err := operation.signallingTask(current)
	if err != nil {
		return nil, err
	}
	return operation.ports.Teams.Raise(task.ID, current.positional(0), current.text(*message), *failed)
}

// waitForTeamSignal returns at once by default: Overdrive writes to the agent
// once the signal is raised. With a timeout it blocks instead, for the agents
// Overdrive cannot write to.
func (operation *commands) waitForTeamSignal(current *call) (any, error) {
	next := current.flags.Bool("next", false, "")
	timeout := current.flags.Duration("timeout", 0, "")
	task, err := operation.signallingTask(current)
	if err != nil {
		return nil, err
	}
	if *timeout < 0 {
		return nil, usage(current.name + ": --timeout takes a duration, such as 10m")
	}
	if *timeout == 0 {
		return operation.ports.Teams.Wait(task.ID, current.invocation.AgentID, current.positional(0), *next)
	}
	return operation.blockUntilSignal(current, task, *next, *timeout)
}

func (operation *commands) blockUntilSignal(current *call, task domain.Task, next bool, timeout time.Duration) (any, error) {
	ticker := time.NewTicker(operation.waiting.pollInterval)
	defer ticker.Stop()
	startedAt, deadline := time.Now(), time.After(timeout)
	name := strings.ToLower(current.positional(0))
	for {
		team, err := operation.ports.Teams.Team(task.ID)
		if err != nil {
			return nil, err
		}
		for _, signal := range team.Signals {
			if signal.Name == name && (!next || signal.RaisedAt.After(startedAt)) {
				return domain.TeamSignalWait{Signal: &signal}, nil
			}
		}
		select {
		case <-current.operationContext.Done():
			return nil, current.operationContext.Err()
		case <-deadline:
			return domain.TeamSignalWait{}, nil
		case <-ticker.C:
		}
	}
}

// signallingTask parses the name of a signal and returns the task of the
// agent running the command.
func (operation *commands) signallingTask(current *call) (domain.Task, error) {
	if err := current.parse(1); err != nil {
		return domain.Task{}, err
	}
	if current.positional(0) == "" {
		return domain.Task{}, usage(current.name + ": name the signal, such as client-generated")
	}
	if current.invocation.TaskID == "" {
		return domain.Task{}, usage(current.name + ": run it from the agent of a task")
	}
	return operation.findTask(current, current.invocation.TaskID)
}
