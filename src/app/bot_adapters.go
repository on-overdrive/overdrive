package app

import (
	"github.com/overdrive-app/overdrive/src/features/usage"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/bots"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/mcpservers"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/schedules"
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
		Work:               domain.AgentWorkBot,
	})
}

func (adapter botWorkspaces) Stop(terminalID string) error {
	return adapter.terminals.Close(terminalID)
}

func (adapter botWorkspaces) Busy(taskID string, terminalID string) bool {
	switch adapter.orchestrator.AgentStatuses(taskID)[terminalID] {
	case domain.TaskStatusCreating, domain.TaskStatusRunning, domain.TaskStatusWaitingForInput:
		return true
	default:
		return false
	}
}

func (adapter botWorkspaces) Running(terminalID string) bool {
	description, err := adapter.terminals.Describe(terminalID)
	return err == nil && description.Running
}

// botFirstPrompts reads the first message of a conversation from its transcript.
type botFirstPrompts struct {
	launcher agentLauncher
}

func (adapter botFirstPrompts) FirstPrompt(providerIdentifier string, providerSessionIdentifier string) string {
	prompt, _ := conversations.FirstPrompt(providerIdentifier, adapter.launcher.Transcript(providerIdentifier, providerSessionIdentifier))
	return prompt
}

func (adapter botFirstPrompts) Transcript(providerIdentifier string, providerSessionIdentifier string) string {
	return adapter.launcher.Transcript(providerIdentifier, providerSessionIdentifier)
}

// botTokens reads the tokens a bot used, from the transcripts of Claude Code.
type botTokens struct {
	projectsDirectory string
}

func (adapter botTokens) FolderTokens(providerIdentifier string, folder string, since time.Time) (bots.Tokens, bots.Tokens, bool) {
	if providerIdentifier != "claude-code" {
		return bots.Tokens{}, bots.Tokens{}, false
	}
	all, recent := usage.FolderTokens(adapter.projectsDirectory, folder, since)
	return botTokensOf(all), botTokensOf(recent), true
}

func botTokensOf(tokens usage.Tokens) bots.Tokens {
	return bots.Tokens{
		Input: tokens.Input, Output: tokens.Output, CacheCreation: tokens.CacheCreation,
		CacheRead: tokens.CacheRead, Total: tokens.Total, Cost: tokens.APICost,
	}
}

// botSchedules removes the scheduled tasks of a deleted conversation.
type botSchedules struct {
	service *schedules.Service
}

func (adapter *botSchedules) Delete(scheduleID string) error {
	return adapter.service.Delete(scheduleID)
}

// botFolderTrust tells Claude Code that the user trusts the folders of the
// bots, whichever account they run with; the other agents do not ask.
type botFolderTrust struct {
	// accountDirectories returns the configuration folders of the accounts,
	// the home one first.
	accountDirectories func() []string
}

