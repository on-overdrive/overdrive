package app

import (
	"context"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/jira"
	"github.com/overdrive-app/overdrive/src/features/plugins"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/websessions"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// pluginTaskTitleLength bounds the title taken from the prompt of a task a
// plugin creates without one.
const pluginTaskTitleLength = 60

// pluginTasks lists and creates tasks for plugins.
type pluginTasks struct {
	orchestrator *tasks.Orchestrator
	service      *tasks.Service
}

func (adapter pluginTasks) List() ([]domain.Task, error) {
	return adapter.service.List()
}

func (adapter pluginTasks) Create(request plugins.TaskCreation) (domain.Task, error) {
	title := strings.TrimSpace(request.Title)
	if title == "" {
		title, _, _ = strings.Cut(strings.TrimSpace(request.Prompt), "\n")
		if runes := []rune(title); len(runes) > pluginTaskTitleLength {
			title = string(runes[:pluginTaskTitleLength])
		}
	}
	return adapter.orchestrator.Create(tasks.CreateRequest{
		ProjectID:          request.ProjectID,
		Title:              title,
		ProviderIdentifier: request.ProviderIdentifier,
		StartPoint:         tasks.StartPoint{Kind: "base"},
		Prompt:             request.Prompt,
	})
}

func (adapter pluginTasks) StartAgent(request plugins.AgentStart) error {
	return adapter.orchestrator.StartPromptedAgent(tasks.AgentStartRequest{
		TaskID:             request.TaskID,
		TerminalID:         request.TerminalID,
		ProviderIdentifier: request.ProviderIdentifier,
		Prompt:             request.Prompt,
	})
}

// pluginSessions lets plugins use the sessions the user opens in web
// applications.
type pluginSessions struct {
	service *websessions.Service
}

func (adapter pluginSessions) Connect(ctx context.Context, connection plugins.SessionConnection) error {
	return adapter.service.Connect(ctx, websessions.ConnectRequest(connection))
}

func (adapter pluginSessions) Fetch(ctx context.Context, request plugins.SessionRequest) (plugins.SessionResponse, error) {
	response, err := adapter.service.Fetch(ctx, websessions.Request(request))
	return plugins.SessionResponse(response), err
}

func (adapter pluginSessions) Status(origin string) plugins.SessionStatus {
	return plugins.SessionStatus(adapter.service.Status(origin))
}

func (adapter pluginSessions) Disconnect(origin string) {
	adapter.service.Disconnect(origin)
}

// pluginIssues gives plugins the issues of Jira.
type pluginIssues struct {
	jira *jira.Service
}

func (adapter pluginIssues) Issue(key string) (plugins.Issue, error) {
	configuration, err := adapter.jira.Configuration()
	if err != nil {
		return plugins.Issue{}, err
	}
	if !configuration.Connected() {
		return plugins.Issue{}, failures.New(failures.KindNotFound, "Jira is not connected")
	}
	issue, err := adapter.jira.Issue(key)
	if err != nil {
		return plugins.Issue{}, err
	}
	read := plugins.Issue{Key: issue.Key, Summary: issue.Summary, Type: issue.Type, Status: issue.Status, URL: issue.URL}
	if issue.Parent != nil {
		read.Parent = &plugins.IssueParent{Key: issue.Parent.Key, Summary: issue.Parent.Summary, Type: issue.Parent.Type}
	}
	return read, nil
}
