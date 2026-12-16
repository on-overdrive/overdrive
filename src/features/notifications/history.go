package notifications

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

// Kinds of the entries of the history.
const (
	EntryKindQuestion    = "question"
	EntryKindFinished    = "finished"
	EntryKindFailure     = "failure"
	EntryKindScript      = "script"
	EntryKindSSH         = "ssh"
	EntryKindBuild       = "build"
	EntryKindPullRequest = "pullRequest"
	EntryKindMerged      = "merged"
	EntryKindUsage       = "usage"
)

// historyLimit is the number of entries kept: the oldest go first.
const historyLimit = 500

// Entry is a notification kept in the history, whether the system showed it
// or not.
type Entry struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	TaskID         string    `json:"taskId"`
	TerminalID     string    `json:"terminalId"`
	PullRequestURL string    `json:"pullRequestUrl"`
	Read           bool      `json:"read"`
	CreatedAt      time.Time `json:"createdAt"`
}

// History stores the notifications, newest first.
type History struct {
	database *sql.DB
}

// NewHistory returns a history backed by the database.
func NewHistory(connection *sql.DB) *History {
	return &History{database: connection}
}

const historyColumns = `id, kind, title, body, task_id, terminal_id, pull_request_url, read, created_at`

// Add records an entry and forgets the oldest beyond the limit. It fills the
// identifier and the date.
func (history *History) Add(entry Entry) (Entry, error) {
	entry.ID = domain.NewIdentifier()
	entry.CreatedAt = time.Now()
	_, err := history.database.Exec(`INSERT INTO notification_history (`+historyColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.ID, entry.Kind, entry.Title, entry.Body, entry.TaskID, entry.TerminalID,
		entry.PullRequestURL, entry.Read, database.FormatTime(entry.CreatedAt))
	if err != nil {
		return Entry{}, fmt.Errorf("recording the notification: %w", err)
	}
	_, err = history.database.Exec(`DELETE FROM notification_history WHERE id NOT IN
		(SELECT id FROM notification_history ORDER BY created_at DESC LIMIT ?)`, historyLimit)
	if err != nil {
		return Entry{}, fmt.Errorf("trimming the notification history: %w", err)
	}
	return entry, nil
}

// List returns the entries, newest first.
func (history *History) List() ([]Entry, error) {
	rows, err := history.database.Query(`SELECT ` + historyColumns + ` FROM notification_history ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("listing the notifications: %w", err)
	}
	defer rows.Close()
	entries := []Entry{}
	for rows.Next() {
		var entry Entry
		var createdAt string
		if err := rows.Scan(&entry.ID, &entry.Kind, &entry.Title, &entry.Body, &entry.TaskID,
			&entry.TerminalID, &entry.PullRequestURL, &entry.Read, &createdAt); err != nil {
			return nil, fmt.Errorf("reading a notification: %w", err)
		}
		entry.CreatedAt = database.ParseTime(createdAt)
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// MarkRead marks one entry read.
func (history *History) MarkRead(id string) error {
	if _, err := history.database.Exec(`UPDATE notification_history SET read = 1 WHERE id = ?`, id); err != nil {
		return fmt.Errorf("marking the notification read: %w", err)
	}
	return nil
}

// MarkAllRead marks every entry read.
func (history *History) MarkAllRead() error {
	if _, err := history.database.Exec(`UPDATE notification_history SET read = 1 WHERE read = 0`); err != nil {
		return fmt.Errorf("marking the notifications read: %w", err)
	}
	return nil
}

// MarkTaskRead marks read the entries of a task, once the user looks at it.
// It reports whether one was unread.
func (history *History) MarkTaskRead(taskID string) (bool, error) {
	result, err := history.database.Exec(`UPDATE notification_history SET read = 1 WHERE task_id = ? AND read = 0`, taskID)
	if err != nil {
		return false, fmt.Errorf("marking the notifications of the task read: %w", err)
	}
	changed, err := result.RowsAffected()
	return changed > 0, err
}

// Clear forgets every entry.
func (history *History) Clear() error {
	if _, err := history.database.Exec(`DELETE FROM notification_history`); err != nil {
		return fmt.Errorf("clearing the notifications: %w", err)
	}
	return nil
}

// Unread counts the entries not read yet.
func (history *History) Unread() (int, error) {
	var count int
	if err := history.database.QueryRow(`SELECT COUNT(*) FROM notification_history WHERE read = 0`).Scan(&count); err != nil {
		return 0, fmt.Errorf("counting the unread notifications: %w", err)
	}
	return count, nil
}
