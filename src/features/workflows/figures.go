package workflows

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"time"
)

const day = 24 * time.Hour

// StageFigures tells how the tasks went through a stage over a period.
type StageFigures struct {
	StageID string `json:"stageId"`
	Name    string `json:"name"`
	// Arrived and Left count the tasks each time they came and went.
	Arrived int `json:"arrived"`
	Left    int `json:"left"`
	// MedianSeconds, SlowSeconds and TotalSeconds tell how long those that left
	// had stayed; one in seven stayed longer than SlowSeconds.
	MedianSeconds int64 `json:"medianSeconds"`
	SlowSeconds   int64 `json:"slowSeconds"`
	TotalSeconds  int64 `json:"totalSeconds"`
	// Rounds is how many times, on average, a task came there or failed its
	// checks; zero when none did.
	Rounds float64 `json:"rounds"`
	// Checked counts the tasks whose checks ran there, and PassedFirst those
	// whose checks passed the first time.
	Checked     int `json:"checked"`
	PassedFirst int `json:"passedFirst"`
	// Now counts the tasks there now, since OldestSeconds for the oldest.
	Now           int   `json:"now"`
	OldestSeconds int64 `json:"oldestSeconds"`
}

// Figures tells how a workflow did over a period.
type Figures struct {
	Stages []StageFigures `json:"stages"`
	// FinishedTaskIDs are the tasks that reached the end and stayed there,
	// deleted ones included.
	FinishedTaskIDs []string `json:"finishedTaskIds"`
	// FirstPass counts those that never came back to a stage nor failed a check.
	FirstPass int `json:"firstPass"`
	// MedianSeconds is how long they took, from their arrival in the workflow.
	MedianSeconds int64 `json:"medianSeconds"`
}

// Figures returns the figures of a workflow over the last days; zero for since
// the start.
func (service *Service) Figures(workflowID string, days int) (Figures, error) {
	workflow, err := service.repository.Find(workflowID)
	if err != nil {
		return Figures{}, err
	}
	histories, err := service.repository.historiesOf(workflowID)
	if err != nil {
		return Figures{}, err
	}
	placements, err := service.repository.Placements()
	if err != nil {
		return Figures{}, err
	}
	now := service.now()
	since := time.Time{}
	if days > 0 {
		since = now.Add(-time.Duration(days) * day)
	}
	count := newFigureCount(workflow, since)
	for _, taskID := range slices.Sorted(maps.Keys(histories)) {
		count.add(histories[taskID])
	}
	for _, placement := range placements {
		if placement.WorkflowID == workflowID {
			count.addNow(placement, histories[placement.TaskID], now)
		}
	}
	return count.figures(), nil
}

// stageCount adds up what happened in a stage.
type stageCount struct {
	figures StageFigures
	stays   []time.Duration
	rounds  map[string]int
}

type figureCount struct {
	workflow Workflow
	since    time.Time
	stages   map[string]*stageCount
	finished []string
	first    int
	spans    []time.Duration
}

func newFigureCount(workflow Workflow, since time.Time) *figureCount {
	count := &figureCount{workflow: workflow, since: since, stages: map[string]*stageCount{}, finished: []string{}}
	for _, stage := range workflow.Stages {
		count.stages[stage.ID] = &stageCount{figures: StageFigures{StageID: stage.ID, Name: stage.Name}, rounds: map[string]int{}}
	}
	return count
}

func (count *figureCount) covers(at time.Time) bool { return !at.Before(count.since) }

// enters reports whether a task was not in the factory before a move.
func (move TaskMove) enters() bool { return move.FromStage == "" }

// judged reports whether checks gave a verdict on the work. Those of a task
// that waits for its base, or whose files changed, gave none.
func (move TaskMove) judged() bool {
	return move.Checks == CheckPassed || move.Checks == CheckFailed
}

// add counts the history of a task, oldest first, through every workflow it
// was in.
func (count *figureCount) add(history taskHistory) {
	checked := map[string]bool{}
	var arrival *TaskMove
	for index := range history.moves {
		move := &history.moves[index]
		if stage, found := count.stages[move.FromStageID]; found && move.WorkflowID == count.workflow.ID && move.judged() && !checked[move.FromStageID] {
			checked[move.FromStageID] = true
			stage.addFirstChecks(*move, count.covers(move.MovedAt))
		}
		if !move.arrives() {
			if stage, found := count.stages[move.ToStageID]; found && move.WorkflowID == count.workflow.ID && move.Checks == CheckFailed && count.covers(move.MovedAt) {
				stage.rounds[history.taskID]++
			}
			continue
		}
		// A task that comes in again was out of the factory meanwhile.
		if arrival != nil && !move.enters() && count.covers(move.MovedAt) {
			if stage, found := count.stages[arrival.ToStageID]; found {
				stage.stays = append(stage.stays, move.MovedAt.Sub(arrival.MovedAt))
			}
		}
		arrival = nil
		if move.WorkflowID != count.workflow.ID {
			continue
		}
		arrival = move
		if stage, found := count.stages[move.ToStageID]; found && count.covers(move.MovedAt) {
			stage.figures.Arrived++
			stage.rounds[history.taskID]++
		}
	}
	count.addFinished(history, arrival)
}

