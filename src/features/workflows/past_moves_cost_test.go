package workflows

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

// What keeps a large history fast is checked by what its reading goes through,
// never by a time: a slow machine changes the one and not the other. The times
// are those of BenchmarkALargeHistory.

// planOf tells how the database runs a query.
func planOf(t *testing.T, connection *sql.DB, query string, arguments ...any) string {
	t.Helper()
	rows, err := connection.Query(`EXPLAIN QUERY PLAN `+query, arguments...)
	must(t, err)
	defer rows.Close()
	steps := []string{}
	for rows.Next() {
		var identifier, parent, unused int
		var step string
		must(t, rows.Scan(&identifier, &parent, &unused, &step))
		steps = append(steps, step)
	}
	must(t, rows.Err())
	return strings.Join(steps, "; ")
}

func TestTheHistoryIsReadThroughItsIndexes(t *testing.T) {
	_, connection := newTestService(t)
	everyEvent, _ := pastEventsQuery("")
	eventsOfTask, task := pastEventsQuery("one")
	reportsOfTask, _ := reportsQuery("one")
	for name, test := range map[string]struct {
		query     string
		arguments []any
		want      string
	}{
		"every event, in order as they are stored": {everyEvent, nil, "SCAN workflow_moves"},
		"the events of a task":                     {eventsOfTask, task, "SEARCH workflow_moves USING INDEX workflow_moves_by_task (task_id=?)"},
		"the reports of a task":                    {reportsOfTask, task, "SEARCH workflow_moves USING INDEX workflow_moves_by_task (task_id=?)"},
		"the tasks":                                {valuesQuery("task_id"), nil, "SCAN workflow_moves USING COVERING INDEX workflow_moves_by_task"},
		"the workflows":                            {valuesQuery("workflow_id"), nil, "SCAN workflow_moves USING COVERING INDEX workflow_moves_by_workflow"},
		"the agents":                               {valuesQuery("agent"), nil, "SCAN workflow_moves USING COVERING INDEX workflow_moves_by_agent"},
	} {
		if plan := planOf(t, connection, test.query, test.arguments...); plan != test.want {
			t.Errorf("%s: %s, want %s", name, plan, test.want)
		}
	}
	// The events of a page turned are found one by one.
	if plan := planOf(t, connection, selectEventsAgain, `[1, 2]`); !strings.HasPrefix(plan, "SEARCH workflow_moves USING INTEGER PRIMARY KEY (rowid=?)") {
		t.Errorf("a page turned: %s", plan)
	}
}

// allocated returns how many times, and how many bytes, a reading allocates.
// What the database gives is copied, so this follows how much is read.
func allocated(read func()) (times uint64, bytes uint64) {
	var before, after runtime.MemStats
	read()
	runtime.ReadMemStats(&before)
	read()
	runtime.ReadMemStats(&after)
	return after.Mallocs - before.Mallocs, after.TotalAlloc - before.TotalAlloc
}

func TestAPageLeavesTheReportsAndOutputsWhereTheyAre(t *testing.T) {
	service, connection := newTestService(t)
	const size = 1 << 20
	long := strings.Repeat("x", size)
	for number := range 8 {
		recorded(t, connection, past("one", "", fmt.Sprint(number)).with(func(move *TaskMove) { move.Report, move.Output = long, long }))
	}
	reading := 0
	for _, each := range []struct {
		name string
		read func()
	}{
		{"the first page", func() { reading = readHistory(t, service, HistoryFilter{}).Reading }},
		{"a page turned", func() { readHistory(t, service, HistoryFilter{Reading: reading}) }},
		{"a task", func() { readHistory(t, service, HistoryFilter{TaskID: "one"}) }},
		{"the choices", func() {
			_, err := service.HistoryChoices()
			must(t, err)
		}},
	} {
		if _, bytes := allocated(each.read); bytes > size {
			t.Errorf("%s takes %d bytes, more than a report", each.name, bytes)
		}
	}
}

// Turning a page costs that page, however long the history is.
func TestTurningAPageDoesNotReadTheHistoryAgain(t *testing.T) {
	turned := func(pages int) uint64 {
		service, connection := newTestService(t)
		numbered(t, connection, 1, pages*historyPageSize)
		first := readHistory(t, service, HistoryFilter{Page: 1})
		times, _ := allocated(func() {
			if page := readHistory(t, service, HistoryFilter{Page: 2, Reading: first.Reading}); len(page.Lines) != historyPageSize {
				t.Fatalf("the page holds %d lines", len(page.Lines))
			}
		})
		return times
	}
	if short, long := turned(2), turned(20); long > 2*short {
		t.Fatalf("a page of 20 allocates %d times, a page of 2 %d times", long, short)
	}
}

// 20 000 events of 700 tasks, half with a report of 1 KB and a quarter with an
// output of 20 KB: 120 MB, which only a benchmark fills.
func BenchmarkALargeHistory(b *testing.B) {
	connection, err := database.Open(filepath.Join(b.TempDir(), "history.db"))
	must(b, err)
	b.Cleanup(func() { _ = connection.Close() })
	service := NewService(NewRepository(connection), &toldAgents{}, memorySettings{}, nil)
	report, output := strings.Repeat("Le panier accepte un code réduit. ", 30), strings.Repeat("x", 20000)
	transaction, err := connection.Begin()
	must(b, err)
	for number := range 20000 {
		move := past("", []string{"claude-code", "codex", ""}[number%3], fmt.Sprint("stage ", number%5)).move
		move.MovedAt = historyStart.Add(time.Duration(number) * time.Second)
		if number%2 == 0 {
			move.Report = report
		}
		if number%4 == 0 {
			move.Output, move.Checks = output, CheckFailed
		}
		_, err := recordMove(transaction, fmt.Sprint("task ", number%700), move)
		must(b, err)
	}
	must(b, transaction.Commit())

	nowhere := HistorySearch{Text: "nowhere"}
	for _, each := range []struct {
		name   string
		filter HistoryFilter
	}{
		{"first page", HistoryFilter{}},
		{"one task", HistoryFilter{TaskID: "task 7"}},
		{"failures", HistoryFilter{Result: MoveFailed}},
		{"search", HistoryFilter{Search: nowhere}},
		{"search in one task", HistoryFilter{TaskID: "task 7", Search: nowhere}},
	} {
		b.Run(each.name, func(b *testing.B) {
			for b.Loop() {
				readHistory(b, service, each.filter)
			}
		})
	}
	b.Run("another page", func(b *testing.B) {
		turned := HistoryFilter{Page: 200, Reading: readHistory(b, service, HistoryFilter{}).Reading}
		for b.Loop() {
			readHistory(b, service, turned)
		}
	})
	b.Run("choices", func(b *testing.B) {
		for b.Loop() {
			_, err := service.HistoryChoices()
			must(b, err)
		}
	})
}
