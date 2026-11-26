// Package layouts stores the arrangement of the terminal panes of each task.
package layouts

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Repository stores terminal layouts as JSON.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

// Find returns the saved layout of a task, and whether one exists.
func (repository *Repository) Find(taskID string) (domain.TerminalLayout, bool, error) {
	var encoded string
	err := repository.database.QueryRow(`SELECT layout FROM terminal_layouts WHERE task_id = ?`, taskID).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.TerminalLayout{}, false, nil
	}
	if err != nil {
		return domain.TerminalLayout{}, false, fmt.Errorf("reading the layout: %w", err)
	}
	layout := domain.TerminalLayout{TaskID: taskID}
	if err := json.Unmarshal([]byte(encoded), &layout.Root); err != nil {
		return domain.TerminalLayout{}, false, nil
	}
	return layout, true, nil
}

// Save stores the layout of a task.
func (repository *Repository) Save(layout domain.TerminalLayout) error {
	encoded, err := json.Marshal(layout.Root)
	if err != nil {
		return err
	}
	_, err = repository.database.Exec(`INSERT INTO terminal_layouts (task_id, layout) VALUES (?, ?)
		ON CONFLICT (task_id) DO UPDATE SET layout = excluded.layout`, layout.TaskID, string(encoded))
	if err != nil {
		return fmt.Errorf("saving the layout: %w", err)
	}
	return nil
}
