package schedules

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const columns = `id, project_id, title, prompt, provider_identifier, context_profile_identifier,
	recurrence, enabled, next_run_at, last_run_at, last_task_id, last_error, created_at`

// Repository stores the schedules.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

// List returns every schedule, oldest first.
func (repository *Repository) List() ([]Schedule, error) {
	rows, err := repository.database.Query(`SELECT ` + columns + ` FROM schedules ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("listing the schedules: %w", err)
	}
	defer rows.Close()

	schedules := []Schedule{}
	for rows.Next() {
		schedule, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("reading a schedule: %w", err)
		}
		schedules = append(schedules, schedule)
	}
	return schedules, rows.Err()
}

// Find returns one schedule.
func (repository *Repository) Find(id string) (Schedule, error) {
	schedule, err := scan(repository.database.QueryRow(`SELECT `+columns+` FROM schedules WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Schedule{}, failures.New(failures.KindNotFound, "this scheduled task no longer exists")
	}
	if err != nil {
		return Schedule{}, fmt.Errorf("reading the schedule: %w", err)
	}
	return schedule, nil
}

// Save adds the schedule or replaces the one with its identifier.
func (repository *Repository) Save(schedule Schedule) error {
	recurrence, err := json.Marshal(schedule.Recurrence)
	if err != nil {
		return err
	}
	_, err = repository.database.Exec(`INSERT INTO schedules (`+columns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET project_id = excluded.project_id, title = excluded.title,
			prompt = excluded.prompt, provider_identifier = excluded.provider_identifier,
			context_profile_identifier = excluded.context_profile_identifier,
			recurrence = excluded.recurrence, enabled = excluded.enabled,
			next_run_at = excluded.next_run_at, last_run_at = excluded.last_run_at,
			last_task_id = excluded.last_task_id, last_error = excluded.last_error`,
		schedule.ID, schedule.ProjectID, schedule.Title, schedule.Prompt, schedule.ProviderIdentifier,
		schedule.ContextProfileIdentifier, string(recurrence), schedule.Enabled,
		formatOptional(schedule.NextRunAt), formatOptional(schedule.LastRunAt),
		schedule.LastTaskID, schedule.LastError, database.FormatTime(schedule.CreatedAt))
	if err != nil {
		return fmt.Errorf("saving the schedule: %w", err)
	}
	return nil
}

// Delete removes a schedule; a missing one is not an error.
func (repository *Repository) Delete(id string) error {
	if _, err := repository.database.Exec(`DELETE FROM schedules WHERE id = ?`, id); err != nil {
		return fmt.Errorf("deleting the schedule: %w", err)
	}
	return nil
}

type row interface {
	Scan(destinations ...any) error
}

func scan(source row) (Schedule, error) {
	var schedule Schedule
	var recurrence, nextRunAt, lastRunAt, createdAt string
	err := source.Scan(&schedule.ID, &schedule.ProjectID, &schedule.Title, &schedule.Prompt,
		&schedule.ProviderIdentifier, &schedule.ContextProfileIdentifier, &recurrence, &schedule.Enabled,
		&nextRunAt, &lastRunAt, &schedule.LastTaskID, &schedule.LastError, &createdAt)
	if err != nil {
		return Schedule{}, err
	}
	if err := json.Unmarshal([]byte(recurrence), &schedule.Recurrence); err != nil {
		return Schedule{}, fmt.Errorf("reading the recurrence: %w", err)
	}
	schedule.NextRunAt = parseOptional(nextRunAt)
	schedule.LastRunAt = parseOptional(lastRunAt)
	schedule.CreatedAt = database.ParseTime(createdAt)
	return schedule, nil
}

func formatOptional(value *time.Time) string {
	if value == nil {
		return ""
	}
	return database.FormatTime(*value)
}

func parseOptional(value string) *time.Time {
	if value == "" {
		return nil
	}
	parsed := database.ParseTime(value)
	return &parsed
}
