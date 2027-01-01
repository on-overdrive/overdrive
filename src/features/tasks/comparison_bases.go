package tasks

import (
	"fmt"
	"strings"
)

// ComparisonBases returns the branch each task compares its changes with, for
// those that do not use that of their project.
func (service *Service) ComparisonBases() (map[string]string, error) {
	return service.repository.ComparisonBases()
}

// SetComparisonBase chooses the branch a task compares its changes with; empty
// for that of its project.
func (service *Service) SetComparisonBase(taskID string, branch string) error {
	return service.repository.setComparisonBase(taskID, strings.TrimSpace(branch))
}

// ComparisonBases is the method of this name of the service.
func (repository *Repository) ComparisonBases() (map[string]string, error) {
	rows, err := repository.database.Query(`SELECT task_id, branch FROM task_comparison_bases`)
	if err != nil {
		return nil, fmt.Errorf("listing the branches the tasks compare with: %w", err)
	}
	defer rows.Close()
	bases := map[string]string{}
	for rows.Next() {
		var taskID, branch string
		if err := rows.Scan(&taskID, &branch); err != nil {
			return nil, fmt.Errorf("reading the branch a task compares with: %w", err)
		}
		bases[taskID] = branch
	}
	return bases, rows.Err()
}

func (repository *Repository) setComparisonBase(taskID string, branch string) error {
	statement, arguments := `DELETE FROM task_comparison_bases WHERE task_id = ?`, []any{taskID}
	if branch != "" {
		// A task deleted meanwhile keeps nothing.
		statement = `INSERT OR REPLACE INTO task_comparison_bases (task_id, branch) SELECT id, ? FROM tasks WHERE id = ?`
		arguments = []any{branch, taskID}
	}
	if _, err := repository.database.Exec(statement, arguments...); err != nil {
		return fmt.Errorf("saving the branch the task compares with: %w", err)
	}
	return nil
}
