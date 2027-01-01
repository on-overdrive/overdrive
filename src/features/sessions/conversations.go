package sessions

import (
	"slices"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Conversation is a conversation of a task with an agent, whatever the number
// of times the agent was started on it.
type Conversation struct {
	// Session is the run going on, or else the latest: the one to resume.
	Session domain.AgentSession `json:"session"`
	// Title is empty when nothing tells the conversation from another.
	Title string `json:"title"`
	// LastPrompt is the last thing the user wrote.
	LastPrompt     string    `json:"lastPrompt"`
	LastActivityAt time.Time `json:"lastActivityAt"`
}

// TranscriptSummary is what the transcript of a conversation tells of it.
type TranscriptSummary struct {
	// Kept is false for an agent whose transcripts Overdrive does not find:
	// nothing is known of the conversation then.
	Kept bool
	// Found is false when nothing was said, or the transcript is gone.
	Found          bool
	Title          string
	LastPrompt     string
	LastActivityAt time.Time
}

// Transcripts summarizes the conversations of the agents.
type Transcripts interface {
	Summary(providerIdentifier string, providerSessionIdentifier string) TranscriptSummary
}

// Conversations returns the conversations of a task, those going on first,
// then the latest used. A session in which nothing was said has nothing to
// resume: it only shows while its agent runs.
func (service *Service) Conversations(taskID string) ([]Conversation, error) {
	recorded, err := service.repository.List(taskID)
	if err != nil {
		return nil, err
	}
	// The runs going on come first, so that they stand for their conversation.
	slices.SortStableFunc(recorded, func(first domain.AgentSession, second domain.AgentSession) int {
		return openFirst(first, second)
	})
	type identity struct{ provider, session string }
	listed := map[identity]bool{}
	conversations := []Conversation{}
	for _, session := range recorded {
		conversation := Conversation{Session: session, LastActivityAt: session.StartedAt}
		if session.EndedAt != nil {
			conversation.LastActivityAt = *session.EndedAt
		}
		if session.ProviderSessionIdentifier != "" {
			key := identity{session.ProviderIdentifier, session.ProviderSessionIdentifier}
			if listed[key] && session.EndedAt != nil {
				continue
			}
			listed[key] = true
			summary := service.transcripts.Summary(session.ProviderIdentifier, session.ProviderSessionIdentifier)
			if summary.Kept && !summary.Found && session.EndedAt != nil {
				continue
			}
			if summary.Found {
				conversation.Title, conversation.LastPrompt = summary.Title, summary.LastPrompt
				conversation.LastActivityAt = summary.LastActivityAt
			}
		}
		conversations = append(conversations, conversation)
	}
	slices.SortStableFunc(conversations, func(first Conversation, second Conversation) int {
		if order := openFirst(first.Session, second.Session); order != 0 {
			return order
		}
		return second.LastActivityAt.Compare(first.LastActivityAt)
	})
	return conversations, nil
}

func openFirst(first domain.AgentSession, second domain.AgentSession) int {
	switch {
	case first.EndedAt == nil && second.EndedAt != nil:
		return -1
	case first.EndedAt != nil && second.EndedAt == nil:
		return 1
	default:
		return 0
	}
}
