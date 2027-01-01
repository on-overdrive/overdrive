package gitcommand

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// eventsVariable names the file where git notes what it starts.
const eventsVariable = "GIT_TRACE2_EVENT"

// maximumEventLength bounds a line of that file, which a hook may write too.
const maximumEventLength = 1 << 20

// HookError tells that a hook of the repository stopped a command.
type HookError struct {
	Hook string
	Err  error
}

func (hookError *HookError) Error() string {
	return fmt.Sprintf("the %s hook failed: %v", hookError.Hook, hookError.Err)
}

func (hookError *HookError) Unwrap() error { return hookError.Err }

// Output is what the command and its hook printed.
func (hookError *HookError) Output() string {
	var commandError *CommandError
	if errors.As(hookError.Err, &commandError) {
		return commandError.Output
	}
	return ""
}

// gitEvent is a line git notes: a child it starts, or the end of one.
type gitEvent struct {
	Event   string `json:"event"`
	Session string `json:"sid"`
	Child   int    `json:"child_id"`
	Class   string `json:"child_class"`
	Hook    string `json:"hook_name"`
	Code    int    `json:"code"`
}

// failedHook returns the last hook that failed, empty for none. Those that run
// once all is done do not stop git.
func failedHook(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = file.Close() }()
	started, failed := map[string]string{}, ""
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, maximumEventLength)
	for lines.Scan() {
		var event gitEvent
		if json.Unmarshal(lines.Bytes(), &event) != nil {
			continue
		}
		child := fmt.Sprintf("%s %d", event.Session, event.Child)
		switch {
		case event.Event == "child_start" && event.Class == "hook" && !strings.HasPrefix(event.Hook, "post-"):
			started[child] = event.Hook
		case event.Event == "child_exit" && event.Code != 0 && started[child] != "":
			failed = started[child]
		}
	}
	return failed
}
