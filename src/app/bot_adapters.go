package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/bots"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// botProjects registers the folders of the bots as hidden projects.
type botProjects struct {
	projects *projects.Service
}

func (adapter botProjects) AddHidden(path string) (domain.Project, error) {
	project, err := adapter.projects.Add(path)
	if err != nil || project.Hidden {
		return project, err
	}
	return adapter.projects.SetHidden(project.ID, true)
}

func (adapter botProjects) Remove(projectID string) error {
	return adapter.projects.Remove(projectID)
}

// botWorkspaces runs the agents of the bots in the workspaces of their
// folders.
type botWorkspaces struct {
	orchestrator *tasks.Orchestrator
	repository   *tasks.Repository
	terminals    *terminals.Manager
}

func (adapter botWorkspaces) Ensure(projectID string, title string) (domain.Task, error) {
	if err := adapter.orchestrator.EnsureMainWorkspace(projectID); err != nil {
		return domain.Task{}, err
	}
	task, found, err := adapter.repository.MainOf(projectID)
	if err != nil {
		return domain.Task{}, err
	}
	if !found {
		return domain.Task{}, failures.New(failures.KindNotFound, "the folder of the bot has no workspace")
	}
	if task.Title != title {
		return adapter.orchestrator.Rename(task.ID, title)
	}
	return task, nil
}

func (adapter botWorkspaces) StartAgent(request bots.AgentStart) error {
	return adapter.orchestrator.StartAgent(tasks.AgentStartRequest{
		TaskID:             request.TaskID,
		TerminalID:         request.TerminalID,
		ProviderIdentifier: request.ProviderIdentifier,
		Resume:             request.SessionID != "",
		SessionID:          request.SessionID,
		Prompt:             request.Prompt,
	})
}

func (adapter botWorkspaces) Running(terminalID string) bool {
	description, err := adapter.terminals.Describe(terminalID)
	return err == nil && description.Running
}

// botFolderTrust tells Claude Code that the user trusts the folders of the
// bots; the other agents do not ask.
type botFolderTrust struct{}

func (botFolderTrust) Trust(providerIdentifier string, folder string) error {
	if providerIdentifier != "claude-code" {
		return nil
	}
	return claudecode.TrustFolder(folder)
}

// commandLineBots lets the agents list the bots and write to them.
type commandLineBots struct {
	service *bots.Service
}

func (adapter commandLineBots) List() ([]cli.Bot, error) {
	all, err := adapter.service.List()
	if err != nil {
		return nil, err
	}
	listed := make([]cli.Bot, len(all))
	for index, bot := range all {
		listed[index] = cli.Bot{Name: bot.Name, Agent: bot.ProviderIdentifier}
	}
	return listed, nil
}

func (adapter commandLineBots) ProjectOf(name string) (string, error) {
	bot, err := bots.FindByName(adapter.service, name)
	return bot.ProjectID, err
}

func (adapter commandLineBots) Send(fromTaskID string, name string, message string) (cli.BotConversation, error) {
	bot, err := bots.FindByName(adapter.service, name)
	if err != nil {
		return cli.BotConversation{}, err
	}
	sender := "an agent working in Overdrive"
	reply := ""
	if from, found := bots.OfTask(adapter.service, fromTaskID); found {
		if from.ID == bot.ID {
			return cli.BotConversation{}, failures.New(failures.KindInvalidInput, "a bot does not write to itself")
		}
		sender = "the bot " + from.Name
		reply = "\n\nTo answer, run `\"$OVERDRIVE_CLI\" bot send --bot \"" + from.Name + "\" --message \"<your answer>\"`."
	}
	prompt := "A message from " + sender + ", sent through Overdrive:\n\n" + message + reply
	terminalID, err := adapter.service.StartConversation(bot.ID, prompt)
	return cli.BotConversation{Bot: bot.Name, TerminalID: terminalID}, err
}
