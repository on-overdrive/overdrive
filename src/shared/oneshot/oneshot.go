// Package oneshot runs a coding agent on one question given on its standard
// input and returns its reply.
package oneshot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

const (
	// outputClosingDelay bounds the wait for processes the agent leaves
	// holding its output once it is stopped.
	outputClosingDelay = 2 * time.Second
	errorExcerptLength = 400
)

// Command is how an agent answers one question given on its standard input.
type Command struct {
	AgentName string
	// Arguments start with the executable.
	Arguments []string
	// Environment is added to that of the application, such as the folder of
	// the account the agent runs with.
	Environment map[string]string
}

// Run asks the agent the question from the directory and returns what it
// printed. The agent is stopped when the context ends or the timeout passes.
func Run(ctx context.Context, command Command, directory string, question string, timeout time.Duration) (string, error) {
	executable, err := executablelookup.Find(command.Arguments[0])
	if err != nil {
		return "", failures.Wrap(failures.KindExecutableMissing, command.AgentName+" is not installed on this computer", err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	executable, leading := executablelookup.WithoutBatchWrapper(executable)
	child := exec.CommandContext(ctx, executable, append(leading, command.Arguments[1:]...)...)
	child.Dir = directory
	child.Env = append(os.Environ(), "PATH="+executablelookup.SearchPath())
	for name, value := range command.Environment {
		child.Env = append(child.Env, name+"="+value)
	}
	child.Stdin = strings.NewReader(question)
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
