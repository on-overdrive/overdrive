package sshconnections

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Repository stores the connections and their grants.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

const connectionColumns = `id, name, host, user_name, port, identity_file, authentication, description, created_at`

// List returns every connection, ordered by name.
func (repository *Repository) List() ([]Connection, error) {
	rows, err := repository.database.Query(`SELECT ` + connectionColumns + ` FROM ssh_connections ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("listing SSH connections: %w", err)
	}
	defer rows.Close()
	connections := []Connection{}
	for rows.Next() {
		connection, err := scanConnection(rows)
		if err != nil {
			return nil, err
		}
		connections = append(connections, connection)
	}
	return connections, rows.Err()
}

// Find returns the connection with the identifier.
func (repository *Repository) Find(connectionID string) (Connection, error) {
	return repository.findWhere(`id = ?`, connectionID)
}

// FindByName returns the connection with the name, ignoring case.
func (repository *Repository) FindByName(name string) (Connection, error) {
	return repository.findWhere(`name = ? COLLATE NOCASE`, strings.TrimSpace(name))
}

func (repository *Repository) findWhere(condition string, value string) (Connection, error) {
	row := repository.database.QueryRow(`SELECT `+connectionColumns+` FROM ssh_connections WHERE `+condition, value)
	connection, err := scanConnection(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Connection{}, failures.New(failures.KindNotFound, "no SSH connection named "+value)
	}
	return connection, err
}

// Save inserts or updates the connection.
func (repository *Repository) Save(connection Connection) error {
	_, err := repository.database.Exec(`INSERT INTO ssh_connections (`+connectionColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, host = excluded.host,
			user_name = excluded.user_name, port = excluded.port,
			identity_file = excluded.identity_file, authentication = excluded.authentication, description = excluded.description`,
		connection.ID, connection.Name, connection.Host, connection.User, connection.Port,
		connection.IdentityFile, string(connection.Authentication), connection.Description, database.FormatTime(connection.CreatedAt))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return failures.New(failures.KindConflict, "another SSH connection is named "+connection.Name)
		}
		return fmt.Errorf("saving SSH connection %s: %w", connection.Name, err)
	}
	return nil
}

// Delete removes the connection and its grants.
func (repository *Repository) Delete(connectionID string) error {
	if _, err := repository.database.Exec(`DELETE FROM ssh_connections WHERE id = ?`, connectionID); err != nil {
		return fmt.Errorf("deleting SSH connection: %w", err)
	}
	return nil
}

// HasGrant reports whether the task, or its project, may use the connection.
func (repository *Repository) HasGrant(connectionID string, taskID string, projectID string) (bool, error) {
	var count int
	err := repository.database.QueryRow(`SELECT COUNT(*) FROM ssh_grants
		WHERE connection_id = ? AND (task_id = ? OR project_id = ?)`, connectionID, taskID, projectID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("reading SSH grants: %w", err)
	}
	return count > 0, nil
}

// AddGrant stores a grant.
func (repository *Repository) AddGrant(grant Grant) error {
	_, err := repository.database.Exec(`INSERT INTO ssh_grants (id, connection_id, task_id, project_id, created_at)
		VALUES (?, ?, ?, ?, ?)`, grant.ID, grant.ConnectionID, nullable(grant.TaskID), nullable(grant.ProjectID),
		database.FormatTime(grant.CreatedAt))
	if err != nil {
		return fmt.Errorf("saving SSH grant: %w", err)
	}
	return nil
}

// Grants returns every grant, the oldest first.
func (repository *Repository) Grants() ([]Grant, error) {
	rows, err := repository.database.Query(`SELECT id, connection_id, COALESCE(task_id, ''), COALESCE(project_id, ''), created_at
		FROM ssh_grants ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("listing SSH grants: %w", err)
	}
	defer rows.Close()
	grants := []Grant{}
	for rows.Next() {
		var grant Grant
		var createdAt string
		if err := rows.Scan(&grant.ID, &grant.ConnectionID, &grant.TaskID, &grant.ProjectID, &createdAt); err != nil {
			return nil, fmt.Errorf("reading SSH grant: %w", err)
		}
		grant.CreatedAt = database.ParseTime(createdAt)
		grants = append(grants, grant)
	}
	return grants, rows.Err()
}

// DeleteGrant removes a grant.
func (repository *Repository) DeleteGrant(grantID string) error {
	if _, err := repository.database.Exec(`DELETE FROM ssh_grants WHERE id = ?`, grantID); err != nil {
		return fmt.Errorf("deleting SSH grant: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(destinations ...any) error
}

func scanConnection(row scanner) (Connection, error) {
	var connection Connection
	var createdAt string
	err := row.Scan(&connection.ID, &connection.Name, &connection.Host, &connection.User, &connection.Port,
		&connection.IdentityFile, &connection.Authentication, &connection.Description, &createdAt)
	if err != nil {
		return Connection{}, err
	}
	connection.CreatedAt = database.ParseTime(createdAt)
	return connection, nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}
