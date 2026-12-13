package activity

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

// Repository stores the activity of each day, by the source it was read from.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

// Days adds up the sources of each day, oldest first.
func (repository *Repository) Days() ([]Day, error) {
	rows, err := repository.database.Query(`SELECT day, SUM(sessions), SUM(commits), SUM(lines_added), SUM(lines_removed), SUM(pull_requests_opened), SUM(pull_requests_merged)
		FROM daily_activity GROUP BY day ORDER BY day`)
	if err != nil {
		return nil, fmt.Errorf("listing the daily activity: %w", err)
	}
	defer rows.Close()

	days := []Day{}
	for rows.Next() {
		var day Day
		if err := rows.Scan(&day.Day, &day.Sessions, &day.Commits, &day.LinesAdded, &day.LinesRemoved, &day.PullRequestsOpened, &day.PullRequestsMerged); err != nil {
			return nil, fmt.Errorf("reading the daily activity: %w", err)
		}
		days = append(days, day)
	}
	return days, rows.Err()
}

// Keep records the days read from a source. A day known already keeps the
// larger counts: what it was counted from may be gone since, such as the
// branch of a finished task.
func (repository *Repository) Keep(source string, days dayCounter) error {
	transaction, err := repository.database.Begin()
	if err != nil {
		return fmt.Errorf("recording the daily activity: %w", err)
	}
	defer transaction.Rollback()
	for _, day := range days {
		if _, err := transaction.Exec(`
			INSERT INTO daily_activity (day, source, sessions, commits, lines_added, lines_removed, pull_requests_opened, pull_requests_merged)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (day, source) DO UPDATE SET
				sessions = MAX(sessions, excluded.sessions),
				commits = MAX(commits, excluded.commits),
				lines_added = MAX(lines_added, excluded.lines_added),
				lines_removed = MAX(lines_removed, excluded.lines_removed),
				pull_requests_opened = MAX(pull_requests_opened, excluded.pull_requests_opened),
				pull_requests_merged = MAX(pull_requests_merged, excluded.pull_requests_merged)`,
			day.Day, source, day.Sessions, day.Commits, day.LinesAdded, day.LinesRemoved, day.PullRequestsOpened, day.PullRequestsMerged); err != nil {
			return fmt.Errorf("recording the activity of %s: %w", day.Day, err)
		}
	}
	return transaction.Commit()
}

// ReadAt is when a source was last read whole; zero when it never was.
func (repository *Repository) ReadAt(source string) (time.Time, error) {
	var readAt string
	err := repository.database.QueryRow(`SELECT read_at FROM activity_readings WHERE source = ?`, source).Scan(&readAt)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("reading when %s was read: %w", source, err)
	}
	return database.ParseTime(readAt), nil
}

// MarkRead records that a source was read whole.
func (repository *Repository) MarkRead(source string, readAt time.Time) error {
	_, err := repository.database.Exec(`INSERT INTO activity_readings (source, read_at) VALUES (?, ?)
		ON CONFLICT (source) DO UPDATE SET read_at = excluded.read_at`, source, database.FormatTime(readAt))
	if err != nil {
		return fmt.Errorf("recording when %s was read: %w", source, err)
	}
	return nil
}
