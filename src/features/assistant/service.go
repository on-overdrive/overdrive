package assistant

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

const (
	answerTimeout = 3 * time.Minute
	// outputClosingDelay bounds the wait for processes the agent leaves
	// holding its output once it is stopped.
	outputClosingDelay = 2 * time.Second
	errorExcerptLength = 400
	// failureOutputLines and failureOutputLength bound the output of a
	// failed script given to the agent: its end holds the error.
	failureOutputLines  = 150
	failureOutputLength = 12000
)

// Request is a question about a script or a worktree hook.
type Request struct {
	Kind     Kind   `json:"kind"`
	Question string `json:"question"`
	// Current is the script as it is now, empty for none.
	Current string `json:"current"`
	// Interpreter names what runs a script or a hook, empty for the default
	// shell of a hook.
	Interpreter string `json:"interpreter"`
	// ProjectID lets the agent read the repository of a project.
	ProjectID          string `json:"projectId"`
	ProviderIdentifier string `json:"providerIdentifier"`
	// FailedTerminalID names the terminal where the current script just
	// failed, so the agent fixes it from what it printed; empty for none.
	FailedTerminalID string `json:"failedTerminalId"`
}

// Answer is the reply of the agent.
type Answer struct {
	Explanation string `json:"explanation"`
	// Script is the proposed script, empty when the agent only replied.
	Script string `json:"script"`
}

// Service lets the frontend ask the assistant.
type Service struct {
	agents    Agents
	projects  Projects
	terminals Terminals
}

// NewService returns the assistant.
func NewService(agents Agents, projects Projects, terminals Terminals) *Service {
	return &Service{agents: agents, projects: projects, terminals: terminals}
}

// Ask runs the agent on the question and returns what it proposes.
// Cancelling the call stops the agent.
func (service *Service) Ask(ctx context.Context, request Request) (Answer, error) {
	if strings.TrimSpace(request.Question) == "" {
		return Answer{}, failures.New(failures.KindInvalidInput, "describe what the script should do")
	}
	command, err := service.agents.Command(request.ProviderIdentifier)
	if err != nil {
		return Answer{}, err
	}
	failure, err := service.failure(request.FailedTerminalID)
	if err != nil {
		return Answer{}, err
	}
	directory, err := service.directory(request.ProjectID)
	if err != nil {
		return Answer{}, err
	}
	if request.ProjectID == "" {
		defer os.RemoveAll(directory)
	}
	prompt := buildPrompt(request, runtime.GOOS, request.ProjectID != "", failure)
	reply, err := run(ctx, command, directory, prompt)
	if err != nil {
		return Answer{}, err
	}
	return parseAnswer(reply), nil
}

// failure is how the current script failed in the terminal, nil when the
// request names none.
func (service *Service) failure(terminalID string) (*Failure, error) {
	if terminalID == "" {
		return nil, nil
	}
	output, err := service.terminals.Output(terminalID)
	if err != nil {
		return nil, fmt.Errorf("reading the output of the failed script: %w", err)
	}
	if output.Running {
		return nil, failures.New(failures.KindInvalidInput, "the script is still running")
	}
	return &Failure{
		ExitCode: output.ExitCode,
		Output:   terminaltext.LastLines(output.Text, failureOutputLines, failureOutputLength),
	}, nil
}

// directory is the repository of the project, else an empty folder so the
// agent reads nothing of the user's.
func (service *Service) directory(projectID string) (string, error) {
	if projectID != "" {
		return service.projects.Directory(projectID)
	}
	directory, err := os.MkdirTemp("", "overdrive-assistant-")
	if err != nil {
		return "", fmt.Errorf("creating the assistant directory: %w", err)
	}
	return directory, nil
}

func run(ctx context.Context, command Command, directory string, prompt string) (string, error) {
	executable, err := executablelookup.Find(command.Arguments[0])
	if err != nil {
		return "", failures.Wrap(failures.KindExecutableMissing, command.AgentName+" is not installed on this computer", err)
	}
	ctx, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	child := exec.CommandContext(ctx, executable, command.Arguments[1:]...)
	child.Dir = directory
	child.Env = append(os.Environ(), "PATH="+executablelookup.SearchPath())
	child.Stdin = strings.NewReader(prompt)
	child.WaitDelay = outputClosingDelay
	var output, errorOutput bytes.Buffer
	child.Stdout, child.Stderr = &output, &errorOutput
	process.HideConsoleWindow(child)
	if err := child.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", failures.Wrap(failures.KindInvalidInput, command.AgentName+" took too long to answer", err)
		}
		// Some agents report their errors on the standard output.
		detail := strings.TrimSpace(errorOutput.String())
		if detail == "" {
			detail = strings.TrimSpace(output.String())
		}
		if len(detail) > errorExcerptLength {
			detail = strings.ToValidUTF8(detail[len(detail)-errorExcerptLength:], "")
		}
		return "", fmt.Errorf("%s could not answer: %w: %s", command.AgentName, err, detail)
	}
	return output.String(), nil
}
