package contexts

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/overdrive-app/overdrive/src/domain"
)

// TaskContextRepository stores the context of each task.
type TaskContextRepository struct {
	database *sql.DB
}

// NewTaskContextRepository returns a repository backed by the database.
func NewTaskContextRepository(connection *sql.DB) *TaskContextRepository {
	return &TaskContextRepository{database: connection}
}

// Find returns the context of a task, empty when none was saved.
func (repository *TaskContextRepository) Find(taskID string) (domain.TaskContext, error) {
	taskContext := domain.TaskContext{TaskID: taskID, PinnedFiles: []string{}}
	var pinnedFiles string
	err := repository.database.QueryRow(`SELECT notes, issue_description, pinned_files FROM task_contexts WHERE task_id = ?`, taskID).
		Scan(&taskContext.Notes, &taskContext.IssueDescription, &pinnedFiles)
	if errors.Is(err, sql.ErrNoRows) {
		return taskContext, nil
	}
	if err != nil {
		return taskContext, fmt.Errorf("reading the task context: %w", err)
	}
	_ = json.Unmarshal([]byte(pinnedFiles), &taskContext.PinnedFiles)
	return taskContext, nil
}

// Save stores the context of a task.
func (repository *TaskContextRepository) Save(taskContext domain.TaskContext) error {
	if taskContext.PinnedFiles == nil {
		taskContext.PinnedFiles = []string{}
	}
	pinnedFiles, err := json.Marshal(taskContext.PinnedFiles)
	if err != nil {
		return err
	}
	_, err = repository.database.Exec(`INSERT INTO task_contexts (task_id, notes, issue_description, pinned_files) VALUES (?, ?, ?, ?)
		ON CONFLICT (task_id) DO UPDATE SET notes = excluded.notes, issue_description = excluded.issue_description, pinned_files = excluded.pinned_files`,
		taskContext.TaskID, taskContext.Notes, taskContext.IssueDescription, string(pinnedFiles))
	if err != nil {
		return fmt.Errorf("saving the task context: %w", err)
	}
	return nil
}
