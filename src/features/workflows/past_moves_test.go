package workflows

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

// pastMove is something that happened to a task.
type pastMove struct {
	taskID string
	move   TaskMove
}

func past(taskID string, agent string, toStage string) pastMove {
	return pastMove{taskID, TaskMove{WorkflowID: "full", MovedBy: MoverAgent, Agent: agent, FromStageID: "from", FromStage: "from", ToStageID: toStage, ToStage: toStage}}
}

// with changes a move.
func (past pastMove) with(change func(move *TaskMove)) pastMove {
	change(&past.move)
	return past
}

var historyStart = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

// recorded fills the history with a line per minute, in the order given.
func recorded(t *testing.T, connection *sql.DB, lines ...pastMove) {
	t.Helper()
	var count int
	must(t, connection.QueryRow(`SELECT COUNT(*) FROM workflow_moves`).Scan(&count))
	for index, line := range lines {
		line.move.MovedAt = historyStart.Add(time.Duration(count+index) * time.Minute)
		_, err := recordMove(connection, line.taskID, line.move)
		must(t, err)
	}
}

func readHistory(t *testing.T, service *Service, filter HistoryFilter) HistoryPage {
	t.Helper()
	page, err := service.PastMoves(filter)
	must(t, err)
	return page
}

// stagesOf tells the stages of the lines, and how many events each has.
func stagesOf(page HistoryPage) string {
	stages := []string{}
	for _, line := range page.Lines {
		stage := line.Kind.ToStage
		if len(line.Events) > 1 {
			stage += fmt.Sprintf("x%d", len(line.Events))
		}
		stages = append(stages, stage)
	}
	return strings.Join(stages, " ")
}

func stagesIn(t *testing.T, service *Service, filter HistoryFilter) string {
	t.Helper()
	return stagesOf(readHistory(t, service, filter))
}

func TestTheHistoryOfTheFactoryHoldsEveryTaskTheNewestFirst(t *testing.T) {
	service, connection := newTestService(t)
	recorded(t, connection, past("one", "claude-code", "a"), past("two", "codex", "b"), past("one", "", "c"))
	page := readHistory(t, service, HistoryFilter{})
	if stagesOf(page) != "c b a" || page.Page != 1 || page.Pages != 1 || page.Lines[1].TaskID != "two" {
		t.Fatalf("history = %+v", page)
	}
	choices, err := service.HistoryChoices()
	must(t, err)
	if !slices.Equal(choices.TaskIDs, []string{"one", "two"}) || !slices.Equal(choices.Agents, []string{"", "claude-code", "codex"}) ||
		!slices.Equal(choices.WorkflowIDs, []string{"full"}) || len(choices.Kinds) != 3 {
		t.Fatalf("choices = %+v", choices)
	}
}

// Checks keep the line they started on: it tells of their end, which is newer.
func TestTheHistoryFollowsTheTimeRatherThanTheOrderOfTheLines(t *testing.T) {
	service, connection := newTestService(t)
	recorded(t, connection, past("one", "", "checks"), past("two", "", "b"))
	ended := past("one", "", "checks").move
	ended.ID, ended.MovedAt = 1, historyStart.Add(time.Hour)
	_, err := recordMove(connection, "one", ended)
	must(t, err)
	if stages := stagesIn(t, service, HistoryFilter{}); stages != "checks b" {
		t.Fatalf("stages = %q", stages)
	}
}

func in(stage string, mover Mover, change func(move *TaskMove)) pastMove {
	return past("one", "claude-code", stage).with(func(move *TaskMove) {
		move.FromStageID, move.FromStage, move.MovedBy = stage, stage, mover
		change(move)
	})
}

func TestWhatRepeatsInATaskIsOneLineWhateverIsFiltered(t *testing.T) {
	service, connection := newTestService(t)
	failed := func(move *TaskMove) { move.Checks = CheckFailed }
	other := past("two", "codex", "other").with(failed)
	byCodex := in("build", MoverChecks, failed).with(func(move *TaskMove) { move.Agent = "codex" })
	resumed := in("build", MoverUser, func(move *TaskMove) { move.Act = ActResumed })
	recorded(t, connection, in("build", MoverChecks, failed), other, in("build", MoverChecks, failed), resumed,
		in("build", MoverChecks, failed), byCodex)
	if stages := stagesIn(t, service, HistoryFilter{}); stages != "build build build buildx2 other" {
		t.Fatalf("stages = %q", stages)
	}
	// What the filter hides still keeps the others apart.
	if stages := stagesIn(t, service, HistoryFilter{TaskID: "one", Agent: "claude-code", Result: MoveFailed}); stages != "build buildx2" {
		t.Fatalf("filtered stages = %q", stages)
	}
}

