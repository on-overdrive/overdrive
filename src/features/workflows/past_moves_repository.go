package workflows

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

const kindColumns = `workflow_id, from_stage_id, from_stage, to_stage_id, to_stage, moved_by, checks, stopped, base, unconfined, act, agent`

// targets returns where the columns of a kind go, and its base apart.
func (kind *MoveKind) targets(base *string) []any {
	return []any{&kind.WorkflowID, &kind.FromStageID, &kind.FromStage, &kind.ToStageID, &kind.ToStage, &kind.MovedBy,
		&kind.Checks, &kind.Stopped, base, &kind.Unconfined, &kind.Act, &kind.Agent}
}

// withBase reads the base of a kind, and returns the files in conflict.
func (kind *MoveKind) withBase(encoded string) ([]string, error) {
	if encoded == "" {
		return []string{}, nil
	}
	base := BaseStep{Files: []string{}}
	err := json.Unmarshal([]byte(encoded), &base)
	kind.BaseResult, kind.BaseBranch, kind.BaseStale = base.Result, base.Branch, base.Stale
	return base.Files, err
}

// selectEvents reads events as lines of their own. The lengths tell whether
// there is a report or an output without reading them.
const selectEvents = `SELECT id, task_id, moved_at, octet_length(report) + octet_length(output) > 0, ` + kindColumns + ` FROM workflow_moves `

func (repository *Repository) events(query string, arguments ...any) ([]PastLine, error) {
	rows, err := repository.database.Query(query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("listing the history of the factory: %w", err)
	}
	defer rows.Close()

	events := []PastLine{}
	for rows.Next() {
		var line PastLine
		var event PastEvent
		var movedAt, base string
		targets := append([]any{&event.ID, &line.TaskID, &movedAt, &line.Detailed}, line.Kind.targets(&base)...)
		if err := rows.Scan(targets...); err != nil {
			return nil, fmt.Errorf("reading a line of the history: %w", err)
		}
		event.MovedAt = database.ParseTime(movedAt)
		if event.Files, err = line.Kind.withBase(base); err != nil {
			return nil, fmt.Errorf("reading the base of a line of the history: %w", err)
		}
		line.Events = []PastEvent{event}
		events = append(events, line)
	}
	return events, rows.Err()
}

func pastEventsQuery(taskID string) (string, []any) {
	if taskID == "" {
		return selectEvents + `ORDER BY id`, nil
	}
	return selectEvents + `WHERE task_id = ? ORDER BY id`, []any{taskID}
}

// pastEvents returns what happened to a task, or to all without one, from the
// oldest.
func (repository *Repository) pastEvents(taskID string) ([]PastLine, error) {
	query, arguments := pastEventsQuery(taskID)
	return repository.events(query, arguments...)
}

const selectEventsAgain = selectEvents + `WHERE id IN (SELECT value FROM json_each(?))`

// refresh has lines read before tell what their events are now, without those
// that are gone.
func (repository *Repository) refresh(lines []PastLine) error {
	identifiers := []int64{}
	for _, line := range lines {
		for _, event := range line.Events {
			identifiers = append(identifiers, event.ID)
		}
	}
	encoded, err := json.Marshal(identifiers)
	if err != nil {
		return fmt.Errorf("writing the lines of the history to read: %w", err)
	}
	found, err := repository.events(selectEventsAgain, string(encoded))
	if err != nil {
		return err
	}
	byID := map[int64]PastLine{}
	for _, line := range found {
		byID[line.Events[0].ID] = line
	}
	for index := range lines {
		line := &lines[index]
		events := line.Events
		line.Events, line.Detailed = []PastEvent{}, false
		for _, event := range events {
			now, there := byID[event.ID]
			if !there {
				continue
			}
			if len(line.Events) == 0 {
				line.Kind = now.Kind
			}
			line.Events = append(line.Events, now.Events...)
			line.Detailed = line.Detailed || now.Detailed
		}
	}
	return nil
}

