package app

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/features/assistant"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

type silentPublisher struct{}

func (silentPublisher) Publish(string, any) {}

type echoingAgents struct{}

func (echoingAgents) Command(string) (assistant.Command, error) {
	return assistant.Command{AgentName: "Cat", Arguments: []string{"cat"}}, nil
}

func TestTheAssistantReadsTheOutputOfAFailedTerminal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix shell")
	}
	manager := terminals.NewManager(silentPublisher{}, terminalhost.Local{})
	description, err := manager.Start(terminals.StartOptions{
		TerminalID: "run",
		Command:    []string{"/bin/sh", "-c", "printf '\\033[31mError: port 8080 in use\\033[0m\\n'; exit 3"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close(description.ID)
	exited, _ := manager.Exited(description.ID)
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("the command did not exit")
	}

	service := assistant.NewService(echoingAgents{}, nil, assistantTerminals{manager: manager})
	answer, err := service.Ask(context.Background(), assistant.Request{
		Kind: assistant.KindRunCommand, Question: "fix it", Current: "npm start", FailedTerminalID: "run",
	})
	if err != nil {
		t.Fatal(err)
	}

	prompt := answer.Explanation + answer.Script
	for _, expected := range []string{"exit code 3", "Error: port 8080 in use"} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("the prompt misses %q:\n%s", expected, prompt)
		}
	}
}
