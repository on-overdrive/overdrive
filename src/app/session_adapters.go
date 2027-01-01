package app

import (
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/sessions"
)

// sessionTranscripts summarizes the conversations of the history from their
// transcripts.
type sessionTranscripts struct {
	registry  *agents.Registry
	summaries *conversations.Summaries
}

func (adapter sessionTranscripts) Summary(providerIdentifier string, providerSessionIdentifier string) sessions.TranscriptSummary {
	provider, err := adapter.registry.Find(providerIdentifier)
	if err != nil {
		return sessions.TranscriptSummary{}
	}
	withTranscript, kept := provider.(agents.TranscriptProvider)
	if !kept {
		return sessions.TranscriptSummary{}
	}
	summary, found := adapter.summaries.Of(providerIdentifier, withTranscript.Transcript(providerSessionIdentifier))
	return sessions.TranscriptSummary{
		Kept: true, Found: found,
		Title: summary.Title, LastPrompt: summary.LastPrompt, LastActivityAt: summary.LastMessageAt,
	}
}