func reportsQuery(taskID string) (string, []any) {
	const everyReport = `SELECT id, report FROM workflow_moves WHERE octet_length(report) > 0`
	if taskID == "" {
		return everyReport, nil
	}
	return everyReport + ` AND task_id = ?`, []any{taskID}
}

// reportsWith returns the events whose report holds a folded text.
func (repository *Repository) reportsWith(text string, taskID string) (map[int64]bool, error) {
	query, arguments := reportsQuery(taskID)
	rows, err := repository.database.Query(query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("searching the reports: %w", err)
	}
	defer rows.Close()

	found := map[int64]bool{}
	fold := newFolder()
	for rows.Next() {
		var identifier int64
		var report string
		if err := rows.Scan(&identifier, &report); err != nil {
			return nil, fmt.Errorf("searching a report: %w", err)
		}
		if strings.Contains(fold.fold(report), text) {
			found[identifier] = true
		}
	}
	return found, rows.Err()
}

func (repository *Repository) historyChoices() (HistoryChoices, error) {
	choices := HistoryChoices{Kinds: []MoveKind{}}
	for column, values := range map[string]*[]string{"task_id": &choices.TaskIDs, "workflow_id": &choices.WorkflowIDs, "agent": &choices.Agents} {
		var err error
		if *values, err = repository.valuesInMoves(column); err != nil {
			return choices, err
		}
	}
	rows, err := repository.database.Query(`SELECT DISTINCT ` + kindColumns + ` FROM workflow_moves`)
	if err != nil {
		return choices, fmt.Errorf("listing the kinds of events: %w", err)
	}
	defer rows.Close()

	known := map[MoveKind]bool{}
	for rows.Next() {
		var kind MoveKind
		var base string
		if err := rows.Scan(kind.targets(&base)...); err != nil {
			return choices, fmt.Errorf("reading a kind of event: %w", err)
		}
		if _, err := kind.withBase(base); err != nil {
			return choices, fmt.Errorf("reading the base of a kind of event: %w", err)
		}
		// Bases that differ by their files alone are of the same kind.
		if !known[kind] {
			known[kind] = true
			choices.Kinds = append(choices.Kinds, kind)
		}
	}
	return choices, rows.Err()
}

func valuesQuery(column string) string {
	return `SELECT DISTINCT ` + column + ` FROM workflow_moves ORDER BY ` + column
}

// valuesInMoves returns the values a column of the history has, each once.
func (repository *Repository) valuesInMoves(column string) ([]string, error) {
	rows, err := repository.database.Query(valuesQuery(column))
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

// folded returns a text as it is searched: without case nor accents, with plain
// spaces and quotes. The interface folds what it shows the same way.
func folded(text string) string { return newFolder().fold(text) }

// folder folds texts, and remembers the letters it met: most are not ASCII in
// few ways, and reports are many.
type folder struct {
	letters map[rune]string
	builder strings.Builder
}

func newFolder() *folder { return &folder{letters: map[rune]string{}} }

func (folder *folder) fold(text string) string {
	folder.builder.Reset()
	folder.builder.Grow(len(text))
	for _, letter := range text {
		switch {
		case letter >= 'A' && letter <= 'Z':
			folder.builder.WriteByte(byte(letter) + 'a' - 'A')
		case letter == '\n' || letter == '\t' || letter == '\r':
			folder.builder.WriteByte(' ')
		case letter < unicode.MaxASCII:
			folder.builder.WriteByte(byte(letter))
		default:
			plain, met := folder.letters[letter]
			if !met {
				plain = plainLetter(letter)
				folder.letters[letter] = plain
			}
			folder.builder.WriteString(plain)
		}
	}
	return folder.builder.String()
}

func plainLetter(letter rune) string {
	switch {
	case letter == '’' || letter == '‘':
		return "'"
	case unicode.IsSpace(letter):
		return " "
	}
	return strings.ToLower(strings.Map(func(part rune) rune {
		if unicode.Is(unicode.Mn, part) {
			return -1
		}
		return part
	}, norm.NFD.String(string(letter))))
}
