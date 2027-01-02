package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const taskIDVariable = "OVERDRIVE_TASK_ID"

// agentIDVariable names the terminal of the agent running the command.
const agentIDVariable = "OVERDRIVE_AGENT_ID"

// questionHintDelay is how long a command runs before it tells that the window
// may be asking something.
const questionHintDelay = 3 * time.Second

// Streams are the standard streams of the command line.
type Streams struct {
	Input  io.Reader
	Output io.Writer
	Errors io.Writer
}

// IsCommand reports whether the first argument of the process asks for the
// command line rather than the window.
func IsCommand(argument string) bool {
	if isHelp(argument) || argument == MCPCommand {
		return true
	}
	return slices.ContainsFunc(definitions, func(definition definition) bool {
		return definition.group == argument
	})
}

// Run sends the command to the running application, prints its JSON result
// and returns the exit code.
func Run(arguments []string, connectionFile string, streams Streams) int {
	if len(arguments) == 0 || isHelp(arguments[0]) || slices.ContainsFunc(arguments, isHelpFlag) {
		fmt.Fprint(streams.Output, usageText)
		return exitSuccess
	}
	answer, err := sendFromTerminal(arguments, connectionFile, streams)
	if err != nil {
		fmt.Fprintln(streams.Errors, "overdrive: "+err.Error())
		return exitFailure
	}
	if answer.Error != "" {
		fmt.Fprintln(streams.Errors, "overdrive: "+answer.Error)
		if answer.Usage {
			fmt.Fprintln(streams.Errors, "Run `overdrive help` for the commands.")
			return exitUsage
		}
		return exitFailure
	}
	encoder := json.NewEncoder(streams.Output)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(answer.Result); err != nil {
		return exitFailure
	}
	return exitSuccess
}

// sendFromTerminal sends a command. When no agent sends it and it takes long, it
// tells where the user may have to answer: nothing else shows in their terminal.
func sendFromTerminal(arguments []string, connectionFile string, streams Streams) (reply, error) {
	if os.Getenv(domain.AgentProofVariable) != "" {
		return send(context.Background(), arguments, connectionFile, streams.Input)
	}
	type outcome struct {
		answer reply
		err    error
	}
	ended := make(chan outcome, 1)
	go func() {
		answer, err := send(context.Background(), arguments, connectionFile, streams.Input)
		ended <- outcome{answer, err}
	}()
	select {
	case result := <-ended:
		return result.answer, result.err
	case <-time.After(questionHintDelay):
		fmt.Fprintln(streams.Errors, "overdrive: still waiting; Overdrive may be asking you something in its window")
	}
	result := <-ended
	return result.answer, result.err
}

func send(ctx context.Context, arguments []string, connectionFile string, standardInput io.Reader) (reply, error) {
	var answer reply
	notRunning := errors.New("the Overdrive application is not running")
	target, err := readConnection(connectionFile)
	if err != nil {
		return answer, notRunning
	}

	invocation := Invocation{Arguments: arguments, TaskID: os.Getenv(taskIDVariable), AgentID: os.Getenv(agentIDVariable)}
	invocation.WorkingDirectory, _ = os.Getwd()
	if readsStandardInput(arguments) && standardInput != nil {
		content, err := io.ReadAll(io.LimitReader(standardInput, maximumRequestSize))
		if err != nil {
			return answer, fmt.Errorf("reading the standard input: %w", err)
		}
		invocation.StandardInput = string(content)
	}
	body, err := json.Marshal(invocation)
	if err != nil {
		return answer, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, bytes.NewReader(body))
	if err != nil {
		return answer, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(tokenHeader, target.Token)
	if proof := os.Getenv(domain.AgentProofVariable); proof != "" {
		request.Header.Set(proofHeader, proof)
	}

	// No timeout: creating a worktree waits for its setup script.
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return answer, notRunning
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return answer, fmt.Errorf("the application refused the command: %s", response.Status)
	}
	return answer, json.NewDecoder(response.Body).Decode(&answer)
}

func readsStandardInput(arguments []string) bool {
	return slices.ContainsFunc(arguments, func(argument string) bool {
		return argument == standardInputMarker || strings.HasSuffix(argument, "="+standardInputMarker)
	})
}

func isHelp(argument string) bool {
	return argument == "help" || isHelpFlag(argument)
}

func isHelpFlag(argument string) bool {
	return argument == "--help" || argument == "-h"
}
