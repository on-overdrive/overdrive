package tasks

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Repository stores tasks.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

const taskColumns = `id, project_id, kind, title, branch, worktree_path, start_point, provider_identifier, context_profile_identifier, status, created_at, updated_at, lead_task_id, lead_terminal_id`

// List returns every task: the worktrees in the order the user gave them,
// after the newer ones, newest first.
func (repository *Repository) List() ([]domain.Task, error) {
	rows, err := repository.database.Query(`SELECT ` + taskColumns + ` FROM tasks ORDER BY position, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("listing tasks: %w", err)
	}
	defer rows.Close()

	tasks := []domain.Task{}
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

// Find returns the task with the identifier.
func (repository *Repository) Find(taskID string) (domain.Task, error) {
	task, err := scanTask(repository.database.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE id = ?`, taskID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Task{}, failures.New(failures.KindNotFound, "task not found")
	}
	return task, err
}

// Save inserts or updates a task.
func (repository *Repository) Save(task domain.Task) error {
	_, err := repository.database.Exec(`
		INSERT INTO tasks (`+taskColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?)
		ON CONFLICT (id) DO UPDATE SET title = excluded.title, branch = excluded.branch,
			worktree_path = excluded.worktree_path, start_point = excluded.start_point,
			provider_identifier = excluded.provider_identifier,
			context_profile_identifier = excluded.context_profile_identifier,
			status = excluded.status, updated_at = excluded.updated_at`,
		task.ID, task.ProjectID, string(task.Kind), task.Title, task.Branch, task.WorktreePath, task.StartPoint,
		task.ProviderIdentifier, task.ContextProfileIdentifier, string(task.Status),
		database.FormatTime(task.CreatedAt), database.FormatTime(task.UpdatedAt), task.LeadTaskID, task.LeadTerminalID)
	if err != nil {
		return fmt.Errorf("saving task %s: %w", task.Title, err)
	}
	return nil
}

// MainOf returns the main workspace of a project, and whether it exists.
func (repository *Repository) MainOf(projectID string) (domain.Task, bool, error) {
	task, err := scanTask(repository.database.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE project_id = ? AND kind = ?`, projectID, string(domain.TaskKindMain)))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Task{}, false, nil
	}
	return task, err == nil, err
}

// Reorder places the worktrees of a project in the order of the list. Their
// positions start at 1, so a worktree created later comes before them.
func (repository *Repository) Reorder(taskIDs []string) error {
	transaction, err := repository.database.Begin()
	if err != nil {
		return fmt.Errorf("reordering the worktrees: %w", err)
	}
	defer transaction.Rollback()
	for index, taskID := range taskIDs {
		if _, err := transaction.Exec(`UPDATE tasks SET position = ? WHERE id = ?`, index+1, taskID); err != nil {
			return fmt.Errorf("reordering the worktrees: %w", err)
		}
	}
	return transaction.Commit()
}

// Delete removes a task and its context, sessions and layout.
func (repository *Repository) Delete(taskID string) error {
	_, err := repository.database.Exec(`DELETE FROM tasks WHERE id = ?`, taskID)
	return err
}

type scanner interface {
	Scan(destinations ...any) error
}

func scanTask(row scanner) (domain.Task, error) {
	var task domain.Task
	var kind, status, createdAt, updatedAt string
	var leadTaskID sql.NullString
	err := row.Scan(&task.ID, &task.ProjectID, &kind, &task.Title, &task.Branch, &task.WorktreePath, &task.StartPoint,
		&task.ProviderIdentifier, &task.ContextProfileIdentifier, &status, &createdAt, &updatedAt, &leadTaskID, &task.LeadTerminalID)
	if err != nil {
		return domain.Task{}, err
	}
	task.Kind = domain.TaskKind(kind)
	task.LeadTaskID = leadTaskID.String
	task.Status = domain.TaskStatus(status)
	task.CreatedAt = database.ParseTime(createdAt)
	task.UpdatedAt = database.ParseTime(updatedAt)
	return task, nil
}
