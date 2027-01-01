package sandboxexits

import (
	"database/sql"
	"fmt"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

// Repository stores the grants.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

// HasGrant reports whether a project allows a command in a directory.
func (repository *Repository) HasGrant(projectID string, command string, directory string) (bool, error) {
	var count int
	err := repository.database.QueryRow(`SELECT COUNT(*) FROM sandbox_grants
		WHERE project_id = ? AND command = ? AND directory = ?`, projectID, command, directory).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("reading sandbox grants: %w", err)
	}
	return count > 0, nil
}

// AddGrant stores a grant, unless the project has it already.
func (repository *Repository) AddGrant(grant Grant) error {
	_, err := repository.database.Exec(`INSERT INTO sandbox_grants (id, project_id, command, directory, created_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT (project_id, command, directory) DO NOTHING`,
		grant.ID, grant.ProjectID, grant.Command, grant.Directory, database.FormatTime(grant.CreatedAt))
	if err != nil {
		return fmt.Errorf("saving sandbox grant: %w", err)
	}
	return nil
}

// Grants returns every grant, the oldest first.
func (repository *Repository) Grants() ([]Grant, error) {
	rows, err := repository.database.Query(`SELECT id, project_id, command, directory, created_at
		FROM sandbox_grants ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("listing sandbox grants: %w", err)
	}
	defer rows.Close()
	grants := []Grant{}
	for rows.Next() {
		var grant Grant
		var createdAt string
		if err := rows.Scan(&grant.ID, &grant.ProjectID, &grant.Command, &grant.Directory, &createdAt); err != nil {
			return nil, fmt.Errorf("reading sandbox grant: %w", err)
		}
		grant.CreatedAt = database.ParseTime(createdAt)
		grants = append(grants, grant)
	}
	return grants, rows.Err()
}

// DeleteGrant removes a grant.
func (repository *Repository) DeleteGrant(grantID string) error {
	if _, err := repository.database.Exec(`DELETE FROM sandbox_grants WHERE id = ?`, grantID); err != nil {
		return fmt.Errorf("deleting sandbox grant: %w", err)
	}
	return nil
}
