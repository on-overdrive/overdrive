package workflows

import (
	"slices"
	"strings"
	"sync"
	"time"
)

// historyPageSize is how many lines a page of the history holds.
const historyPageSize = 50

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

// MoveKind is all that tells a line of the history from another, but its task
// and its time: lines in a row of the same kind are one.
type MoveKind struct {
	WorkflowID  string      `json:"workflowId"`
	FromStageID string      `json:"fromStageId"`
	FromStage   string      `json:"fromStage"`
	ToStageID   string      `json:"toStageId"`
	ToStage     string      `json:"toStage"`
	MovedBy     Mover       `json:"movedBy"`
	Checks      CheckResult `json:"checks"`
	// BaseResult is empty when the base was not looked for.
	BaseResult BaseResult `json:"baseResult"`
	BaseBranch string     `json:"baseBranch"`
	BaseStale  bool       `json:"baseStale"`
	Stopped    bool       `json:"stopped"`
	Unconfined bool       `json:"unconfined"`
	Act        Act        `json:"act"`
	// Agent is the provider of the agent the task had then; empty when unknown.
	Agent string `json:"agent"`
}

// PastEvent is one of the events a line of the history tells.
type PastEvent struct {
	ID      int64     `json:"id"`
	MovedAt time.Time `json:"movedAt"`
	// Files are those in conflict with the base.
	Files []string `json:"files"`
}

// PastLine tells what happened to a task, once or several times in a row. What
// was said and printed is left to Moves: it may be long.
type PastLine struct {
	TaskID string   `json:"taskId"`
	Kind   MoveKind `json:"kind"`
	// Events are the newest first.
	Events []PastEvent `json:"events"`
	// Detailed tells that one of them has a report or an output.
	Detailed bool `json:"detailed"`
	// Reported tells that the search found one of their reports.
	Reported bool `json:"reported"`
}

// HistorySearch is what the user looks for in the history. They look for what
// they see, in their language, which only the interface knows: it tells which
// tasks and kinds of lines show the text, and the reports are read here.
type HistorySearch struct {
	// Text is taken as it is, but for its case and accents; empty for no search.
	Text    string     `json:"text"`
	TaskIDs []string   `json:"taskIds"`
	Kinds   []MoveKind `json:"kinds"`
}

// HistoryFilter tells which page of the history of the factory to read.
type HistoryFilter struct {
	// TaskID keeps the lines of a task; empty for all.
	TaskID string `json:"taskId"`
	// Agent keeps those of a provider; empty for all.
	Agent string `json:"agent"`
	// AgentUnknown keeps those that do not tell their agent.
	AgentUnknown bool          `json:"agentUnknown"`
	Result       MoveResult    `json:"result"`
	Search       HistorySearch `json:"search"`
	// Page counts from 1.
	Page int `json:"page"`
	// Reading is that of the page shown before, to turn the pages of the same
	// history whatever happened since; 0 for the history as it is now.
	Reading int `json:"reading"`
}

// HistoryPage is a page of the history of the factory.
type HistoryPage struct {
	// Lines are the newest first.
	Lines []PastLine `json:"lines"`
	// Page is the one asked for, or the last one when there are fewer.
	Page    int `json:"page"`
	Pages   int `json:"pages"`
	Reading int `json:"reading"`
}

// HistoryChoices is what the whole history holds, each once.
type HistoryChoices struct {
	TaskIDs     []string `json:"taskIds"`
	WorkflowIDs []string `json:"workflowIds"`
	// Agents have an empty one when some lines do not tell theirs.
	Agents []string   `json:"agents"`
	Kinds  []MoveKind `json:"kinds"`
}

// keptHistory is the last history read, as its pages showed it. There is one:
// only the page on screen turns.
type keptHistory struct {
	mutex   sync.Mutex
	reading int
	lines   []PastLine
}

// HistoryChoices returns what the history can be filtered by.
func (service *Service) HistoryChoices() (HistoryChoices, error) {
	return service.repository.historyChoices()
}

// PastMoves returns a page of what happened to the tasks of every workflow, the
// newest first. The lines of a deleted task are among them, without what was
// said. What repeats is one line, whatever is filtered: a page never cuts it.
func (service *Service) PastMoves(filter HistoryFilter) (HistoryPage, error) {
	if !slices.Contains([]MoveResult{"", MovePassed, MoveFailed, MoveCut}, filter.Result) {
		return HistoryPage{}, invalid("the history has no result “" + string(filter.Result) + "”")
	}
	kept := &service.history
	kept.mutex.Lock()
	defer kept.mutex.Unlock()
	if turned := filter.Reading != 0 && filter.Reading == kept.reading; !turned {
		lines, err := service.repository.pastLines(filter)
		if err != nil {
			return HistoryPage{}, err
		}
		kept.reading, kept.lines = kept.reading+1, lines
		return kept.page(filter.Page), nil
	}
	page := kept.page(filter.Page)
	// The lines stay in their place, and tell what became of them.
	err := service.repository.refresh(page.Lines)
	page.Lines = slices.DeleteFunc(page.Lines, func(line PastLine) bool { return len(line.Events) == 0 })
	return page, err
}

