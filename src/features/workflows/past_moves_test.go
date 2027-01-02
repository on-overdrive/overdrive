package workflows

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// recorded fills the history with a line per minute, in the order given.
func recorded(t *testing.T, connection *sql.DB, lines ...PastMove) {
	t.Helper()
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	for index, line := range lines {
		line.Move.MovedAt = start.Add(time.Duration(index) * time.Minute)
		line.Move.WorkflowID, line.Move.MovedBy = "full", MoverAgent
		_, err := recordMove(connection, line.TaskID, line.Move)
		must(t, err)
	}
}

func past(taskID string, agent string, toStage string) PastMove {
	return PastMove{TaskID: taskID, Move: TaskMove{Agent: agent, FromStageID: "from", ToStageID: toStage, ToStage: toStage}}
}

func stagesIn(t *testing.T, service *Service, filter HistoryFilter) string {
	t.Helper()
	if filter.Limit == 0 {
		filter.Limit = 100
	}
	history, err := service.PastMoves(filter)
	must(t, err)
	stages := []string{}
	for _, line := range history.Moves {
		stages = append(stages, line.Move.ToStage)
	}
	return strings.Join(stages, " ")
}

func TestTheHistoryOfTheFactoryHoldsEveryTaskTheNewestFirst(t *testing.T) {
	service, connection := newTestService(t)
	recorded(t, connection, past("one", "claude-code", "a"), past("two", "codex", "b"), past("one", "", "c"))
	history, err := service.PastMoves(HistoryFilter{Limit: 2})
	must(t, err)
	if !history.More || len(history.Moves) != 2 || history.Moves[0].Move.ToStage != "c" || history.Moves[1].TaskID != "two" {
		t.Fatalf("history = %+v", history)
	}
	// The choices of the filters do not depend on what shows.
	if !slices.Equal(history.TaskIDs, []string{"one", "two"}) || !slices.Equal(history.Agents, []string{"", "claude-code", "codex"}) {
		t.Fatalf("tasks = %q, agents = %q", history.TaskIDs, history.Agents)
	}
	if history, err = service.PastMoves(HistoryFilter{Limit: 3}); err != nil || history.More {
		t.Fatalf("more = %v, %v, want the whole history", history.More, err)
	}
}

// Checks keep the line they started on: it tells of their end, which is newer.
func TestTheHistoryFollowsTheTimeRatherThanTheOrderOfTheLines(t *testing.T) {
	service, connection := newTestService(t)
	recorded(t, connection, past("one", "", "checks"), past("two", "", "b"))
	ended := past("one", "", "checks").Move
	ended.ID, ended.MovedAt = 1, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	_, err := recordMove(connection, "one", ended)
	must(t, err)
	if stages := stagesIn(t, service, HistoryFilter{}); stages != "checks b" {
		t.Fatalf("stages = %q", stages)
	}
}

func TestTheHistoryIsFiltered(t *testing.T) {
	service, connection := newTestService(t)
	with := func(line PastMove, change func(move *TaskMove)) PastMove {
		change(&line.Move)
		return line
	}
	recorded(t, connection,
		with(past("one", "claude-code", "passed"), func(move *TaskMove) { move.Checks = CheckPassed }),
		with(past("one", "codex", "failed"), func(move *TaskMove) { move.Checks = CheckFailed }),
		with(past("two", "codex", "changed"), func(move *TaskMove) { move.Checks = CheckChanged }),
		with(past("two", "", "stopped"), func(move *TaskMove) { move.Stopped = true }),
		with(past("two", "", "conflicts"), func(move *TaskMove) { move.Base = &BaseStep{Result: BaseConflicts} }),
		with(past("two", "", "merged"), func(move *TaskMove) { move.Base = &BaseStep{Result: BaseMerged} }),
		with(past("one", "codex", "cancelled"), func(move *TaskMove) { move.Checks = CheckCancelled }),
		with(past("one", "codex", "interrupted"), func(move *TaskMove) { move.Checks = CheckInterrupted }),
	)
	for name, test := range map[string]struct {
		filter HistoryFilter
		want   string
	}{
		"task":             {HistoryFilter{TaskID: "two"}, "merged conflicts stopped changed"},
		"agent":            {HistoryFilter{Agent: "claude-code"}, "passed"},
		"unknown agent":    {HistoryFilter{AgentUnknown: true}, "merged conflicts stopped"},
		"passed":           {HistoryFilter{Result: MovePassed}, "passed"},
		"failed":           {HistoryFilter{Result: MoveFailed}, "conflicts stopped changed failed"},
		"cut":              {HistoryFilter{Result: MoveCut}, "interrupted cancelled"},
		"together":         {HistoryFilter{TaskID: "one", Agent: "codex", Result: MoveFailed}, "failed"},
		"a task not there": {HistoryFilter{TaskID: "' OR 1 = 1 --"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if stages := stagesIn(t, service, test.filter); stages != test.want {
				t.Fatalf("stages = %q, want %q", stages, test.want)
			}
		})
	}
	for _, filter := range []HistoryFilter{{}, {Limit: 10, Result: "odd"}} {
		if _, err := service.PastMoves(filter); err == nil {
			t.Fatalf("read the history with %+v", filter)
		}
	}
}

