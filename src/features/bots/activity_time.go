package bots

import (
	"os"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Transcripts finds the file an agent records a conversation in.
type Transcripts interface {
	// Transcript returns the file of a session, empty when there is none.
	Transcript(providerIdentifier string, providerSessionIdentifier string) string
}

// UseTranscripts lets the service read the transcripts of the conversations:
// it dates their last activity, and searches their messages.
func UseTranscripts(service *Service, transcripts Transcripts) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.transcripts = transcripts
}

// transcriptOf returns the transcript file of a session, empty when unknown.
func (service *Service) transcriptOf(session domain.AgentSession) string {
	service.mutex.Lock()
	transcripts := service.transcripts
	service.mutex.Unlock()
	if transcripts == nil || session.ProviderSessionIdentifier == "" {
		return ""
	}
	return transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)
}

// lastActivity is when the transcript of a session was last written, else
// when it ended, else when it started.
func (service *Service) lastActivity(session domain.AgentSession) time.Time {
	if path := service.transcriptOf(session); path != "" {
		if information, err := os.Stat(path); err == nil {
			return information.ModTime()
		}
	}
	if session.EndedAt != nil {
		return *session.EndedAt
	}
	return session.StartedAt
}
