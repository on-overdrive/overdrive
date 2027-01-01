// Package sessions records each run of an agent so it can be resumed.
package sessions

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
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

const sessionColumns = `id, task_id, terminal_id, provider_identifier, provider_session_identifier, started_at, ended_at, exit_code, work, model, effort, account, sandbox, mode, mode_chosen`

// Start records a new session.
func (repository *Repository) Start(session domain.AgentSession) error {
	if err := repository.noteSandbox(session); err != nil {
		return err
	}
	_, err := repository.database.Exec(`INSERT INTO agent_sessions (id, task_id, terminal_id, provider_identifier, provider_session_identifier, started_at, work, model, effort, account, sandbox, mode, mode_chosen) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		session.ID, session.TaskID, session.TerminalID, session.ProviderIdentifier, session.ProviderSessionIdentifier, database.FormatTime(session.StartedAt), string(session.Work), session.Choice.Model, session.Choice.Effort, session.Account, string(session.Sandbox), session.Mode, session.ModeChosen)
	if err != nil {
		return fmt.Errorf("recording the agent session: %w", err)
	}
	return nil
}

// Reopen records that a resumed session runs again, and has not ended: when
// its latest run started, in which terminal, sandbox and mode, with which model.
func (repository *Repository) Reopen(session domain.AgentSession) error {
	if err := repository.noteSandbox(session); err != nil {
		return err
	}
	_, err := repository.database.Exec(`UPDATE agent_sessions SET terminal_id = ?, started_at = ?, ended_at = '', exit_code = NULL, sandbox = ?, mode = ?, mode_chosen = ?, model = ?, effort = ? WHERE id = ?`,
		session.TerminalID, database.FormatTime(session.StartedAt), string(session.Sandbox), session.Mode, session.ModeChosen, session.Choice.Model, session.Choice.Effort, session.ID)
	if err != nil {
		return fmt.Errorf("reopening the agent session: %w", err)
	}
	return nil
}

// SetMode stores the mode the agent of a session went on in.
func (repository *Repository) SetMode(sessionID string, mode string) error {
	_, err := repository.database.Exec(`UPDATE agent_sessions SET mode = ? WHERE id = ?`, mode, sessionID)
	return err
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

// Delete forgets a session.
func (repository *Repository) Delete(sessionID string) error {
	_, err := repository.database.Exec(`DELETE FROM agent_sessions WHERE id = ?`, sessionID)
	return err
}

// Interrupt records the end of a session that has no exit code of its own:
// the user stopped the agent, or the application quit.
func (repository *Repository) Interrupt(sessionID string, endedAt time.Time) error {
	_, err := repository.database.Exec(`UPDATE agent_sessions SET ended_at = ?, exit_code = NULL WHERE id = ?`,
		database.FormatTime(endedAt), sessionID)
	return err
}

// InterruptOpen ends the sessions an application left open when it quit
// without recording their end. Their end time is unknown: it becomes their
// start time. The sessions still running are left open.
func (repository *Repository) InterruptOpen(running []string) error {
	query := `UPDATE agent_sessions SET ended_at = started_at, exit_code = NULL WHERE ended_at = ''`
	arguments := make([]any, 0, len(running))
	if len(running) > 0 {
		query += ` AND id NOT IN (?` + strings.Repeat(`, ?`, len(running)-1) + `)`
		for _, sessionID := range running {
			arguments = append(arguments, sessionID)
		}
	}
	_, err := repository.database.Exec(query, arguments...)
	if err != nil {
		return fmt.Errorf("ending the sessions left open: %w", err)
	}
	return nil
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

// WithProviderSessionSince returns the sessions of a provider that have
// their own identifier and still ran at a moment: open, or ended since.
func (repository *Repository) WithProviderSessionSince(providerIdentifier string, since time.Time) ([]domain.AgentSession, error) {
	rows, err := repository.database.Query(`SELECT `+sessionColumns+` FROM agent_sessions
		WHERE provider_identifier = ? AND provider_session_identifier != '' AND (ended_at = '' OR ended_at >= ?)
		ORDER BY started_at DESC`, providerIdentifier, database.FormatTime(since))
	if err != nil {
		return nil, fmt.Errorf("listing recent agent sessions: %w", err)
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

// CountByDayExcept counts the sessions by the local day they started, as
// 2006-01-02, leaving out those of a provider.
func (repository *Repository) CountByDayExcept(providerIdentifier string) (map[string]int, error) {
	rows, err := repository.database.Query(`SELECT started_at FROM agent_sessions WHERE provider_identifier != ?`, providerIdentifier)
	if err != nil {
		return nil, fmt.Errorf("counting agent sessions: %w", err)
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var startedAt string
		if err := rows.Scan(&startedAt); err != nil {
			return nil, fmt.Errorf("counting agent sessions: %w", err)
		}
		counts[database.ParseTime(startedAt).Local().Format(time.DateOnly)]++
	}
	return counts, rows.Err()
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
	if err := row.Scan(&session.ID, &session.TaskID, &session.TerminalID, &session.ProviderIdentifier, &session.ProviderSessionIdentifier, &startedAt, &endedAt, &exitCode, &session.Work, &session.Choice.Model, &session.Choice.Effort, &session.Account, &session.Sandbox, &session.Mode, &session.ModeChosen); err != nil {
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

// Import records a session an agent ran outside Overdrive, ended, so that it
// can be resumed from the history of a task. A session already known to the
// task is left as it is; imported reports whether it was recorded.
func (repository *Repository) Import(session domain.AgentSession) (imported bool, err error) {
	endedAt := session.StartedAt
	if session.EndedAt != nil {
		endedAt = *session.EndedAt
	}
	result, err := repository.database.Exec(`INSERT INTO agent_sessions (id, task_id, terminal_id, provider_identifier, provider_session_identifier, started_at, ended_at)
		SELECT ?, ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM agent_sessions WHERE task_id = ? AND provider_identifier = ? AND provider_session_identifier = ?)`,
		session.ID, session.TaskID, session.TerminalID, session.ProviderIdentifier, session.ProviderSessionIdentifier,
		database.FormatTime(session.StartedAt), database.FormatTime(endedAt),
		session.TaskID, session.ProviderIdentifier, session.ProviderSessionIdentifier)
	if err != nil {
		return false, fmt.Errorf("importing the agent session: %w", err)
	}
	count, err := result.RowsAffected()
	return count > 0, err
}
