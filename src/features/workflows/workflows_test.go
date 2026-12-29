package workflows

import (
	"database/sql"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

func newTestService(t *testing.T) (*Service, *sql.DB) {
	t.Helper()
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return NewService(NewRepository(connection), &toldAgents{}, memorySettings{enabledSettingKey: "true"}, nil), connection
}

func sample() Workflow {
	return Workflow{
		Name: " Simple ",
		Stages: []Stage{
			{ID: "build", Name: "Build", Owner: OwnerAgent, Entry: EntryCreated, X: 340, Y: 40},
			{ID: "review", Name: "Review", Owner: OwnerHuman, Entry: EntryPullRequestOpened},
		},
		Links: []Link{{FromStageID: "build", ToStageID: "review"}},
	}
}

func addTask(t *testing.T, connection *sql.DB, id string) {
	t.Helper()
	for _, statement := range []string{
		`INSERT OR IGNORE INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`,
		`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('` + id + `', 'project', 't', 'b', '/w', '', 'claude-code', 'idle', '', '')`,
	} {
		if _, err := connection.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSaveKeepsTheWorkflow(t *testing.T) {
	service, _ := newTestService(t)
	saved, err := service.Save(sample())
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" || saved.Name != "Simple" {
		t.Fatalf("saved = %+v", saved)
	}
	saved.Stages[0].X = 80
	if _, err := service.Save(saved); err != nil {
		t.Fatal(err)
	}
	listed, err := service.List()
	if err != nil || len(listed) != 1 {
		t.Fatalf("listed = %+v, %v", listed, err)
	}
	if got := listed[0]; got.Stages[0].X != 80 || len(got.Links) != 1 || !got.CreatedAt.Equal(saved.CreatedAt) {
		t.Errorf("listed = %+v", got)
	}
}

func TestSaveRefusesABrokenWorkflow(t *testing.T) {
	service, _ := newTestService(t)
	cases := map[string]func(*Workflow){
		"no name":          func(workflow *Workflow) { workflow.Name = " " },
		"no stage":         func(workflow *Workflow) { workflow.Stages, workflow.Links = nil, nil },
		"same identifiers": func(workflow *Workflow) { workflow.Stages[1].ID = "build" },
		"unnamed stage":    func(workflow *Workflow) { workflow.Stages[0].Name = "" },
		"unknown owner":    func(workflow *Workflow) { workflow.Stages[0].Owner = "robot" },
		"unknown entry":    func(workflow *Workflow) { workflow.Stages[0].Entry = "later" },
		"link to nowhere":  func(workflow *Workflow) { workflow.Links[0].ToStageID = "gone" },
		"unknown workflow": func(workflow *Workflow) { workflow.ID = "gone" },
	}
	for name, breakWorkflow := range cases {
		workflow := sample()
		breakWorkflow(&workflow)
		if _, err := service.Save(workflow); err == nil {
			t.Errorf("%s: saved", name)
		}
	}
}

func TestPlace(t *testing.T) {
	service, connection := newTestService(t)
	addTask(t, connection, "task")
	workflow, err := service.Save(sample())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Place(Placement{TaskID: "task", WorkflowID: workflow.ID, StageID: "gone"}); err == nil {
		t.Error("placed in a stage that does not exist")
	}
	if err := service.Place(Placement{TaskID: "task", WorkflowID: workflow.ID, StageID: "build", Owner: "robot"}); err == nil {
		t.Error("placed for an unknown owner")
	}
	want := Placement{TaskID: "task", WorkflowID: workflow.ID, StageID: "review", Owner: OwnerHuman}
	for _, placement := range []Placement{{TaskID: "task", WorkflowID: workflow.ID, StageID: "build"}, want} {
		if err := service.Place(placement); err != nil {
			t.Fatal(err)
		}
	}
	placements, err := service.Placements()
	if err != nil || len(placements) != 1 || placements[0] != want {
		t.Fatalf("placements = %+v, %v", placements, err)
	}
}

func TestPlacementsGoWithTheirTaskOrWorkflow(t *testing.T) {
	service, connection := newTestService(t)
	addTask(t, connection, "deleted")
	addTask(t, connection, "kept")
	workflow, err := service.Save(sample())
	if err != nil {
		t.Fatal(err)
	}
	for _, taskID := range []string{"deleted", "kept"} {
		if err := service.Place(Placement{TaskID: taskID, WorkflowID: workflow.ID, StageID: "build"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := connection.Exec(`DELETE FROM tasks WHERE id = 'deleted'`); err != nil {
		t.Fatal(err)
	}
	if placements, _ := service.Placements(); len(placements) != 1 || placements[0].TaskID != "kept" {
		t.Errorf("placements after the task = %+v", placements)
	}
	if err := service.Close(workflow.ID); err != nil {
		t.Fatal(err)
	}
	// Even unchanged, a workflow that has tasks opens again with them.
	if _, err := service.Reopen(workflow.ID); err != nil {
		t.Fatal(err)
	}
	must(t, service.Close(workflow.ID))
	must(t, service.Forget(workflow.ID))
	if placements, _ := service.Placements(); len(placements) != 0 {
		t.Errorf("placements after the workflow = %+v", placements)
	}
}
