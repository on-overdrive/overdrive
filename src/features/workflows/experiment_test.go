package workflows

import "testing"

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

func TestTheFactoryIsOffUntilTurnedOn(t *testing.T) {
	if IsEnabled(memorySettings{}) {
		t.Fatal("the experiment is on by default")
	}
}

func TestNothingMovesATaskWhileTheFactoryIsOff(t *testing.T) {
	service, agents := checkedBy(t, reviewer)
	agents.busy = true
	finish(t, service, "Build", "Check")
	if err := service.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	endTurn(service, agents)
	if _, err := Standing(service, "task"); err == nil {
		t.Error("the task has a stage")
	}
	if _, err := Finish(service, "task", "Check", "Build", ""); err == nil {
		t.Error("an agent finished a stage")
	}
	for _, state := range []string{"", "open"} {
		if err := ObservePullRequest(service, "task", state); err != nil {
			t.Fatal(err)
		}
	}
	if len(agents.switched) != 0 || len(agents.told) != 0 {
		t.Errorf("switched = %+v, told = %+v", agents.switched, agents.told)
	}
	if err := service.Instruct(Instruction{TaskID: "task", Message: "Go on"}); err != nil {
		t.Fatal(err)
	}
	if len(agents.switched) != 0 || len(agents.told) != 1 || agents.told[0].Message != "Go on" {
		t.Errorf("switched = %+v, told = %+v, want the message alone", agents.switched, agents.told)
	}
	if err := service.SetEnabled(true); err != nil || stageOf(t, service) != "Check" {
		t.Errorf("the task lost its stage: %v", err)
	}
}

func TestAPullRequestOpenedWhileTheFactoryIsOffMovesNothingLater(t *testing.T) {
	service, _ := returned(t)
	must(t, ObservePullRequest(service, "task", ""))
	must(t, service.SetEnabled(false))
	must(t, ObservePullRequest(service, "task", "merged"))
	must(t, service.SetEnabled(true))
	must(t, ObservePullRequest(service, "task", "merged"))
	if stage := stageOf(t, service); stage != "Build" {
		t.Fatalf("stage %q, want the task left alone", stage)
	}
}
