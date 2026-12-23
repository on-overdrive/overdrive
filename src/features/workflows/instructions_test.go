package workflows

import "testing"

type toldAgents struct {
	told []Instruction
}

func (agents *toldAgents) Runs(string) (bool, error) { return len(agents.told) > 0, nil }

func (agents *toldAgents) Tell(instruction Instruction) error {
	agents.told = append(agents.told, instruction)
	return nil
}

func (agents *toldAgents) TellAutomatically(instruction Instruction) error {
	return agents.Tell(instruction)
}

func TestInstructGivesTheMessageToTheAgent(t *testing.T) {
	service, _ := newTestService(t)
	agents := service.agents.(*toldAgents)
	if err := service.Instruct(Instruction{TaskID: "task", Message: "\n Rebase it \n", StartFresh: true}); err != nil {
		t.Fatal(err)
	}
	want := Instruction{TaskID: "task", Message: "Rebase it", StartFresh: true}
	if len(agents.told) != 1 || agents.told[0] != want {
		t.Fatalf("told = %+v, want %+v", agents.told, want)
	}
	if err := service.Instruct(Instruction{TaskID: "task", Message: " \n"}); err == nil {
		t.Fatal("an empty message was sent")
	}
	if len(agents.told) != 1 {
		t.Fatalf("told = %+v, want one message", agents.told)
	}
}