func TestTheHistoryLeavesOutWhatIsLong(t *testing.T) {
	service, connection := newTestService(t)
	long := past("one", "", "a")
	long.Move.Report, long.Move.Output = "said", "printed"
	recorded(t, connection, long, past("one", "", "b"))
	history, err := service.PastMoves(HistoryFilter{Limit: 2})
	must(t, err)
	plain, detailed := history.Moves[0], history.Moves[1]
	if plain.Detailed || !detailed.Detailed || detailed.Move.Report != "" || detailed.Move.Output != "" {
		t.Fatalf("history = %+v", history.Moves)
	}
	moves, err := service.Moves("one")
	if err != nil || moves[0].Report != "said" || moves[0].Output != "printed" {
		t.Fatalf("moves = %+v, %v", moves, err)
	}
}

// What a deleted task did stays, not what was said of it. Nothing stays once
// its workflow is deleted too.
func TestTheHistoryOfADeletedTask(t *testing.T) {
	service, connection := newTestService(t)
	addTask(t, connection, "deleted")
	workflow, err := service.Save(sample())
	must(t, err)
	must(t, service.Place(Placement{TaskID: "deleted", WorkflowID: workflow.ID, StageID: "build"}))
	_, err = Move(service, "deleted", "Review", "said", false)
	must(t, err)
	_, err = connection.Exec(`DELETE FROM tasks WHERE id = 'deleted'`)
	must(t, err)
	history, err := service.PastMoves(HistoryFilter{Limit: 10})
	must(t, err)
	if len(history.Moves) != 2 || history.Moves[0].Detailed || history.Moves[0].Move.Agent != "claude-code" {
		t.Fatalf("history = %+v", history.Moves)
	}
	must(t, service.Close(workflow.ID))
	must(t, service.Forget(workflow.ID))
	if stages := stagesIn(t, service, HistoryFilter{}); stages != "" {
		t.Fatalf("stages = %q once the workflow is gone too", stages)
	}
}

func TestEveryLineTellsTheAgentOfItsTask(t *testing.T) {
	service, agents := returned(t)
	workflows, _ := service.List()
	must(t, service.Place(Placement{TaskID: "task", WorkflowID: workflows[0].ID, StageID: "build", Owner: OwnerHuman}))
	_, err := Move(service, "task", "Check", "", false)
	must(t, err)
	// Another agent takes over: what it does is its own.
	agents.switched = append(agents.switched, AgentChoice{ProviderIdentifier: "codex"})
	_, err = Move(service, "task", "Build", "", false)
	must(t, err)
	moves, err := service.Moves("task")
	must(t, err)
	told := []string{}
	for _, move := range moves {
		told = append(told, move.Agent)
	}
	want := []string{"claude-code", "claude-code", "claude-code", "codex"}
	if !slices.Equal(told, want) {
		t.Fatalf("agents = %q, want %q", told, want)
	}
}

func TestTheHistoryIsReadByItsIndexes(t *testing.T) {
	_, connection := newTestService(t)
	for condition, index := range map[string]string{
		"1 = 1":       "workflow_moves_by_time",
		"agent = 'a'": "workflow_moves_by_agent",
	} {
		rows, err := connection.Query(`EXPLAIN QUERY PLAN SELECT task_id FROM workflow_moves WHERE ` + condition + ` ORDER BY moved_at DESC, id DESC LIMIT 9`)
		must(t, err)
		plan := ""
		for rows.Next() {
			var id, parent, unused int
			var detail string
			must(t, rows.Scan(&id, &parent, &unused, &detail))
			plan += fmt.Sprintln(detail)
		}
		must(t, rows.Close())
		if !strings.Contains(plan, index) || strings.Contains(plan, "TEMP B-TREE") {
			t.Errorf("plan for %s = %s", condition, plan)
		}
	}
}
