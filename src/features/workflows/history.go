package workflows

import (
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

// KeptWorkflow is a workflow the user changed or marked as a favorite, to find
// again even once closed.
type KeptWorkflow struct {
	Workflow Workflow `json:"workflow"`
	Favorite bool     `json:"favorite"`
	// Open tells that it is in the factory.
	Open bool `json:"open"`
	// UpdatedAt is zero for a favorite never changed.
	UpdatedAt time.Time `json:"updatedAt"`
}

// History returns the favorites and the workflows that were changed, the last
// changed first.
func (service *Service) History() ([]KeptWorkflow, error) {
	return service.repository.history()
}

// SetFavorite marks a workflow as a favorite, or no longer.
func (service *Service) SetFavorite(id string, favorite bool) error {
	return service.repository.setFavorite(id, favorite)
}

// Close takes a workflow out of the factory, with its tasks, which come back
// with it: their worktrees stay. One without a task that is neither changed nor
// a favorite is forgotten: it is still where it came from.
func (service *Service) Close(id string) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	return service.repository.close(id, service.now())
}

// Reopen puts a closed workflow back in the factory with its tasks, after the
// others.
func (service *Service) Reopen(id string) (Workflow, error) {
	if err := service.repository.reopen(id, service.now()); err != nil {
		return Workflow{}, err
	}
	return service.repository.Find(id)
}

// Forget deletes a closed workflow for good; an open one stays.
func (service *Service) Forget(id string) error {
	return service.repository.forget(id)
}

func (repository *Repository) history() ([]KeptWorkflow, error) {
	rows, err := repository.database.Query(`SELECT ` + workflowColumns + `, favorite, closed, updated_at FROM workflows
		WHERE favorite = 1 OR updated_at <> '' ORDER BY updated_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("listing the recent workflows: %w", err)
	}
	defer rows.Close()

	history := []KeptWorkflow{}
	for rows.Next() {
		var kept KeptWorkflow
		var closed bool
		var updatedAt string
		if kept.Workflow, err = scan(rows, &kept.Favorite, &closed, &updatedAt); err != nil {
			return nil, fmt.Errorf("reading a recent workflow: %w", err)
		}
		kept.Open, kept.UpdatedAt = !closed, database.ParseTime(updatedAt)
		history = append(history, kept)
	}
	return history, rows.Err()
}

func (repository *Repository) setFavorite(id string, favorite bool) error {
	if _, err := repository.database.Exec(`UPDATE workflows SET favorite = ? WHERE id = ?`, favorite, id); err != nil {
		return fmt.Errorf("changing the favorites: %w", err)
	}
	return nil
}

func (repository *Repository) recordChange(id string, at time.Time) error {
	if _, err := repository.database.Exec(`UPDATE workflows SET updated_at = ? WHERE id = ?`, database.FormatTime(at), id); err != nil {
		return fmt.Errorf("dating the change of the workflow: %w", err)
	}
	return nil
}

func (repository *Repository) close(id string, at time.Time) error {
	transaction, err := repository.database.Begin()
	if err != nil {
		return fmt.Errorf("closing the workflow: %w", err)
	}
	defer transaction.Rollback()
	for _, change := range []struct {
		statement string
		arguments []any
	}{
		{`DELETE FROM workflows WHERE id = ? AND favorite = 0 AND updated_at = ''
			AND NOT EXISTS (SELECT 1 FROM workflow_placements WHERE workflow_id = workflows.id)`, []any{id}},
		// A favorite never changed is dated too, to stay once no longer a favorite.
		{`UPDATE workflows SET closed = 1, updated_at = CASE updated_at WHEN '' THEN ? ELSE updated_at END WHERE id = ?`,
			[]any{database.FormatTime(at), id}},
	} {
		if _, err := transaction.Exec(change.statement, change.arguments...); err != nil {
			return fmt.Errorf("closing the workflow: %w", err)
		}
	}
	return transaction.Commit()
}

func (repository *Repository) reopen(id string, at time.Time) error {
	if _, err := repository.database.Exec(`UPDATE workflows SET closed = 0, created_at = ? WHERE id = ? AND closed = 1`,
		database.FormatTime(at), id); err != nil {
		return fmt.Errorf("opening the workflow again: %w", err)
	}
	return nil
}

func (repository *Repository) forget(id string) error {
	if _, err := repository.database.Exec(`DELETE FROM workflows WHERE id = ? AND closed = 1`, id); err != nil {
		return fmt.Errorf("deleting the workflow: %w", err)
	}
	return nil
}

func (repository *Repository) isClosed(id string) (bool, error) {
	var closed bool
	if err := repository.database.QueryRow(`SELECT closed FROM workflows WHERE id = ?`, id).Scan(&closed); err != nil {
		return false, fmt.Errorf("reading the workflow: %w", err)
	}
	return closed, nil
}