func (kept *keptHistory) page(number int) HistoryPage {
	pages := max(1, (len(kept.lines)+historyPageSize-1)/historyPageSize)
	number = min(max(number, 1), pages)
	start := (number - 1) * historyPageSize
	lines := slices.Clone(kept.lines[start:min(start+historyPageSize, len(kept.lines))])
	return HistoryPage{Lines: lines, Page: number, Pages: pages, Reading: kept.reading}
}

// stays reports whether the task stayed in its stage.
func (kind MoveKind) stays() bool {
	return kind.FromStageID != "" && kind.FromStageID == kind.ToStageID
}

// changesHands reports whether the task went from the agent to the user or the
// other way, where it was.
func (kind MoveKind) changesHands() bool {
	return kind.stays() && kind.MovedBy == MoverUser && kind.Act != ActResumed
}

// undoes reports whether a change of hands undoes the one before. Lines
// written before acts were kept do not tell which way they went.
func (kind MoveKind) undoes(last MoveKind) bool {
	return kind.changesHands() && last.changesHands() && (kind.Act == "" || last.Act == "" || kind.Act != last.Act)
}

func (kind MoveKind) ended(result MoveResult) bool {
	switch result {
	case MovePassed:
		return kind.Checks == CheckPassed
	case MoveFailed:
		base := &BaseStep{Result: kind.BaseResult}
		return kind.Checks == CheckFailed || kind.Checks == CheckChanged || kind.Stopped || base.stops()
	case MoveCut:
		return kind.Checks == CheckCancelled || kind.Checks == CheckInterrupted
	default:
		return true
	}
}

// grouped makes lines of what happened to the tasks, given from the oldest:
// what repeats in a task is one, even when others moved meanwhile, and two
// changes of hands that undo each other are none.
func grouped(events []PastLine) []PastLine {
	byTask := map[string][]PastLine{}
	for _, event := range events {
		lines := byTask[event.TaskID]
		last := len(lines) - 1
		switch {
		case last >= 0 && event.Kind.undoes(lines[last].Kind):
			if lines[last].Events = lines[last].Events[1:]; len(lines[last].Events) == 0 {
				lines = lines[:last]
			}
		case last >= 0 && lines[last].Kind == event.Kind:
			lines[last].Events = slices.Insert(lines[last].Events, 0, event.Events...)
			lines[last].Detailed = lines[last].Detailed || event.Detailed
		default:
			lines = append(lines, event)
		}
		byTask[event.TaskID] = lines
	}
	all := []PastLine{}
	for _, lines := range byTask {
		all = append(all, lines...)
	}
	slices.SortFunc(all, func(one, other PastLine) int {
		if order := other.Events[0].MovedAt.Compare(one.Events[0].MovedAt); order != 0 {
			return order
		}
		return int(other.Events[0].ID - one.Events[0].ID)
	})
	return all
}

// keeps reports whether a line passes the filters, the search apart.
func (filter HistoryFilter) keeps(line PastLine) bool {
	known := !filter.AgentUnknown && filter.Agent == ""
	return (known || line.Kind.Agent == filter.Agent) && line.Kind.ended(filter.Result)
}

// pastLines returns every line that passes the filter.
func (repository *Repository) pastLines(filter HistoryFilter) ([]PastLine, error) {
	events, err := repository.pastEvents(filter.TaskID)
	if err != nil {
		return nil, err
	}
	lines := slices.DeleteFunc(grouped(events), func(line PastLine) bool { return !filter.keeps(line) })
	text := strings.TrimSpace(folded(filter.Search.Text))
	if text == "" {
		return lines, nil
	}
	reported, err := repository.reportsWith(text, filter.TaskID)
	if err != nil {
		return nil, err
	}
	tasks, kinds := setOf(filter.Search.TaskIDs), setOf(filter.Search.Kinds)
	found := []PastLine{}
	for _, line := range lines {
		line.Reported = slices.ContainsFunc(line.Events, func(event PastEvent) bool { return reported[event.ID] })
		if line.Reported || tasks[line.TaskID] || kinds[line.Kind] {
			found = append(found, line)
		}
	}
	return found, nil
}

func setOf[Value comparable](values []Value) map[Value]bool {
	set := make(map[Value]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}
