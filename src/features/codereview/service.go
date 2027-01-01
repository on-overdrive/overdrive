package codereview

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

// triageTimeout leaves the agent time to read the files of a large change.
const triageTimeout = 10 * time.Minute

// TriageRequest asks an agent to sort the changes of a worktree for review.
type TriageRequest struct {
	WorktreePath       string `json:"worktreePath"`
	BaseRevision       string `json:"baseRevision"`
	ProviderIdentifier string `json:"providerIdentifier"`
	// Language is the ISO 639-1 code of the language of the interface.
	Language string `json:"language"`
}

// Service lets the frontend save the edits of a review and triage changes.
type Service struct {
	agents  Agents
	changes Changes
}

// NewService returns the code review service.
func NewService(agents Agents, changes Changes) *Service {
	return &Service{agents: agents, changes: changes}
}

// SaveFile writes a file of the worktree as the user edited it, unless it
// no longer holds the loaded text.
func (service *Service) SaveFile(worktreePath string, path string, content string, loaded string) error {
	return SaveFile(worktreePath, path, content, loaded)
}

// Triage asks the agent which changes deserve the reviewer's attention. The
// agent only reads; cancelling the call stops it.
func (service *Service) Triage(ctx context.Context, request TriageRequest) (Triage, error) {
	changes, err := service.changes.AgainstBase(request.WorktreePath, request.BaseRevision)
	if err != nil {
		return Triage{}, err
	}
	if len(changes) == 0 {
		return Triage{}, failures.New(failures.KindInvalidInput, "there is no change to review")
	}
	command, err := service.agents.Command(request.ProviderIdentifier)
	if err != nil {
		return Triage{}, err
	}
	reply, err := oneshot.Run(ctx, command, request.WorktreePath, buildTriagePrompt(changes, request.Language), triageTimeout)
	if err != nil {
		return Triage{}, err
	}
	return parseTriage(reply, changes)
}
