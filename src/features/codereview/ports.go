// Package codereview helps the user review the changes of a task: it saves
// the edits made in the review editor and asks a coding agent which parts of
// the changes deserve attention.
package codereview

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

// Agents gives the command of an agent answering a single question; it fails
// for an agent that cannot.
type Agents interface {
	Command(providerIdentifier string) (oneshot.Command, error)
}

// Changes reads the changes of a worktree since it left its base.
type Changes interface {
	AgainstBase(worktreePath string, baseRevision string) ([]domain.FileChange, error)
}
