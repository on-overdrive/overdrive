package cli

import (
	"context"
	"testing"
)

type recordedBots struct {
	from, name, message string
}

func (*recordedBots) IsBot(string) bool { return false }

func (fake *recordedBots) List() ([]Bot, error) {
	return []Bot{{Name: "Atlas", Agent: "claude-code"}}, nil
}

func (fake *recordedBots) ProjectOf(name string) (string, error) {
	return "project-of-" + name, nil
}

func (fake *recordedBots) Send(fromTaskID string, name string, message string) (BotConversation, error) {
	fake.from, fake.name, fake.message = fromTaskID, name, message
	return BotConversation{Bot: name, TerminalID: "terminal"}, nil
}

func (fake *recordedBots) React(fromTaskID string, name string, event string, prompt string) (any, error) {
	fake.from, fake.name, fake.message = fromTaskID, name, event+":"+prompt
	return nil, nil
}

func (fake *recordedBots) Tell(fromTaskID string, agentID string, message string) error {
	fake.from, fake.name, fake.message = fromTaskID, agentID, message
	return nil
}

func TestBotTellComesFromTheConversation(t *testing.T) {
	fake := &recordedBots{}
	operation := newCommands(Ports{Callers: trustingCallers{}, Bots: fake})
	if _, err := operation.run(context.Background(), Invocation{Arguments: []string{"bot", "tell", "--message", "Two critical CVE"}, TaskID: "task", AgentID: "task:agent"}); err != nil {
		t.Fatal(err)
	}
	if fake.from != "task" || fake.name != "task:agent" || fake.message != "Two critical CVE" {
		t.Fatalf("told = %+v", fake)
	}
}

func TestBotReactNeedsAPromptOrOff(t *testing.T) {
	fake := &recordedBots{}
	operation := newCommands(Ports{Callers: trustingCallers{}, Bots: fake})
	if _, err := operation.run(context.Background(), Invocation{Arguments: []string{"bot", "react", "--on", "computer-woke", "--prompt", "Check the servers"}, TaskID: "task"}); err != nil {
		t.Fatal(err)
	}
	if fake.from != "task" || fake.message != "computer-woke:Check the servers" {
		t.Fatalf("reacted = %+v", fake)
	}
	if _, err := operation.run(context.Background(), Invocation{Arguments: []string{"bot", "react", "--on", "computer-woke"}, TaskID: "task"}); err == nil {
		t.Fatal("a reaction without a prompt nor --off was accepted")
	}
}

func TestBotSendOpensAConversationFromTheTask(t *testing.T) {
	fake := &recordedBots{}
	operation := newCommands(Ports{Callers: trustingCallers{}, Bots: fake})
	result, err := operation.run(context.Background(), Invocation{
		Arguments: []string{"bot", "send", "--bot", "Atlas", "--message", "-"},
		TaskID:    "task", StandardInput: "Review my PR\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if fake.from != "task" || fake.name != "Atlas" || fake.message != "Review my PR" {
		t.Fatalf("sent = %+v", fake)
	}
	if conversation, ok := result.(BotConversation); !ok || conversation.TerminalID != "terminal" {
		t.Fatalf("result = %#v", result)
	}
	if _, err := operation.run(context.Background(), Invocation{Arguments: []string{"bot", "send", "--bot", "Atlas"}}); err == nil {
		t.Fatal("a message without text was sent")
	}
}

func TestScheduleProjectOfABot(t *testing.T) {
	operation := newCommands(Ports{Callers: trustingCallers{}, Bots: &recordedBots{}})
	current := &call{}
	bot, project := "Atlas", ""
	projectID, err := operation.scheduledProject(current, scheduleFlags{bot: &bot, project: &project})
	if err != nil || projectID != "project-of-Atlas" {
		t.Fatalf("project = %q, %v", projectID, err)
	}
	project = "web"
	if _, err := operation.scheduledProject(current, scheduleFlags{bot: &bot, project: &project}); err == nil {
		t.Fatal("both a bot and a project were accepted")
	}
}

type recordedActivity struct {
	invocations []Invocation
	failures    []error
}

func (fake *recordedActivity) Observe(invocation Invocation, _ any, failure error) {
	fake.invocations = append(fake.invocations, invocation)
	fake.failures = append(fake.failures, failure)
}

func TestEveryCommandRunIsObserved(t *testing.T) {
	activity := &recordedActivity{}
	operation := newCommands(Ports{Callers: trustingCallers{}, Bots: &recordedBots{}, Activity: activity})
	_, _ = operation.run(context.Background(), Invocation{Arguments: []string{"bot", "send", "--bot", "Atlas", "--message", "hi"}, TaskID: "task"})
	_, _ = operation.run(context.Background(), Invocation{Arguments: []string{"bot", "send"}, TaskID: "task"})
	if len(activity.invocations) != 2 || activity.failures[0] != nil || activity.failures[1] == nil {
		t.Fatalf("observed = %+v", activity)
	}
}