func (stage *stageCount) addFirstChecks(move TaskMove, covered bool) {
	if !covered {
		return
	}
	stage.figures.Checked++
	if move.Checks == CheckPassed {
		stage.figures.PassedFirst++
	}
}

// addFinished counts a task that is at the end of the workflow since its last
// arrival.
func (count *figureCount) addFinished(history taskHistory, last *TaskMove) {
	if last == nil || !count.covers(last.MovedAt) {
		return
	}
	if stage, found := count.workflow.stage(last.ToStageID); !found || !stage.Final {
		return
	}
	visited := map[string]bool{}
	first, start := true, time.Time{}
	for _, move := range history.moves {
		if move.WorkflowID != count.workflow.ID {
			continue
		}
		if start.IsZero() {
			start = move.MovedAt
		}
		if move.Checks == CheckFailed || move.arrives() && visited[move.ToStageID] {
			first = false
		}
		visited[move.ToStageID] = true
	}
	count.finished = append(count.finished, history.taskID)
	count.spans = append(count.spans, last.MovedAt.Sub(start))
	if first {
		count.first++
	}
}

func (count *figureCount) addNow(placement Placement, history taskHistory, now time.Time) {
	stage, found := count.stages[placement.StageID]
	if !found {
		return
	}
	stage.figures.Now++
	if arrival, found := lastArrival(history.moves); found {
		stage.figures.OldestSeconds = max(stage.figures.OldestSeconds, seconds(now.Sub(arrival.MovedAt)))
	}
}

func (count *figureCount) figures() Figures {
	figures := Figures{
		Stages: []StageFigures{}, FinishedTaskIDs: count.finished, FirstPass: count.first, MedianSeconds: percentile(count.spans, 0.5),
	}
	for _, stage := range count.workflow.Stages {
		counted := count.stages[stage.ID]
		counted.figures.Left = len(counted.stays)
		counted.figures.MedianSeconds = percentile(counted.stays, 0.5)
		counted.figures.SlowSeconds = percentile(counted.stays, 0.85)
		for _, stay := range counted.stays {
			counted.figures.TotalSeconds += seconds(stay)
		}
		rounds := 0
		for _, of := range counted.rounds {
			rounds += of
		}
		if len(counted.rounds) > 0 {
			counted.figures.Rounds = float64(rounds) / float64(len(counted.rounds))
		}
		figures.Stages = append(figures.Stages, counted.figures)
	}
	return figures
}

func seconds(duration time.Duration) int64 { return int64(duration / time.Second) }

// percentile is the shortest duration that this share of them does not
// exceed; zero without any.
func percentile(durations []time.Duration, share float64) int64 {
	if len(durations) == 0 {
		return 0
	}
	sorted := slices.SortedFunc(slices.Values(durations), cmp.Compare[time.Duration])
	return seconds(sorted[int(math.Ceil(share*float64(len(sorted))))-1])
}

// taskHistory is the moves of a task, oldest first.
type taskHistory struct {
	taskID string
	moves  []TaskMove
}

// historiesOf returns the whole history of the tasks that were once in a
// workflow, by task.
func (repository *Repository) historiesOf(workflowID string) (map[string]taskHistory, error) {
	rows, err := repository.database.Query(`SELECT task_id, `+moveColumns+` FROM workflow_moves
		WHERE task_id IN (SELECT task_id FROM workflow_moves WHERE workflow_id = ?) ORDER BY id`, workflowID)
	if err != nil {
		return nil, fmt.Errorf("listing the moves of the workflow: %w", err)
	}
	defer rows.Close()
	histories := map[string]taskHistory{}
	for rows.Next() {
		var taskID string
		move, err := scanMove(rows, &taskID)
		if err != nil {
			return nil, fmt.Errorf("reading a move of the workflow: %w", err)
		}
		history := histories[taskID]
		history.taskID, history.moves = taskID, append(history.moves, move)
		histories[taskID] = history
	}
	return histories, rows.Err()
}
