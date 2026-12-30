package workflows

import (
	"database/sql"
	"reflect"
	"slices"
	"testing"
	"time"
)

// played is a workflow whose tasks moved at given minutes.
func played(t *testing.T) (service *Service, connection *sql.DB, workflow Workflow, move func(task string, minute int, from, to string, checks CheckResult)) {
	t.Helper()
	service, connection = newTestService(t)
	workflow, err := service.Save(Workflow{Name: "Full", Stages: []Stage{
		{ID: "build", Name: "Build", Owner: OwnerAgent, Entry: EntryCreated},
		{ID: "review", Name: "Review", Owner: OwnerHuman, Entry: EntryManual},
		{ID: "done", Name: "Done", Owner: OwnerAgent, Entry: EntryPullRequestMerged, Final: true},
	}})
	must(t, err)
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return start.Add(100 * time.Minute) }
	return service, connection, workflow, func(task string, minute int, from, to string, checks CheckResult) {
		t.Helper()
		_, err := recordMove(connection, task, TaskMove{
			WorkflowID: workflow.ID, FromStageID: from, FromStage: from, ToStageID: to, ToStage: to,
			MovedAt: start.Add(time.Duration(minute) * time.Minute), MovedBy: MoverAgent, Checks: checks, Report: "said",
		})
		must(t, err)
	}
}

func figuresOf(t *testing.T, service *Service, workflow Workflow) Figures {
	t.Helper()
	figures, err := service.Figures(workflow.ID, 0)
	must(t, err)
	return figures
}

func TestFiguresTellHowAWorkflowDoes(t *testing.T) {
	service, connection, workflow, move := played(t)
	addTask(t, connection, "smooth")
	addTask(t, connection, "bumpy")
	addTask(t, connection, "waiting")
	move("smooth", 0, "", "build", "")
	move("smooth", 10, "build", "review", CheckPassed)
	move("smooth", 30, "review", "done", "")
	move("bumpy", 0, "", "build", "")
	move("bumpy", 20, "build", "build", CheckFailed)
	move("bumpy", 40, "build", "review", CheckPassed)
	move("bumpy", 50, "review", "build", "")
	move("bumpy", 60, "build", "review", CheckPassed)
	move("bumpy", 90, "review", "done", "")
	move("waiting", 70, "", "build", "")
	must(t, service.repository.Place(Placement{TaskID: "waiting", WorkflowID: workflow.ID, StageID: "build"}))

	figures := figuresOf(t, service, workflow)
	if !slices.Equal(figures.FinishedTaskIDs, []string{"bumpy", "smooth"}) || figures.FirstPass != 1 || figures.MedianSeconds != 30*60 {
		t.Fatalf("figures = %+v", figures)
	}
	want := []StageFigures{
		{StageID: "build", Name: "Build", Arrived: 4, Left: 3, MedianSeconds: 10 * 60, SlowSeconds: 40 * 60, TotalSeconds: 60 * 60,
			Rounds: 5.0 / 3, Checked: 2, PassedFirst: 1, Now: 1, OldestSeconds: 30 * 60},
		{StageID: "review", Name: "Review", Arrived: 3, Left: 3, MedianSeconds: 20 * 60, SlowSeconds: 30 * 60, TotalSeconds: 60 * 60, Rounds: 1.5},
		{StageID: "done", Name: "Done", Arrived: 2, Rounds: 1},
	}
	if !reflect.DeepEqual(figures.Stages, want) {
		t.Fatalf("stages = %+v\nwant %+v", figures.Stages, want)
	}
}

func TestFiguresLeaveOutWhatHappenedBefore(t *testing.T) {
	service, _, workflow, move := played(t)
	move("old", 0, "", "build", "")
	move("old", 10, "build", "done", CheckPassed)
	later := service.now().Add(3 * day)
	service.now = func() time.Time { return later }
	figures, err := service.Figures(workflow.ID, 1)
	must(t, err)
	if len(figures.FinishedTaskIDs) != 0 || figures.Stages[0] != (StageFigures{StageID: "build", Name: "Build"}) {
		t.Fatalf("figures = %+v", figures)
	}
	figures, err = service.Figures(workflow.ID, 7)
	must(t, err)
	if len(figures.FinishedTaskIDs) != 1 {
		t.Fatalf("figures = %+v", figures)
	}
}

func TestATaskSentBackFromTheEndIsNotFinished(t *testing.T) {
	service, _, workflow, move := played(t)
	move("task", 0, "", "build", "")
	move("task", 10, "build", "done", "")
	move("task", 20, "done", "build", "")
	if figures := figuresOf(t, service, workflow); len(figures.FinishedTaskIDs) != 0 {
		t.Fatalf("figures = %+v", figures)
	}
}

func TestTheTimeOutOfTheFactoryDoesNotCount(t *testing.T) {
	service, _, workflow, move := played(t)
	move("task", 0, "", "build", "")
	move("task", 50, "", "build", "")
	move("task", 60, "build", "review", "")
	if build := figuresOf(t, service, workflow).Stages[0]; build.Left != 1 || build.TotalSeconds != 10*60 {
		t.Fatalf("build = %+v", build)
	}
}

func TestTheMovesOutliveTheirTaskWithoutWhatWasSaid(t *testing.T) {
	service, connection, workflow, move := played(t)
	addTask(t, connection, "gone")
	move("gone", 0, "", "build", "")
	move("gone", 10, "build", "done", CheckPassed)
	_, err := connection.Exec(`DELETE FROM tasks WHERE id = 'gone'`)
	must(t, err)
	if figures := figuresOf(t, service, workflow); len(figures.FinishedTaskIDs) != 1 {
		t.Fatalf("figures = %+v", figures)
	}
	moves, err := service.Moves("gone")
	must(t, err)
	if len(moves) != 2 || moves[0].Report != "" {
		t.Fatalf("moves = %+v, want them without their report", moves)
	}

	_, err = connection.Exec(`DELETE FROM workflows`)
	must(t, err)
	if moves, err = service.Moves("gone"); err != nil || len(moves) != 0 {
		t.Fatalf("moves = %+v, %v, want none left", moves, err)
	}
}