func TestChangesOfHandsThatUndoEachOtherAreNotInTheHistory(t *testing.T) {
	act := func(act Act) pastMove { return in("build", MoverUser, func(move *TaskMove) { move.Act = act }) }
	for name, test := range map[string]struct {
		acts []Act
		want string
	}{
		"taken and given back":      {[]Act{ActTaken, ActGivenBack}, ""},
		"taken twice":               {[]Act{ActTaken, ActTaken}, "buildx2"},
		"old lines":                 {[]Act{"", "", ""}, "build"},
		"resumed between":           {[]Act{ActTaken, ActResumed, ActGivenBack}, "build build build"},
		"twice, then one is undone": {[]Act{ActTaken, ActTaken, ActGivenBack}, "build"},
	} {
		t.Run(name, func(t *testing.T) {
			service, connection := newTestService(t)
			for _, each := range test.acts {
				recorded(t, connection, act(each))
			}
			if stages := stagesIn(t, service, HistoryFilter{}); stages != test.want {
				t.Fatalf("stages = %q, want %q", stages, test.want)
			}
		})
	}
}

func TestTheHistoryIsFiltered(t *testing.T) {
	service, connection := newTestService(t)
	recorded(t, connection,
		past("one", "claude-code", "passed").with(func(move *TaskMove) { move.Checks = CheckPassed }),
		past("one", "codex", "failed").with(func(move *TaskMove) { move.Checks = CheckFailed }),
		past("two", "codex", "changed").with(func(move *TaskMove) { move.Checks = CheckChanged }),
		past("two", "", "stopped").with(func(move *TaskMove) { move.Stopped = true }),
		past("two", "", "conflicts").with(func(move *TaskMove) { move.Base = &BaseStep{Result: BaseConflicts} }),
		past("two", "", "merged").with(func(move *TaskMove) { move.Base = &BaseStep{Result: BaseMerged} }),
		past("one", "codex", "cancelled").with(func(move *TaskMove) { move.Checks = CheckCancelled }),
		past("one", "codex", "interrupted").with(func(move *TaskMove) { move.Checks = CheckInterrupted }),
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
	if _, err := service.PastMoves(HistoryFilter{Result: "odd"}); err == nil {
		t.Fatal("read the history with an odd result")
	}
}

// What the user types is a text to find, whatever it means to a database.
func TestTheSearchTakesTheTextAsItIs(t *testing.T) {
	service, connection := newTestService(t)
	for stage, report := range map[string]string{
		"percent": "Covers 100% of the cart", "under": "Renames cart_total", "quote": `Says "it's done"`, "plain": "Covers 100 of the cart, renames cartTotal",
		"accent": "Le panier accepte\nun code RÉDUIT", "typeset": "C’est l’étape suivante", "arabic": "أُعيدت المهمة",
	} {
		recorded(t, connection, past(stage, "", stage).with(func(move *TaskMove) { move.Report = report }))
	}
	for text, want := range map[string]string{
		"100%": "percent", "cart_total": "under", `"it's`: "quote", "%": "percent", "_": "under", "reduit": "accent", "accepte un CODE": "accent",
		"l'étape": "typeset", "اعيدت": "arabic", "' OR 1=1": "", "\\": "", "  cart_  ": "under",
	} {
		page := readHistory(t, service, HistoryFilter{Search: HistorySearch{Text: text}})
		if stages := stagesOf(page); stages != want {
			t.Errorf("%q finds %q, want %q", text, stages, want)
		}
		for _, line := range page.Lines {
			if !line.Reported {
				t.Errorf("%q is not told to be in a report", text)
			}
		}
	}
}

func TestTheSearchFindsWhatTheInterfaceRecognisedAndCombinesWithTheFilters(t *testing.T) {
	service, connection := newTestService(t)
	recorded(t, connection, past("one", "codex", "a"), past("two", "codex", "b"), past("three", "codex", "c"),
		past("four", "claude-code", "d").with(func(move *TaskMove) { move.Report = "the word" }), past("five", "codex", "e"))
	kind := readHistory(t, service, HistoryFilter{TaskID: "two"}).Lines[0].Kind
	search := HistorySearch{Text: "word", TaskIDs: []string{"one"}, Kinds: []MoveKind{kind}}
	page := readHistory(t, service, HistoryFilter{Search: search})
	if stagesOf(page) != "d b a" || !page.Lines[0].Reported || page.Lines[1].Reported {
		t.Fatalf("history = %+v", page)
	}
	if stages := stagesIn(t, service, HistoryFilter{Search: search, Agent: "codex"}); stages != "b a" {
		t.Fatalf("filtered stages = %q", stages)
	}
	if stages := stagesIn(t, service, HistoryFilter{Search: HistorySearch{Text: " "}}); stages != "e d c b a" {
		t.Fatalf("stages without a text = %q", stages)
	}
}

// numbered fills the history with lines that do not repeat.
func numbered(t *testing.T, connection *sql.DB, from int, to int) {
	t.Helper()
	lines := []pastMove{}
	for number := from; number <= to; number++ {
		lines = append(lines, past("one", "", fmt.Sprint(number)))
	}
	recorded(t, connection, lines...)
}

func TestThePagesHoldEveryLineOnce(t *testing.T) {
	service, connection := newTestService(t)
	numbered(t, connection, 1, 2*historyPageSize+3)
	first := readHistory(t, service, HistoryFilter{Page: 1})
	seen := strings.Fields(stagesOf(first))
	for number := 2; number <= first.Pages; number++ {
		page := readHistory(t, service, HistoryFilter{Page: number, Reading: first.Reading})
		seen = append(seen, strings.Fields(stagesOf(page))...)
	}
	if first.Pages != 3 || len(seen) != 2*historyPageSize+3 || seen[0] != "103" || seen[len(seen)-1] != "1" || len(setOf(seen)) != len(seen) {
		t.Fatalf("pages = %d, stages = %v", first.Pages, seen)
	}
	// One page too far is the last one.
	if last := readHistory(t, service, HistoryFilter{Page: 9, Reading: first.Reading}); last.Page != 3 || len(last.Lines) != 3 {
		t.Fatalf("page %d holds %d lines", last.Page, len(last.Lines))
	}
}

func TestWhatHappensMeanwhileDoesNotMoveThePages(t *testing.T) {
	service, connection := newTestService(t)
	numbered(t, connection, 1, 3*historyPageSize)
	first := readHistory(t, service, HistoryFilter{Page: 1})
	turned := HistoryFilter{Page: 2, Reading: first.Reading}
	before := stagesOf(readHistory(t, service, turned))

	// New events, and checks of the second page that end: their line becomes the newest.
	numbered(t, connection, 3*historyPageSize+1, 3*historyPageSize+20)
	ended := past("one", "", "75").move
	ended.ID, ended.MovedAt, ended.Checks = 75, historyStart.AddDate(0, 1, 0), CheckPassed
	_, err := recordMove(connection, "one", ended)
	must(t, err)
	page := readHistory(t, service, turned)
	if stagesOf(page) != before || page.Pages != 3 {
		t.Fatalf("the page became %q, was %q", stagesOf(page), before)
	}
	if index := slices.IndexFunc(page.Lines, func(line PastLine) bool { return line.Events[0].ID == 75 }); page.Lines[index].Kind.Checks != CheckPassed {
		t.Fatal("the line does not tell that its checks ended")
	}
	// A line that is gone leaves the others in their place.
	_, err = connection.Exec(`DELETE FROM workflow_moves WHERE id = 80`)
	must(t, err)
	if after := readHistory(t, service, turned); len(after.Lines) != historyPageSize-1 || after.Lines[0].Kind != page.Lines[0].Kind {
		t.Fatalf("%d lines, the first %+v", len(after.Lines), after.Lines[0])
	}
	if now := readHistory(t, service, HistoryFilter{Page: 1}); now.Pages != 4 || now.Lines[0].Kind.ToStage != "75" {
		t.Fatalf("the history now has %d pages, the newest line %+v", now.Pages, now.Lines[0])
	}
}

// Fifty-one lines, one of them of many events, take two pages.
func TestALineThatRepeatsIsNeverCutByAPage(t *testing.T) {
	service, connection := newTestService(t)
	numbered(t, connection, 1, 1)
	for range 30 {
		recorded(t, connection, in("build", MoverChecks, func(move *TaskMove) { move.Checks = CheckFailed }))
	}
	numbered(t, connection, 2, historyPageSize)
	first := readHistory(t, service, HistoryFilter{Page: 1})
	if first.Pages != 2 || first.Lines[historyPageSize-1].Kind.ToStage != "build" || len(first.Lines[historyPageSize-1].Events) != 30 {
		t.Fatalf("pages = %d, stages = %q", first.Pages, stagesOf(first))
	}
	if second := readHistory(t, service, HistoryFilter{Page: 2, Reading: first.Reading}); stagesOf(second) != "1" {
		t.Fatalf("the second page = %q", stagesOf(second))
	}
}

func TestTheHistoryLeavesOutWhatIsLong(t *testing.T) {
	service, connection := newTestService(t)
	long := past("one", "", "a").with(func(move *TaskMove) {
		move.Report, move.Output = "said", "printed"
		move.Base = &BaseStep{Result: BaseConflicts, Branch: "main", Files: []string{"a.ts"}}
	})
	recorded(t, connection, long, past("one", "", "b"))
	lines := readHistory(t, service, HistoryFilter{}).Lines
	if lines[0].Detailed || !lines[1].Detailed || lines[1].Kind.BaseBranch != "main" || !slices.Equal(lines[1].Events[0].Files, []string{"a.ts"}) {
		t.Fatalf("lines = %+v", lines)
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
	lines := readHistory(t, service, HistoryFilter{}).Lines
	if len(lines) != 2 || lines[0].Detailed || lines[0].Kind.Agent != "claude-code" {
		t.Fatalf("lines = %+v", lines)
	}
	if stages := stagesIn(t, service, HistoryFilter{Search: HistorySearch{Text: "said"}}); stages != "" {
		t.Fatalf("the report of a deleted task is found in %q", stages)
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

// A large history: 20 000 events of 700 tasks, half with a report of 1 KB and a
// quarter with an output of 20 KB. The times are told with -v; the limits only
// catch a reading that became far slower.
func TestALargeHistoryIsReadInAMoment(t *testing.T) {
	if testing.Short() {
		t.Skip("fills a database of 120 MB")
	}
	connection, err := database.Open(filepath.Join(t.TempDir(), "history.db"))
	must(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	service := NewService(NewRepository(connection), &toldAgents{}, memorySettings{}, nil)
	report, output := strings.Repeat("Le panier accepte un code réduit. ", 30), strings.Repeat("x", 20000)
	transaction, err := connection.Begin()
	must(t, err)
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
		must(t, err)
	}
	must(t, transaction.Commit())
	reading := 0
	for _, each := range []struct {
		name   string
		filter HistoryFilter
		limit  time.Duration
	}{
		{"the first page", HistoryFilter{Page: 1}, time.Second},
		{"another page", HistoryFilter{Page: 200}, time.Second},
		{"one task", HistoryFilter{TaskID: "task 7"}, time.Second},
		{"the failures", HistoryFilter{Result: MoveFailed}, time.Second},
		{"a search in every report", HistoryFilter{Search: HistorySearch{Text: "nowhere"}}, 3 * time.Second},
	} {
		if each.filter.Page > 1 {
			each.filter.Reading = reading
		}
		started := time.Now()
		page := readHistory(t, service, each.filter)
		took := time.Since(started)
		reading = page.Reading
		t.Logf("%s: %v, page %d of %d", each.name, took.Round(time.Millisecond), page.Page, page.Pages)
		if took > each.limit {
			t.Errorf("%s took %v", each.name, took)
		}
	}
	started := time.Now()
	_, err = service.HistoryChoices()
	must(t, err)
	t.Logf("the choices of the filters: %v", time.Since(started).Round(time.Millisecond))
}
