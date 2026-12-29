package projectchoice

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

const answerTimeout = time.Minute

// Request is a task whose project is not known yet.
type Request struct {
	// Work is what the user wrote, with the issue when there is one.
	Work string `json:"work"`
	// ProjectIDs are the projects to choose from.
	ProjectIDs         []string `json:"projectIds"`
	ProviderIdentifier string   `json:"providerIdentifier"`
}

// Service lets the frontend ask which project a task is for.
type Service struct {
	agents   Agents
	projects Projects
}

// NewService returns the service.
func NewService(agents Agents, projects Projects) *Service {
	return &Service{agents: agents, projects: projects}
}

// Choose returns the identifier of the project the agent picks. It fails when
// the agent cannot tell, for the user to choose. Cancelling the call stops it.
func (service *Service) Choose(ctx context.Context, request Request) (string, error) {
	if strings.TrimSpace(request.Work) == "" {
		return "", failures.New(failures.KindInvalidInput, "describe the task first")
	}
	projects, err := service.projects.Describe(request.ProjectIDs)
	if err != nil {
		return "", err
	}
	switch len(projects) {
	case 0:
		return "", failures.New(failures.KindInvalidInput, "add a project first")
	case 1:
		return projects[0].ID, nil
	}
	command, err := service.agents.Command(request.ProviderIdentifier)
	if err != nil {
		return "", err
	}
	// An empty folder, so that the agent reads nothing else of the user's.
	directory, err := os.MkdirTemp("", "overdrive-project-choice-")
	if err != nil {
		return "", fmt.Errorf("creating the folder of the project choice: %w", err)
	}
	defer func() { _ = os.RemoveAll(directory) }()
	reply, err := oneshot.Run(ctx, command, directory, buildPrompt(request.Work, projects), answerTimeout)
	if err != nil {
		return "", err
	}
	chosen, found := parseReply(reply, projects)
	if !found {
		return "", failures.New(failures.KindInvalidInput, command.AgentName+" could not tell which project this task is for: choose it")
	}
	return chosen.ID, nil
}

// parseReply reads the number of a project, alone on the last line.
func parseReply(reply string, projects []Project) (Project, bool) {
	lines := strings.Split(strings.TrimSpace(reply), "\n")
	last := strings.Trim(lines[len(lines)-1], " \t\r`*.")
	number, err := strconv.Atoi(last)
	if err != nil || number < 1 || number > len(projects) {
		return Project{}, false
	}
	return projects[number-1], true
}
