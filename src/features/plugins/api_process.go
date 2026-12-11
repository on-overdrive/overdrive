package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

const (
	// defaultProcessTimeout bounds a command when the plugin gives no limit.
	defaultProcessTimeout = time.Minute
	// maximumProcessTimeout bounds the limit a plugin may give.
	maximumProcessTimeout = 10 * time.Minute
	// maximumProcessOutput bounds what is kept of each output of a command.
	maximumProcessOutput = 4 * 1024 * 1024
)

// processRequest is a command a plugin runs.
type processRequest struct {
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
	// Directory is the absolute folder the command runs in, the home folder
	// when empty.
	Directory      string `json:"directory"`
	Input          string `json:"input"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
}

// processResult is what a command printed and how it ended.
type processResult struct {
	ExitCode       int    `json:"exitCode"`
	StandardOutput string `json:"standardOutput"`
	StandardError  string `json:"standardError"`
	// Truncated tells that an output was longer than what is kept.
	Truncated bool `json:"truncated"`
	TimedOut  bool `json:"timedOut"`
}

func readProcessRequest(raw json.RawMessage) (processRequest, error) {
	request, err := decodeParameters[processRequest](raw)
	if err != nil {
		return request, err
	}
	if strings.TrimSpace(request.Command) == "" {
		return request, fmt.Errorf("a command is needed")
	}
	if request.Directory == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return request, fmt.Errorf("finding the home folder: %w", err)
		}
		request.Directory = home
	}
	if !filepath.IsAbs(request.Directory) {
		return request, fmt.Errorf("the directory %s must be an absolute path", request.Directory)
	}
	if request.TimeoutSeconds < 0 || time.Duration(request.TimeoutSeconds)*time.Second > maximumProcessTimeout {
		return request, fmt.Errorf("timeoutSeconds must be between 0 and %d", int(maximumProcessTimeout.Seconds()))
	}
	return request, nil
}

func processPermission(raw json.RawMessage) (Permission, string, error) {
	request, err := readProcessRequest(raw)
	if err != nil {
		return "", "", err
	}
	words := []string{quoteArgument(request.Command)}
	for _, argument := range request.Arguments {
		words = append(words, quoteArgument(argument))
	}
	detail := strings.Join(words, " ") + "\nin " + request.Directory
	if request.Input != "" {
		// What the command reads matters as much as the command: sh reads a
		// whole script from it.
		detail += "\nwith this input:\n" + detailPart(request.Input)
	}
	return PermissionProcessRun, detail, nil
}

// quoteArgument writes an argument the way a shell reads it back, for the
// user to see exactly what runs.
func quoteArgument(argument string) string {
	if argument != "" && !strings.ContainsAny(argument, " \t\n'\"\\$`*?;&|<>(){}[]#~!") {
		return argument
	}
	return strconv.Quote(argument)
}

func runProcess(ctx context.Context, _ *Service, _ loadedPlugin, raw json.RawMessage) (any, error) {
	request, err := readProcessRequest(raw)
	if err != nil {
		return nil, failures.Wrap(failures.KindInvalidInput, err.Error(), err)
	}
	executable, err := executablelookup.Find(request.Command)
	if err != nil {
		return nil, failures.Wrap(failures.KindExecutableMissing, request.Command+" was not found", err)
	}
	timeout := defaultProcessTimeout
	if request.TimeoutSeconds > 0 {
		timeout = time.Duration(request.TimeoutSeconds) * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	command := exec.CommandContext(ctx, executable, request.Arguments...)
	command.Dir = request.Directory
	command.Env = append(os.Environ(), "PATH="+executablelookup.SearchPath())
	command.Stdin = strings.NewReader(request.Input)
	standardOutput := &boundedBuffer{limit: maximumProcessOutput}
	standardError := &boundedBuffer{limit: maximumProcessOutput}
	command.Stdout = standardOutput
	command.Stderr = standardError
	process.HideConsoleWindow(command)

	result := processResult{}
	runError := command.Run()
	var exitError *exec.ExitError
	switch {
	case runError == nil:
	case ctx.Err() != nil:
		result.TimedOut = true
		result.ExitCode = -1
	case errors.As(runError, &exitError):
		result.ExitCode = exitError.ExitCode()
	default:
		return nil, fmt.Errorf("running %s: %w", request.Command, runError)
	}
	result.StandardOutput = standardOutput.String()
	result.StandardError = standardError.String()
	result.Truncated = standardOutput.truncated || standardError.truncated
	return result, nil
}

// boundedBuffer keeps the beginning of an output, up to a limit.
type boundedBuffer struct {
	bytes.Buffer
	limit     int
	truncated bool
}

func (buffer *boundedBuffer) Write(content []byte) (int, error) {
	room := buffer.limit - buffer.Len()
	if room < len(content) {
		buffer.truncated = true
		if room > 0 {
			buffer.Buffer.Write(content[:room])
		}
		return len(content), nil
	}
	return buffer.Buffer.Write(content)
}
