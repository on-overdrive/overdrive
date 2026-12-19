package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/bots"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/notifications"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
)

func (adapter commandLineTasks) WorktreeState(taskID string) (cli.WorktreeState, error) {
	missing, err := adapter.service.WorktreeMissing(taskID)
	if err != nil || missing {
		return cli.WorktreeState{Missing: missing, FirstUncommittedFiles: []string{}}, err
	}
	risks, err := adapter.service.DeletionRisks(taskID)
	return cli.WorktreeState{
		UncommittedFiles:      risks.UncommittedFiles,
		FirstUncommittedFiles: risks.FirstUncommittedFiles,
		UnpushedCommits:       risks.UnpushedCommits,
		LostCommits:           risks.LostCommits,
	}, err
}

func (adapter commandLineTasks) RestoreWorktree(taskID string) error {
	return adapter.service.RestoreWorktree(taskID)
}

// commandLineTaskAgents lets an agent, such as a bot, follow and guide the
// agents of the tasks.
type commandLineTaskAgents struct {
	tasks         *tasks.Service
	sessions      *sessions.Repository
	terminals     *terminals.Manager
	conversations *conversations.Service
	openRequests  *notifications.OpenRequestTracker
	launcher      agentLauncher
	bots          *bots.Service
}

func (adapter commandLineTaskAgents) List(task domain.Task) ([]cli.TaskAgent, error) {
	statuses := adapter.tasks.AgentStatuses(task.ID)
	first := domain.AgentTerminalID(task.ID)
	terminalIDs := []string{}
	for terminalID := range statuses {
		// An agent the user started by hand in a shell keeps no conversation.
		if terminalID != first && domain.IsAgentTerminal(task.ID, terminalID) {
			terminalIDs = append(terminalIDs, terminalID)
		}
	}
	slices.Sort(terminalIDs)
	if _, known := statuses[first]; known || task.ProviderIdentifier != "" {
		terminalIDs = append([]string{first}, terminalIDs...)
	}
	agents := make([]cli.TaskAgent, len(terminalIDs))
	for index, terminalID := range terminalIDs {
		session, found, err := conversationSessions{repository: adapter.sessions}.LatestSession(task.ID, terminalID)
		if err != nil {
			return nil, err
		}
		agent := cli.TaskAgent{
			TaskID: task.ID, TaskTitle: task.Title, ProjectID: task.ProjectID, TerminalID: terminalID,
			Agent:    task.ProviderIdentifier,
			Running:  terminalRunner{manager: adapter.terminals}.IsRunning(terminalID),
			Status:   statuses[terminalID],
			AsksUser: adapter.openRequests.IsOpen(terminalID) || len(adapter.conversations.Requests().Pending(terminalID)) > 0,
		}
		if found {
			agent.Agent = session.ProviderIdentifier
		}
		if agent.Status == "" {
			// No agent ran here since the application started.
			agent.Status = task.Status
		}
		agents[index] = agent
	}
	return agents, nil
}

func (adapter commandLineTaskAgents) Messages(agent cli.TaskAgent) ([]cli.AgentMessage, bool, error) {
	conversation, err := adapter.conversations.Conversation(agent.TaskID, agent.TerminalID, "")
	if err != nil || !conversation.Supported {
		return nil, false, err
	}
	messages := []cli.AgentMessage{}
	for _, message := range conversation.Messages {
		if translated := commandLineMessage(message); translated.Text != "" || len(translated.Tools) > 0 {
			messages = append(messages, translated)
		}
	}
	return messages, true, nil
}

func commandLineMessage(message conversations.Message) cli.AgentMessage {
	translated := cli.AgentMessage{Role: message.Role, Time: message.Time}
	texts := []string{}
	for _, part := range message.Parts {
		switch {
		case part.Kind == conversations.PartText && part.Text != "":
			texts = append(texts, part.Text)
		case part.Tool != nil:
			line := strings.TrimSpace(part.Tool.Name + " " + part.Tool.Summary)
			switch {
			case !part.Tool.Done:
				line += " (not finished)"
			case part.Tool.Failed:
				line += " (failed)"
			}
			translated.Tools = append(translated.Tools, line)
		}
	}
	translated.Text = strings.Join(texts, "\n\n")
	return translated
}

