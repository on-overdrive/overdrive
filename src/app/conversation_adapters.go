package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// The adapters below translate between the ports the conversations feature
// declares and the features implementing them.

type conversationSessions struct {
	repository *sessions.Repository
}

func (source conversationSessions) LatestSession(taskID string, terminalID string) (domain.AgentSession, bool, error) {
	session, err := source.repository.LatestForAgent(taskID, terminalID)
	if failures.Is(err, failures.KindNotFound) {
		return domain.AgentSession{}, false, nil
	}
	if err != nil {
		return domain.AgentSession{}, false, err
	}
	return session, true, nil
}

type conversationWorktrees struct {
	repository *tasks.Repository
}

func (source conversationWorktrees) WorktreePath(taskID string) (string, error) {
	task, err := source.repository.Find(taskID)
	if err != nil {
		return "", err
	}
	return task.WorktreePath, nil
}
