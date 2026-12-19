package app

import (
	"regexp"
	"slices"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/teams"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// The adapters below translate between the ports the teams feature declares
// and the features implementing them.

type teamTasks struct {
	*tasks.Repository
	projects *projects.Repository
}

func (source teamTasks) ProjectName(projectID string) string {
	project, err := source.projects.Find(projectID)
	if err != nil {
		return ""
	}
	return project.Name
}

type teamAgents struct {
	tasks  *tasks.Repository
	agents commandLineTaskAgents
	gate   automaticWorkGate
}

func (adapter teamAgents) Working(taskID string) bool {
	return adapter.agents.tasks.AgentStatuses(taskID)[domain.AgentTerminalID(taskID)] == domain.TaskStatusRunning
}

func (adapter teamAgents) LastMessage(taskID string) teams.SaidMessage {
	conversation, err := adapter.agents.conversations.Conversation(taskID, domain.AgentTerminalID(taskID), "")
	if err != nil {
		return teams.SaidMessage{}
	}
	for position := len(conversation.Messages) - 1; position >= 0; position-- {
		message := conversation.Messages[position]
		if text := commandLineMessage(message).Text; message.Role == conversations.RoleAssistant && text != "" {
			return teams.SaidMessage{Text: text, Time: message.Time}
		}
	}
	return teams.SaidMessage{}
}

// WorkingIn leaves out an agent the user started by hand in a shell, which
// Overdrive cannot write to.
func (adapter teamAgents) WorkingIn(task domain.Task) ([]teams.WorkingAgent, error) {
	listed, err := adapter.agents.List(task)
	if err != nil {
		return nil, err
	}
	working := []teams.WorkingAgent{}
	for _, agent := range listed {
		if !agent.Running || agent.Status != domain.TaskStatusRunning {
			continue
		}
		session, _, err := conversationSessions{repository: adapter.agents.sessions}.LatestSession(task.ID, agent.TerminalID)
		if err != nil {
			return nil, err
		}
		working = append(working, teams.WorkingAgent{
			Recipient: teams.Recipient{TaskID: task.ID, TerminalID: agent.TerminalID},
			Name:      adapter.agents.displayName(agent.Agent),
			SessionID: session.ID,
		})
	}
	return working, nil
}

func (adapter teamAgents) LastRequest(agent teams.Recipient) teams.SaidMessage {
	conversation, err := adapter.agents.conversations.Conversation(agent.TaskID, agent.TerminalID, "")
	if err != nil {
		return teams.SaidMessage{}
	}
	return lastRequest(conversation.Messages)
}

// relayedMessage starts what Overdrive types into an agent for someone else
// than the user.
var relayedMessage = regexp.MustCompile(`^A message from .+?, not from the user[:,]`)

func lastRequest(messages []conversations.Message) teams.SaidMessage {
	for _, message := range slices.Backward(messages) {
		if text := commandLineMessage(message).Text; message.Role == conversations.RoleUser && text != "" && !relayedMessage.MatchString(text) {
			return teams.SaidMessage{Text: text, Time: message.Time}
		}
	}
	return teams.SaidMessage{}
}

// agentOf returns the agent a message is for, and whether the task has it.
func (adapter teamAgents) agentOf(recipient teams.Recipient) (cli.TaskAgent, bool, error) {
	task, err := adapter.tasks.Find(recipient.TaskID)
	if err != nil {
		return cli.TaskAgent{}, false, err
	}
	listed, err := adapter.agents.List(task)
	if err != nil {
		return cli.TaskAgent{}, false, err
	}
	terminalID := recipient.TerminalID
	if terminalID == "" {
		terminalID = domain.AgentTerminalID(recipient.TaskID)
	}
	for _, agent := range listed {
		if agent.TerminalID == terminalID {
			return agent, true, nil
		}
	}
	return cli.TaskAgent{}, false, nil
}

// CanBeTold is the rule of conversations.Guide, which never types into an
// agent that could be asking for a permission unseen.
func (adapter teamAgents) CanBeTold(recipient teams.Recipient) bool {
	agent, found, err := adapter.agentOf(recipient)
	return err == nil && found &&
		(adapter.agents.conversations.Supported(agent.Agent) || adapter.agents.launcher.ReportsRequests(agent.Agent))
}

// Tell holds the message back while the work gate is shut, the agent does not
// run, or something only the user can answer is open. An agent the user
// stopped is not started again: it hears the message once they resume it.
func (adapter teamAgents) Tell(recipient teams.Recipient, message string) (bool, error) {
	agent, found, err := adapter.agentOf(recipient)
	if err != nil || !found || !agent.Running {
		return false, err
	}
	if _, paused := adapter.gate.Paused(agent.Agent); paused {
		return false, nil
	}
	err = conversations.Guide(adapter.agents.conversations, adapter.agents.guided(agent), message, false)
	if failures.Is(err, failures.KindConflict) {
		return false, nil
	}
	return err == nil, err
}