func (adapter commandLineTaskAgents) Screen(agent cli.TaskAgent) (string, error) {
	output, err := assistantTerminals{manager: adapter.terminals}.Output(agent.TerminalID)
	return output.Text, err
}

func (adapter commandLineTaskAgents) Send(from cli.Sender, agent cli.TaskAgent, message string, now bool) error {
	// The agent must not take another one for the user, whose word weighs more.
	// The chat recognises these words: see relayed-message.ts.
	signed := "A message from " + adapter.nameFor(agent, from) + ", not from the user, sent through Overdrive:\n\n" + message
	if sharesFolder(agent, from) {
		signed += fmt.Sprintf("\n\nTo answer it: `\"$OVERDRIVE_CLI\" task send %s --terminal %s --message \"...\"`", from.TaskID, from.AgentID)
	}
	return conversations.Guide(adapter.conversations, adapter.guided(agent), signed, now)
}

func (adapter commandLineTaskAgents) Interrupt(agent cli.TaskAgent) error {
	return conversations.InterruptGuided(adapter.conversations, adapter.guided(agent))
}

func (adapter commandLineTaskAgents) Stop(agent cli.TaskAgent) error {
	return adapter.terminals.Close(agent.TerminalID)
}

func (adapter commandLineTaskAgents) guided(agent cli.TaskAgent) conversations.GuidedAgent {
	return conversations.GuidedAgent{
		TaskID: agent.TaskID, TerminalID: agent.TerminalID, Running: agent.Running,
		Working:         agent.Status == domain.TaskStatusRunning,
		Waiting:         agent.Status == domain.TaskStatusWaitingForInput,
		Asking:          agent.AsksUser,
		ReportsRequests: adapter.launcher.ReportsRequests(agent.Agent),
	}
}

// sharesFolder reports whether the sender is another agent of the same task.
func sharesFolder(agent cli.TaskAgent, from cli.Sender) bool {
	return from.AgentID != "" && from.TaskID == agent.TaskID
}

// nameFor names the sender as the agent that receives its message knows it.
func (adapter commandLineTaskAgents) nameFor(agent cli.TaskAgent, from cli.Sender) string {
	if _, isBot := bots.OfTask(adapter.bots, from.TaskID); isBot || !sharesFolder(agent, from) {
		return adapter.nameOf(from)
	}
	session, found, err := conversationSessions{repository: adapter.sessions}.LatestSession(from.TaskID, from.AgentID)
	if err != nil || !found {
		return "the other agent of your folder"
	}
	return "the " + adapter.displayName(session.ProviderIdentifier) + " agent sharing your folder"
}

// displayName returns the name the user knows an agent by.
func (adapter commandLineTaskAgents) displayName(providerIdentifier string) string {
	provider, err := adapter.launcher.registry.Find(providerIdentifier)
	if err != nil {
		return providerIdentifier
	}
	return provider.Descriptor().DisplayName
}

func (adapter commandLineTaskAgents) nameOf(from cli.Sender) string {
	if bot, found := bots.OfTask(adapter.bots, from.TaskID); found {
		return "the bot " + bot.Name
	}
	if from.AgentID != "" {
		if task, found := adapter.taskOf(from); found {
			return fmt.Sprintf("the agent of the task %q", task.Title)
		}
		return "an agent working in Overdrive"
	}
	return "the command line"
}

// taskOf returns the task a message comes from, so its receiver can answer.
func (adapter commandLineTaskAgents) taskOf(from cli.Sender) (domain.Task, bool) {
	listed, err := adapter.tasks.List()
	if err != nil {
		return domain.Task{}, false
	}
	position := slices.IndexFunc(listed, func(task domain.Task) bool { return task.ID == from.TaskID })
	if position < 0 || listed[position].IsMain() {
		return domain.Task{}, false
	}
	return listed[position], true
}
