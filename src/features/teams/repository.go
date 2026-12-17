package teams

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

// message waits for the agent of a task to take it.
type message struct {
	ID        string
	Recipient Recipient
	// Subject is what the message is about: a newer one replaces it.
	Subject string
	Content string
}

// Repository stores the signals of the teams, who waits for them, and the
// messages not yet delivered.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

func (repository *Repository) saveSignal(teamID string, signal domain.TeamSignal) error {
	_, err := repository.database.Exec(`
		INSERT OR REPLACE INTO team_signals (lead_task_id, name, failed, message, from_task_id, raised_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		teamID, signal.Name, signal.Failed, signal.Message, signal.FromTaskID, database.FormatTime(signal.RaisedAt))
	if err != nil {
		return fmt.Errorf("saving the signal %s: %w", signal.Name, err)
	}
	return nil
}

const signalColumns = `name, failed, message, from_task_id, raised_at`

func scanSignal(scan func(...any) error) (domain.TeamSignal, error) {
	var signal domain.TeamSignal
	var raisedAt string
	err := scan(&signal.Name, &signal.Failed, &signal.Message, &signal.FromTaskID, &raisedAt)
	signal.RaisedAt = database.ParseTime(raisedAt)
	return signal, err
}

func (repository *Repository) findSignal(teamID string, name string) (*domain.TeamSignal, error) {
	row := repository.database.QueryRow(`SELECT `+signalColumns+` FROM team_signals WHERE lead_task_id = ? AND name = ?`, teamID, name)
	signal, err := scanSignal(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the signal %s: %w", name, err)
	}
	return &signal, nil
}

func (repository *Repository) signals(teamID string) ([]domain.TeamSignal, error) {
	rows, err := repository.database.Query(`SELECT `+signalColumns+` FROM team_signals WHERE lead_task_id = ? ORDER BY raised_at`, teamID)
	if err != nil {
		return nil, fmt.Errorf("listing the signals: %w", err)
	}
	defer rows.Close()
	signals := []domain.TeamSignal{}
	for rows.Next() {
		signal, err := scanSignal(rows.Scan)
		if err != nil {
			return nil, err
		}
		signals = append(signals, signal)
	}
	return signals, rows.Err()
}

func (repository *Repository) addWait(teamID string, name string, waiting Recipient) error {
	_, err := repository.database.Exec(`INSERT OR REPLACE INTO team_signal_waits (lead_task_id, name, task_id, terminal_id) VALUES (?, ?, ?, ?)`,
		teamID, name, waiting.TaskID, waiting.TerminalID)
	if err != nil {
		return fmt.Errorf("waiting for the signal %s: %w", name, err)
	}
	return nil
}

func (repository *Repository) removeWait(teamID string, name string, taskID string) error {
	_, err := repository.database.Exec(`DELETE FROM team_signal_waits WHERE lead_task_id = ? AND name = ? AND task_id = ?`, teamID, name, taskID)
	return err
}

// waits returns the signals each task of the team waits for, by task.
func (repository *Repository) waits(teamID string) (map[string][]string, error) {
	rows, err := repository.database.Query(`SELECT task_id, name FROM team_signal_waits WHERE lead_task_id = ? ORDER BY name`, teamID)
	if err != nil {
		return nil, fmt.Errorf("listing the waits: %w", err)
	}
	defer rows.Close()
	waits := map[string][]string{}
	for rows.Next() {
		var taskID, name string
		if err := rows.Scan(&taskID, &name); err != nil {
			return nil, err
		}
		waits[taskID] = append(waits[taskID], name)
	}
	return waits, rows.Err()
}

// waiting returns the agents that wait for a signal.
func (repository *Repository) waiting(teamID string, name string) ([]Recipient, error) {
	rows, err := repository.database.Query(`SELECT task_id, terminal_id FROM team_signal_waits WHERE lead_task_id = ? AND name = ?`, teamID, name)
	if err != nil {
		return nil, fmt.Errorf("listing who waits for the signal %s: %w", name, err)
	}
	defer rows.Close()
	waiting := []Recipient{}
	for rows.Next() {
		var recipient Recipient
		if err := rows.Scan(&recipient.TaskID, &recipient.TerminalID); err != nil {
			return nil, err
		}
		waiting = append(waiting, recipient)
	}
	return waiting, rows.Err()
}

// queue keeps a message until delivered, in place of an older one to the
// same task on the same subject.
func (repository *Repository) queue(queued message, now time.Time) error {
	_, err := repository.database.Exec(`INSERT OR REPLACE INTO team_messages (id, task_id, terminal_id, subject, content, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		queued.ID, queued.Recipient.TaskID, queued.Recipient.TerminalID, queued.Subject, queued.Content, database.FormatTime(now))
	if err != nil {
		return fmt.Errorf("queueing a team message: %w", err)
	}
	return nil
}

// queued returns the messages not delivered yet, the oldest first.
func (repository *Repository) queued() ([]message, error) {
	rows, err := repository.database.Query(`SELECT id, task_id, terminal_id, subject, content FROM team_messages ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("listing the team messages: %w", err)
	}
	defer rows.Close()
	messages := []message{}
	for rows.Next() {
		var current message
		if err := rows.Scan(&current.ID, &current.Recipient.TaskID, &current.Recipient.TerminalID, &current.Subject, &current.Content); err != nil {
			return nil, err
		}
		messages = append(messages, current)
	}
	return messages, rows.Err()
}

func (repository *Repository) removeMessage(messageID string) error {
	_, err := repository.database.Exec(`DELETE FROM team_messages WHERE id = ?`, messageID)
	return err
}
