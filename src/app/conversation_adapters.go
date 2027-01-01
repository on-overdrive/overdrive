package app

import (
	"encoding/base64"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/features/usage"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// The adapters below translate between the ports the conversations feature
// declares and the features implementing them.

// runningSessions tells which session runs in a terminal, empty for none.
type runningSessions interface {
	RunningSession(terminalID string) string
}

type conversationSessions struct {
	repository *sessions.Repository
	// running is nil where only the recorded sessions matter.
	running runningSessions
}

// LatestSession returns the session whose agent runs in the terminal, or else
// the last one that did. Another application on the same data, such as a
// development build, may have recorded a later one for an agent of its own.
func (source conversationSessions) LatestSession(taskID string, terminalID string) (domain.AgentSession, bool, error) {
	if source.running != nil {
		if sessionID := source.running.RunningSession(terminalID); sessionID != "" {
			if session, err := source.repository.Find(sessionID); err == nil && session.TaskID == taskID {
				return session, true, nil
			}
		}
	}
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

type conversationTerminals struct {
	*terminals.Manager
}

func (adapter conversationTerminals) Output(terminalID string) ([]byte, int64, error) {
	snapshot, err := adapter.Snapshot(terminalID)
	if err != nil {
		return nil, 0, err
	}
	data, err := base64.StdEncoding.DecodeString(snapshot.Data)
	return data, snapshot.EndOffset, err
}

// subagentTokens counts the tokens of the subagents, from their transcripts.
type subagentTokens struct {
	counter *usage.TranscriptCounter
}

func (adapter subagentTokens) TranscriptTokens(transcript string) conversations.SubagentTokens {
	tokens := adapter.counter.TokensOf(transcript)
	return conversations.SubagentTokens{
		Input: tokens.Input, Output: tokens.Output, CacheCreation: tokens.CacheCreation,
		CacheRead: tokens.CacheRead, Total: tokens.Total,
	}
}
