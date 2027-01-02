package workflows

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

const testColumns = `task_id, state, writer, written_at, nothing_to_test, problem, cases, written_for, fingerprint, failed_at`

func scanTestList(source row) (TestList, error) {
	var list TestList
	var writtenAt, failedAt, cases string
	if err := source.Scan(&list.TaskID, &list.State, &list.Writer, &writtenAt, &list.NothingToTest, &list.Problem, &cases,
		&list.writtenFor, &list.fingerprint, &failedAt); err != nil {
		return TestList{}, err
	}
	list.WrittenAt, list.FailedAt = database.ParseTime(writtenAt), database.ParseTime(failedAt)
	if err := json.Unmarshal([]byte(cases), &list.Cases); err != nil {
		return TestList{}, fmt.Errorf("reading the cases to test: %w", err)
	}
	return list, nil
}

// testList returns the list of a task, empty without one.
func (repository *Repository) testList(taskID string) (TestList, error) {
	list, err := scanTestList(repository.database.QueryRow(`SELECT `+testColumns+` FROM workflow_tests WHERE task_id = ?`, taskID))
	if errors.Is(err, sql.ErrNoRows) {
		return TestList{TaskID: taskID, Cases: []TestCase{}}, nil
	}
	if err != nil {
		return TestList{TaskID: taskID, Cases: []TestCase{}}, fmt.Errorf("reading the list of cases to test: %w", err)
	}
	return list, nil
}

func (repository *Repository) testLists() ([]TestList, error) {
	rows, err := repository.database.Query(`SELECT ` + testColumns + ` FROM workflow_tests ORDER BY task_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the cases to test: %w", err)
	}
	defer rows.Close()
	lists := []TestList{}
	for rows.Next() {
		list, err := scanTestList(rows)
		if err != nil {
			return nil, fmt.Errorf("reading a list of cases to test: %w", err)
		}
		lists = append(lists, list)
	}
	return lists, rows.Err()
}

func (repository *Repository) saveTestList(list TestList) error {
	cases, err := json.Marshal(list.Cases)
	if err != nil {
		return fmt.Errorf("writing the cases to test: %w", err)
	}
	_, err = repository.database.Exec(`INSERT OR REPLACE INTO workflow_tests (`+testColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		list.TaskID, string(list.State), list.Writer, database.FormatTime(list.WrittenAt), list.NothingToTest, list.Problem, string(cases),
		list.writtenFor, list.fingerprint, database.FormatTime(list.FailedAt))
	if err != nil {
		return fmt.Errorf("saving the cases to test: %w", err)
	}
	return nil
}

// interruptTests marks the lists that were being written, or waited to be,
// when the application closed.
func (repository *Repository) interruptTests() error {
	_, err := repository.database.Exec(`UPDATE workflow_tests SET state = ? WHERE state IN (?, ?)`,
		string(TestsInterrupted), string(TestsWriting), string(TestsWaiting))
	if err != nil {
		return fmt.Errorf("recording the lists of cases that were not written: %w", err)
	}
	return nil
}

// reportTo is what the agent that brought a task where it is said of its work.
func (repository *Repository) reportTo(current place) (string, error) {
	history, err := repository.moves(current.taskID)
	return current.lastReport(history), err
}
