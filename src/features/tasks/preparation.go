package tasks

import (
	"log/slog"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// closingLimit is how long the application waits, when it closes, for the
// worktrees it is creating: the checkout of a large repository must not keep it
// open. Past it, git ends alone.
const closingLimit = 10 * time.Second

// prepareInBackground prepares a task without holding up who asked for it. Once
// the application closes it does nothing: the task is marked failed at the next
// start, as any other that was not ready.
func (orchestrator *Orchestrator) prepareInBackground(task domain.Task, project domain.Project, request CreateRequest, taskContext domain.TaskContext) {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	if orchestrator.isClosing() {
		return
	}
	orchestrator.preparing.Go(func() { orchestrator.prepare(task, project, request, taskContext) })
}

// StopPreparing ends the preparation of the tasks, before the application stops
// what it uses. Each ends the step it is at, as git stopped halfway would leave
// part of a worktree, and starts no other: neither a setup script nor an agent.
func (orchestrator *Orchestrator) StopPreparing() {
	orchestrator.mutex.Lock()
	if !orchestrator.isClosing() {
		close(orchestrator.closing)
	}
	orchestrator.mutex.Unlock()
	ended := make(chan struct{})
	go func() {
		orchestrator.preparing.Wait()
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(closingLimit):
		slog.Warn("closing while worktrees are still created", "limit", closingLimit)
	}
}

func (orchestrator *Orchestrator) isClosing() bool {
	select {
	case <-orchestrator.closing:
		return true
	default:
		return false
	}
}