func (adapter botFolderTrust) Trust(providerIdentifier string, folder string) error {
	if providerIdentifier != "claude-code" {
		return nil
	}
	// The home account keeps its list out of its folder: TrustFolder knows where.
	return claudecode.TrustFolder(folder, adapter.accountDirectories()[1:]...)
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

func (adapter commandLineBots) IsBot(taskID string) bool {
	_, found := bots.OfTask(adapter.service, taskID)
	return found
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
	prompt := "A message from " + sender + ", not from the user, sent through Overdrive:\n\n" + message + reply
	terminalID, err := bots.StartTitled(adapter.service, bot.ID, prompt, sender+": "+message)
	activity := bots.Activity{Kind: bots.ActivityMessage, Action: "message received", Detail: "From " + sender + ": " + message}
	if err != nil {
		activity.Failed, activity.Error = true, err.Error()
	}
	_ = bots.Record(adapter.service, bot.ID, activity)
	return cli.BotConversation{Bot: bot.Name, TerminalID: terminalID}, err
}

func (adapter commandLineBots) React(fromTaskID string, name string, event string, prompt string) (any, error) {
	var bot bots.Bot
	var err error
	if name != "" {
		bot, err = bots.FindByName(adapter.service, name)
	} else if found, ok := bots.OfTask(adapter.service, fromTaskID); ok {
		bot = found
	} else {
		err = failures.New(failures.KindInvalidInput, "this task runs no bot: choose one with --bot")
	}
	if err != nil {
		return nil, err
	}
	if prompt == "" {
		return bots.RemoveReaction(adapter.service, bot.ID, event)
	}
	return bots.SetReaction(adapter.service, bot.ID, event, prompt)
}

func (adapter commandLineBots) Tell(fromTaskID string, agentID string, message string) error {
	bot, found := bots.OfTask(adapter.service, fromTaskID)
	if !found {
		return failures.New(failures.KindInvalidInput, "only a bot tells the user something")
	}
	return bots.Tell(adapter.service, bot.ID, agentID, message)
}

// readOnlyActions are the commands that change nothing, left out of the
// activity of the bots.
var readOnlyActions = map[string]bool{
	"list": true, "show": true, "branches": true, "tunnels": true,
	"agents": true, "read": true, "wait": true, "status": true,
}

// botActivity keeps the commands each bot runs, in its activity.
type botActivity struct {
	service *bots.Service
}

func (adapter botActivity) Observe(invocation cli.Invocation, result any, failure error) {
	if invocation.TaskID == "" || len(invocation.Arguments) < 2 || readOnlyActions[invocation.Arguments[1]] {
		return
	}
	bot, found := bots.OfTask(adapter.service, invocation.TaskID)
	if !found {
		return
	}
	activity := bots.Activity{
		Kind:       bots.ActivityCommand,
		Action:     invocation.Arguments[0] + " " + invocation.Arguments[1],
		Detail:     commandLine(invocation.Arguments[2:], invocation.StandardInput),
		TerminalID: invocation.AgentID,
	}
	if schedule, ok := result.(cli.Schedule); ok && activity.Action == "schedule create" {
		activity.ScheduleID = schedule.ID
	}
	if failure != nil {
		activity.Failed, activity.Error = true, failure.Error()
	}
	_ = bots.Record(adapter.service, bot.ID, activity)
}

// commandLine writes arguments back as typed, the text read from the
// standard input in place of its marker.
func commandLine(arguments []string, standardInput string) string {
	words := make([]string, len(arguments))
	for index, argument := range arguments {
		switch {
		case argument == "-" && standardInput != "":
			words[index] = strconv.Quote(strings.TrimSpace(standardInput))
		case argument == "" || strings.ContainsAny(argument, " \t\n\"'"):
			words[index] = strconv.Quote(argument)
		default:
			words[index] = argument
		}
	}
	return strings.Join(words, " ")
}

// botAgentExtras gives the agents of a bot the model, the profile and the MCP
// servers of its settings.
type botAgentExtras struct {
	bots    *bots.Service
	servers *mcpservers.Service
}

func (adapter *botAgentExtras) ExtrasOf(projectID string) (tasks.AgentExtras, bool) {
	if adapter.bots == nil {
		return tasks.AgentExtras{}, false
	}
	settings, found := bots.SettingsOfProject(adapter.bots, projectID)
	if !found {
		return tasks.AgentExtras{}, false
	}
	extras := tasks.AgentExtras{
		Choice:                settings.Choice,
		ContextProfile:        settings.ProfileIdentifier,
		LeftOutOverdriveTools: settings.LeftOutOverdriveTools,
	}
	for _, selection := range settings.Servers {
		// A server since removed or turned off is not given.
		server, enabled := adapter.servers.Find(selection.ServerID)
		if !enabled {
			continue
		}
		extras.MCPServers = append(extras.MCPServers, tasks.MCPServerSpecification{
			Name: server.Name, Command: server.Command, Arguments: server.Arguments, Environment: server.Environment,
			URL: server.URL, Headers: server.Headers, LeftOutTools: selection.LeftOutTools,
		})
	}
	return extras, true
}
