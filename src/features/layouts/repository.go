// Package layouts stores the tabs and panes of each task.
package layouts

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/overdrive-app/overdrive/src/domain"
)

// defaultTabTitle names the tab created from a layout saved before tabs.
const defaultTabTitle = "Agent"

// Repository stores terminal layouts as JSON.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

type storedLayout struct {
	Tabs        []domain.LayoutTab `json:"tabs"`
	ActiveTabID string             `json:"activeTabId"`
	// Kind is set by layouts saved before tabs, which stored a single tree.
	Kind domain.LayoutNodeKind `json:"kind"`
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

	var stored storedLayout
	if err := json.Unmarshal([]byte(encoded), &stored); err != nil {
		return domain.TerminalLayout{}, false, nil
	}
	if stored.Kind != "" {
		var root domain.LayoutNode
		if err := json.Unmarshal([]byte(encoded), &root); err != nil {
			return domain.TerminalLayout{}, false, nil
		}
		return domain.SingleTabLayout(taskID, defaultTabTitle, root), true, nil
	}
	return domain.TerminalLayout{TaskID: taskID, Tabs: stored.Tabs, ActiveTabID: stored.ActiveTabID}, true, nil
}

// Save stores the layout of a task.
func (repository *Repository) Save(layout domain.TerminalLayout) error {
	encoded, err := json.Marshal(storedLayout{Tabs: layout.Tabs, ActiveTabID: layout.ActiveTabID})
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
