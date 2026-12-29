package workflows

import (
	"fmt"
	"testing"
)

type toldAgents struct {
	told []Instruction
	// switched are the agents that took over, each with an instruction told.
	switched []AgentChoice
	busy     bool
	paused   error
	// conversations counts those started, the first one before any test.
	conversations int
	// session is the current one, when it is not the last started.
	session string
}

func (agents *toldAgents) Session(string) (Session, error) {
	choice, err := agents.Choice("")
	id := agents.session
	if id == "" {
		id = fmt.Sprintf("conversation %d", agents.conversations+1)
	}
	return Session{ID: id, ProviderIdentifier: choice.ProviderIdentifier}, err
}

func (agents *toldAgents) Choice(string) (AgentChoice, error) {
	if len(agents.switched) > 0 {
		return agents.switched[len(agents.switched)-1], nil
	}
	return AgentChoice{ProviderIdentifier: "claude-code", Model: "sonnet"}, nil
}

func (agents *toldAgents) Busy(string) bool { return agents.busy }

func (agents *toldAgents) MayWorkAlone(string) error { return agents.paused }

func (agents *toldAgents) Switch(instruction Instruction, choice AgentChoice) error {
	agents.switched = append(agents.switched, choice)
	switch {
	case instruction.StartFresh:
		agents.conversations++
		agents.session = ""
	case instruction.SessionID != "":
		agents.session = instruction.SessionID
	}
	return agents.Tell(instruction)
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
