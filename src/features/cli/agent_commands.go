package cli

import (
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

const (
	defaultMessageCount = 10
	// maximumMessageLength and maximumScreenLength bound what one command
	// gives an agent to read.
	maximumMessageLength = 8000
	maximumScreenLines   = 80
	maximumScreenLength  = 8000
	// defaultWait stays below the two minutes many agents give a command.
	defaultWait = 90 * time.Second
)

// waitTiming is how `task wait` decides that an agent is done.
type waitTiming struct {
	pollInterval time.Duration
	// settled is how long an agent must be seen out of work before it counts
	// as done: one just written to has not started on it yet.
	settled time.Duration
	// started is the same for an agent not at work since it started, which
	// takes longer to read its first prompt.
	started time.Duration
}

var defaultWaitTiming = waitTiming{pollInterval: 500 * time.Millisecond, settled: 3 * time.Second, started: 15 * time.Second}

// agentReport is the state of an agent with what it last said.
type agentReport struct {
	TaskAgent
	// TimedOut tells that `task wait` gave up before the agent was done.
	TimedOut bool           `json:"timedOut,omitempty"`
	Messages []AgentMessage `json:"messages"`
	// Screen is the end of the output of the terminal, as plain text.
	Screen string `json:"screen,omitempty"`
}

// listTaskAgents lists the agents of a task or, without one, the running
// agents of every task.
func (operation *commands) listTaskAgents(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	if reference := current.positional(0); reference != "" {
		task, err := operation.findTask(current, reference)
		if err != nil {
			return nil, err
		}
		return operation.ports.TaskAgents.List(task)
	}
	tasks, err := operation.ports.Tasks.List()
	if err != nil {
		return nil, err
	}
	running := []TaskAgent{}
	for _, task := range tasks {
		agents, err := operation.ports.TaskAgents.List(task)
		if err != nil {
			return nil, err
		}
		for _, agent := range agents {
			if agent.Running {
				running = append(running, agent)
			}
		}
	}
	return running, nil
}

func (operation *commands) readTaskAgent(current *call) (any, error) {
	terminal := current.flags.String("terminal", "", "")
	count := current.flags.Int("messages", defaultMessageCount, "")
	screen := current.flags.Bool("screen", false, "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	if *count < 1 {
		return nil, usage(current.name + ": --messages takes a positive number")
	}
	_, agent, err := operation.namedAgent(current, *terminal, "")
	if err != nil {
		return nil, err
	}
	return operation.report(agent, *count, *screen)
}

// report tells what an agent last said. Its terminal shows what the
// conversation cannot: what it asks, or everything for some agents.
func (operation *commands) report(agent TaskAgent, count int, withScreen bool) (agentReport, error) {
	report := agentReport{TaskAgent: agent, Messages: []AgentMessage{}}
	messages, readable, err := operation.ports.TaskAgents.Messages(agent)
	if err != nil {
		return report, err
	}
	if len(messages) > count {
		messages = messages[len(messages)-count:]
	}
	for _, message := range messages {
		message.Text = clipped(message.Text)
		report.Messages = append(report.Messages, message)
	}
	if withScreen || !readable || agent.AsksUser {
		// A terminal closed since has nothing to show.
		if output, err := operation.ports.TaskAgents.Screen(agent); err == nil {
			report.Screen = terminaltext.LastLines(output, maximumScreenLines, maximumScreenLength)
		}
	}
	return report, nil
}

func clipped(text string) string {
	if characters := []rune(text); len(characters) > maximumMessageLength {
		return string(characters[:maximumMessageLength]) + " […]"
	}
	return text
}

// waitForTaskAgent returns once the agent is done with its turn, asks the
// user for something or ended, with its last message.
func (operation *commands) waitForTaskAgent(current *call) (any, error) {
	terminal := current.flags.String("terminal", "", "")
	timeout := current.flags.Duration("timeout", defaultWait, "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	if *timeout <= 0 {
		return nil, usage(current.name + ": --timeout takes a duration, such as 10m")
	}
	task, agent, err := operation.otherAgent(current, *terminal)
	if err != nil {
		return nil, err
	}
	ticker := time.NewTicker(operation.waiting.pollInterval)
	defer ticker.Stop()
	deadline := time.After(*timeout)
	outOfWorkSince, hasWorked := time.Now(), false
	for {
		switch {
		case agent.AsksUser:
			return operation.report(agent, 1, false)
		case agent.Status == domain.TaskStatusCreating:
			outOfWorkSince = time.Now()
		case agent.Running && agent.Status == domain.TaskStatusRunning:
			outOfWorkSince, hasWorked = time.Now(), true
		case hasWorked || time.Since(outOfWorkSince) >= operation.settleTime(agent):
			return operation.report(agent, 1, false)
		}
		select {
		case <-current.operationContext.Done():
			return nil, current.operationContext.Err()
		case <-deadline:
			report, err := operation.report(agent, 1, false)
			report.TimedOut = true
			return report, err
		case <-ticker.C:
		}
		if task, err = operation.findTask(current, task.ID); err != nil {
			return nil, err
		}
		if agent, err = operation.agentOf(current, task, agent.TerminalID, ""); err != nil {
			return nil, err
		}
	}
}

func (operation *commands) settleTime(agent TaskAgent) time.Duration {
	if !agent.Running || agent.Status == domain.TaskStatusIdle {
		return operation.waiting.started
	}
	return operation.waiting.settled
}

func (operation *commands) sendToTaskAgent(current *call) (any, error) {
	terminal := current.flags.String("terminal", "", "")
	message := current.flags.String("message", "", "")
	now := current.flags.Bool("now", false, "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	text := strings.TrimSpace(current.text(*message))
	if text == "" {
		return nil, usage(current.name + ": write the message with --message")
	}
	_, agent, err := operation.otherAgent(current, *terminal)
	if err != nil {
		return nil, err
	}
	from := Sender{TaskID: current.invocation.TaskID, AgentID: current.invocation.AgentID}
	if err := operation.ports.TaskAgents.Send(from, agent, text, *now); err != nil {
		return nil, err
	}
	return done{OK: true}, nil
}

func (operation *commands) interruptTaskAgent(current *call) (any, error) {
	terminal := current.flags.String("terminal", "", "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	_, agent, err := operation.otherAgent(current, *terminal)
	if err != nil {
		return nil, err
	}
	if err := operation.ports.TaskAgents.Interrupt(agent); err != nil {
		return nil, err
	}
	return done{OK: true}, nil
}

// otherAgent returns the agent the command names, never the one running it:
// an agent does not wait for itself nor write to itself.
func (operation *commands) otherAgent(current *call, terminalID string) (domain.Task, TaskAgent, error) {
	if current.positional(0) == "" {
		return domain.Task{}, TaskAgent{}, usage(current.name + ": name the task")
	}
	task, agent, err := operation.namedAgent(current, terminalID, current.invocation.AgentID)
	if err == nil && agent.TerminalID == current.invocation.AgentID {
		return task, agent, failures.New(failures.KindInvalidInput, "this is the agent running the command: name another one")
	}
	return task, agent, err
}

func (operation *commands) namedAgent(current *call, terminalID string, caller string) (domain.Task, TaskAgent, error) {
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return task, TaskAgent{}, err
	}
	agent, err := operation.agentOf(current, task, terminalID, caller)
	return task, agent, err
}

// agentOf returns the agent of a terminal of the task or, without one, the
// only agent that runs, else the first agent of the task. The caller, when
// given, does not count: it looks for another agent.
func (operation *commands) agentOf(current *call, task domain.Task, terminalID string, caller string) (TaskAgent, error) {
	agents, err := operation.ports.TaskAgents.List(task)
	if err != nil {
		return TaskAgent{}, err
	}
	var running []TaskAgent
	for _, agent := range agents {
		if terminalID != "" && agent.TerminalID == terminalID {
			return agent, nil
		}
		if agent.Running && (caller == "" || agent.TerminalID != caller) {
			running = append(running, agent)
		}
	}
	switch {
	case terminalID != "":
		return TaskAgent{}, failures.New(failures.KindNotFound, "this task has no agent in the terminal "+terminalID)
	case len(running) > 1:
		return TaskAgent{}, usage(current.name + ": several agents run in this task: choose one with --terminal (see `task agents`)")
	case len(running) == 1:
		return running[0], nil
	case len(agents) == 0:
		return TaskAgent{}, failures.New(failures.KindNotFound, "this task has no agent")
	default:
		return agents[0], nil
	}
}
