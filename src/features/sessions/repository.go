// Package sessions records each run of an agent so it can be resumed.
package sessions

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Repository stores agent sessions.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

const sessionColumns = `id, task_id, terminal_id, provider_identifier, provider_session_identifier, started_at, ended_at, exit_code`

// Start records a new session.
func (repository *Repository) Start(session domain.AgentSession) error {
	_, err := repository.database.Exec(`INSERT INTO agent_sessions (id, task_id, terminal_id, provider_identifier, provider_session_identifier, started_at) VALUES (?, ?, ?, ?, ?, ?)`,
		session.ID, session.TaskID, session.TerminalID, session.ProviderIdentifier, session.ProviderSessionIdentifier, database.FormatTime(session.StartedAt))
	if err != nil {
		return fmt.Errorf("recording the agent session: %w", err)
	}
	return nil
}

// SetProviderSessionIdentifier stores the identifier the agent gave its
// session.
func (repository *Repository) SetProviderSessionIdentifier(sessionID string, identifier string) error {
	_, err := repository.database.Exec(`UPDATE agent_sessions SET provider_session_identifier = ? WHERE id = ?`, identifier, sessionID)
	return err
}

// End records the end of a session.
func (repository *Repository) End(sessionID string, endedAt time.Time, exitCode int) error {
	_, err := repository.database.Exec(`UPDATE agent_sessions SET ended_at = ?, exit_code = ? WHERE id = ?`,
		database.FormatTime(endedAt), exitCode, sessionID)
	return err
}

// List returns the sessions of a task, newest first.
func (repository *Repository) List(taskID string) ([]domain.AgentSession, error) {
	rows, err := repository.database.Query(`SELECT `+sessionColumns+` FROM agent_sessions WHERE task_id = ? ORDER BY started_at DESC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("listing agent sessions: %w", err)
	}
	defer rows.Close()

	sessions := []domain.AgentSession{}
	for rows.Next() {
		session, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

// LatestForAgent returns the most recent session run in an agent terminal of
// a task. Sessions recorded before tabs belong to the first agent.
func (repository *Repository) LatestForAgent(taskID string, terminalID string) (domain.AgentSession, error) {
	row := repository.database.QueryRow(`SELECT `+sessionColumns+` FROM agent_sessions
		WHERE task_id = ? AND (terminal_id = ? OR (terminal_id = '' AND ? = ?))
		ORDER BY started_at DESC LIMIT 1`, taskID, terminalID, terminalID, domain.AgentTerminalID(taskID))
	session, err := scanSession(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AgentSession{}, failures.New(failures.KindNotFound, "the task has no agent session")
	}
	return session, err
}

// Find returns a session by identifier.
func (repository *Repository) Find(sessionID string) (domain.AgentSession, error) {
	row := repository.database.QueryRow(`SELECT `+sessionColumns+` FROM agent_sessions WHERE id = ?`, sessionID)
	session, err := scanSession(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AgentSession{}, failures.New(failures.KindNotFound, "agent session not found")
	}
	return session, err
}

type scanner interface {
	Scan(destinations ...any) error
}

func scanSession(row scanner) (domain.AgentSession, error) {
	var session domain.AgentSession
	var startedAt, endedAt string
	var exitCode sql.NullInt64
	if err := row.Scan(&session.ID, &session.TaskID, &session.TerminalID, &session.ProviderIdentifier, &session.ProviderSessionIdentifier, &startedAt, &endedAt, &exitCode); err != nil {
		return domain.AgentSession{}, err
	}
	session.StartedAt = database.ParseTime(startedAt)
	if endedAt != "" {
		ended := database.ParseTime(endedAt)
		session.EndedAt = &ended
	}
	if exitCode.Valid {
		code := int(exitCode.Int64)
		session.ExitCode = &code
	}
	return session, nil
}
