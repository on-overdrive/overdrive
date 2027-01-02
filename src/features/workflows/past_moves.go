package workflows

import (
	"fmt"
	"strings"
)

// MoveResult keeps, in the history, the lines that ended a given way.
type MoveResult string

// Move results; empty for every line.
const (
	// MovePassed keeps the lines whose checks passed.
	MovePassed MoveResult = "passed"
	// MoveFailed keeps those whose checks failed, whose base did not come in,
	// or whose task came back too often.
	MoveFailed MoveResult = "failed"
	// MoveCut keeps those whose checks were stopped before their end.
	MoveCut MoveResult = "cut"
)

// resultConditions are written here alone: nothing the user types is in them.
var resultConditions = map[MoveResult]string{
	MovePassed: `checks = 'passed'`,
	MoveFailed: `(checks IN ('failed', 'changed') OR stopped = 1
		OR (base <> '' AND json_extract(base, '$.result') IN ('conflicts', 'blocked', 'unknown')))`,
	MoveCut: `checks IN ('cancelled', 'interrupted')`,
}

// HistoryFilter tells which lines of the history of the factory to read.
type HistoryFilter struct {
	// TaskID keeps those of a task; empty for all.
	TaskID string `json:"taskId"`
	// Agent keeps those of a provider; empty for all.
	Agent string `json:"agent"`
	// AgentUnknown keeps those that do not tell their agent.
	AgentUnknown bool       `json:"agentUnknown"`
	Result       MoveResult `json:"result"`
	// Limit is how many lines to read, from the newest.
	Limit int `json:"limit"`
}

// PastMove is a line of the history of the factory. Its move comes without its
// report and its output, which Moves gives: they may be long.
type PastMove struct {
	TaskID string   `json:"taskId"`
	Move   TaskMove `json:"move"`
	// Detailed tells that the move has a report or an output.
	Detailed bool `json:"detailed"`
}

// PastMoves is the newest part of the history of the factory.
type PastMoves struct {
	// Moves are the newest first.
	Moves []PastMove `json:"moves"`
	// More tells that older ones follow.
	More bool `json:"more"`
	// TaskIDs and Agents are those of the whole history, whatever the filter,
	// with an empty agent when some lines do not tell theirs.
	TaskIDs []string `json:"taskIds"`
	Agents  []string `json:"agents"`
}

// PastMoves returns what happened to the tasks of every workflow, the newest
// first. The lines of a deleted task are among them, without what was said.
func (service *Service) PastMoves(filter HistoryFilter) (PastMoves, error) {
	if filter.Limit <= 0 {
		return PastMoves{}, invalid("tell how many lines of the history to read")
	}
	if _, known := resultConditions[filter.Result]; filter.Result != "" && !known {
		return PastMoves{}, invalid("the history has no result “" + string(filter.Result) + "”")
	}
	return service.repository.pastMoves(filter)
}

// conditions returns what the filter asks of a line, and its arguments.
func (filter HistoryFilter) conditions() (string, []any) {
	conditions, arguments := []string{"1 = 1"}, []any{}
	if filter.TaskID != "" {
		conditions, arguments = append(conditions, "task_id = ?"), append(arguments, filter.TaskID)
	}
	if filter.Agent != "" || filter.AgentUnknown {
		conditions, arguments = append(conditions, "agent = ?"), append(arguments, filter.Agent)
	}
	if filter.Result != "" {
		conditions = append(conditions, resultConditions[filter.Result])
	}
	return strings.Join(conditions, " AND "), arguments
}

func (repository *Repository) pastMoves(filter HistoryFilter) (PastMoves, error) {
	moves, err := repository.newestMoves(filter)
	if err != nil {
		return PastMoves{}, err
	}
	past := PastMoves{Moves: moves, More: len(moves) > filter.Limit}
	if past.More {
		past.Moves = moves[:filter.Limit]
	}
	if past.TaskIDs, err = repository.valuesInMoves("task_id"); err != nil {
		return PastMoves{}, err
	}
	past.Agents, err = repository.valuesInMoves("agent")
	return past, err
}

// newestMoves returns one line more than the limit when older ones follow.
func (repository *Repository) newestMoves(filter HistoryFilter) ([]PastMove, error) {
	columns := strings.NewReplacer("report,", "'',", "output,", "'',").Replace(moveColumns)
	conditions, arguments := filter.conditions()
	rows, err := repository.database.Query(`SELECT task_id, report <> '' OR output <> '', `+columns+` FROM workflow_moves
		WHERE `+conditions+` ORDER BY moved_at DESC, id DESC LIMIT ?`, append(arguments, filter.Limit+1)...)
	if err != nil {
		return nil, fmt.Errorf("listing the history of the factory: %w", err)
	}
	defer rows.Close()

	moves := []PastMove{}
	for rows.Next() {
		var past PastMove
		if past.Move, err = scanMove(rows, &past.TaskID, &past.Detailed); err != nil {
			return nil, fmt.Errorf("reading a line of the history: %w", err)
		}
		moves = append(moves, past)
	}
	return moves, rows.Err()
}

// valuesInMoves returns the values a column of the history has, each once.
func (repository *Repository) valuesInMoves(column string) ([]string, error) {
	rows, err := repository.database.Query(`SELECT DISTINCT ` + column + ` FROM workflow_moves ORDER BY ` + column)
	if err != nil {
		return nil, fmt.Errorf("listing what the history holds: %w", err)
	}
	defer rows.Close()

	values := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("reading what the history holds: %w", err)
		}
		values = append(values, value)
	}
	return values, rows.Err()
}
