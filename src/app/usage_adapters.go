package app

import (
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/sessions"
)

// claudeSessions lists the Claude Code sessions whose prompt cache the usage
// reads.
type claudeSessions struct {
	repository *sessions.Repository
}

func (adapter claudeSessions) ClaudeSessionsSince(since time.Time) []domain.AgentSession {
	list, err := adapter.repository.WithProviderSessionSince(claudecode.Identifier, since)
	if err != nil {
		return nil
	}
	return list
}
