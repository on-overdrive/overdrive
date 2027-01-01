package workflows

import (
	"strings"
	"testing"
	"time"
)

// keptNames lists the names of the kept workflows, with what is told of each.
func keptNames(t *testing.T, service *Service) string {
	t.Helper()
	history, err := service.History()
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, kept := range history {
		name := kept.Workflow.Name
		if kept.Favorite {
			name += "*"
		}
		if kept.Open {
			name += "+"
		}
		names = append(names, name)
	}
	return strings.Join(names, " ")
}

func addNamed(t *testing.T, service *Service, name string) Workflow {
	t.Helper()
	workflow := sample()
	workflow.Name = name
	saved, err := service.Save(workflow)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func newDatedService(t *testing.T) *Service {
	t.Helper()
	service, _ := newTestService(t)
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	service.now = func() time.Time {
		clock = clock.Add(time.Minute)
		return clock
	}
	return service
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestHistoryHoldsTheChangedWorkflowsLastFirst(t *testing.T) {
	service := newDatedService(t)
	first, second := addNamed(t, service, "First"), addNamed(t, service, "Second")
	for _, workflow := range []Workflow{first, second} {
		_, err := service.Save(workflow)
		must(t, err)
	}
	if got := keptNames(t, service); got != "" {
		t.Fatalf("history = %q, want nothing before a change", got)
	}
	for _, workflow := range []Workflow{second, first} {
		workflow.Stages[0].Instruction = "Changed"
		_, err := service.Save(workflow)
		must(t, err)
	}
	if got := keptNames(t, service); got != "First+ Second+" {
		t.Fatalf("history = %q", got)
	}
}

func TestAClosedWorkflowOpensAgainAfterTheOthers(t *testing.T) {
	service := newDatedService(t)
	changed := addNamed(t, service, "Changed")
	addNamed(t, service, "Other")
	changed.Icon = "bug"
	_, err := service.Save(changed)
	must(t, err)
	must(t, service.Close(changed.ID))
	if got := keptNames(t, service); got != "Changed" {
		t.Fatalf("history = %q, want it closed", got)
	}
	if open, _ := service.List(); len(open) != 1 || open[0].Name != "Other" {
		t.Fatalf("List() = %+v, want the other one only", open)
	}
	if err := service.Place(Placement{TaskID: "task", WorkflowID: changed.ID, StageID: "build"}); err == nil {
		t.Fatal("Place() put a task in a closed workflow")
	}
	reopened, err := service.Reopen(changed.ID)
	must(t, err)
	if open, _ := service.List(); reopened.Icon != "bug" || len(open) != 2 || open[1].ID != changed.ID {
		t.Fatalf("List() = %+v, want it back, last", open)
	}
}

func TestClosingForgetsWhatIsNeitherChangedNorAFavorite(t *testing.T) {
	service := newDatedService(t)
	plain, favorite := addNamed(t, service, "Plain"), addNamed(t, service, "Favorite")
	must(t, service.SetFavorite(favorite.ID, true))
	must(t, service.Close(plain.ID))
	must(t, service.Close(favorite.ID))
	if got := keptNames(t, service); got != "Favorite*" {
		t.Fatalf("history = %q", got)
	}
	must(t, service.SetFavorite(favorite.ID, false))
	if got := keptNames(t, service); got != "Favorite" {
		t.Fatalf("history = %q, want it among the recent ones", got)
	}
}

func TestForgetDeletesOnlyAClosedWorkflow(t *testing.T) {
	service := newDatedService(t)
	workflow := addNamed(t, service, "Kept")
	must(t, service.SetFavorite(workflow.ID, true))
	must(t, service.Forget(workflow.ID))
	if got := keptNames(t, service); got != "Kept*+" {
		t.Fatalf("history = %q, want the open one kept", got)
	}
	must(t, service.Close(workflow.ID))
	must(t, service.Forget(workflow.ID))
	if got := keptNames(t, service); got != "" {
		t.Fatalf("history = %q, want nothing", got)
	}
}
