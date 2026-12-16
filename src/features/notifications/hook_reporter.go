package notifications

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	hookReportTimeout = 2 * time.Second
	// standardInputTimeout stops waiting for a payload when an agent leaves
	// the standard input of its hook open.
	standardInputTimeout = time.Second
)

// SendHookReport is run by the `overdrive hook <event>` subcommand inside an
// agent's hook. It forwards the event and its payload to the running
// application, and returns what the hook prints, if anything.
func SendHookReport(event string, payload json.RawMessage) (json.RawMessage, error) {
	url := os.Getenv(hookURLVariable)
	token := os.Getenv(hookTokenVariable)
	taskID := os.Getenv(hookTaskIDVariable)
	if url == "" || token == "" || taskID == "" {
		return nil, ErrHookUnavailable
	}

	report := HookReport{TaskID: taskID, AgentID: os.Getenv(hookAgentIDVariable), Event: event, Payload: payload}
	body, err := json.Marshal(report)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(HookTokenHeader, token)

	client := http.Client{Timeout: hookReportTimeout}
	response, err := client.Do(request)
	if err != nil {
		// Nobody listens while the application restarts into an update.
		if directory := os.Getenv(hookSpoolVariable); directory != "" && event != HookEventStatusLine {
			spool(directory, body)
		}
		return nil, err
	}
	defer response.Body.Close()
	return hookOutputOf(response), nil
}

// answerHookTimeout bounds the wait for the user's answer, under the hour
// the agent gives the hook.
const answerHookTimeout = 59 * time.Minute

// AskHook is run by `overdrive hook question` and `overdrive hook permission`:
// it waits for the user to answer in the chat and returns what the hook
// prints, or nothing when the user answers in the terminal.
func AskHook(event string, payload json.RawMessage) []byte {
	url := os.Getenv(hookURLVariable)
	token := os.Getenv(hookTokenVariable)
	taskID := os.Getenv(hookTaskIDVariable)
	if url == "" || token == "" || taskID == "" {
		return nil
	}
	body, err := json.Marshal(HookReport{TaskID: taskID, AgentID: os.Getenv(hookAgentIDVariable), Event: event, Payload: payload})
	if err != nil {
		return nil
	}
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(HookTokenHeader, token)
	response, err := (&http.Client{Timeout: answerHookTimeout}).Do(request)
	if err != nil {
		return nil
	}
	defer response.Body.Close()
	return hookOutputOf(response)
}

// hookOutputOf reads what the application wants a hook to print, if anything.
func hookOutputOf(response *http.Response) json.RawMessage {
	if response.StatusCode != http.StatusOK {
		return nil
	}
	output, err := io.ReadAll(io.LimitReader(response.Body, maximumHookBodySize))
	if err != nil || !json.Valid(output) {
		return nil
	}
	return output
}

// ReadHookPayload returns the JSON payload of a hook: Codex passes it as the last
// argument, Claude Code on the standard input. Anything that is not JSON is
// dropped.
func ReadHookPayload(arguments []string, standardInput io.Reader) json.RawMessage {
	if len(arguments) > 0 {
		last := strings.TrimSpace(arguments[len(arguments)-1])
		if json.Valid([]byte(last)) {
			return json.RawMessage(last)
		}
	}
	if standardInput == nil || isInteractive(standardInput) {
		return nil
	}
	read := make(chan []byte, 1)
	go func() {
		content, err := io.ReadAll(io.LimitReader(standardInput, maximumHookBodySize))
		if err != nil {
			content = nil
		}
		read <- bytes.TrimSpace(content)
	}()

	select {
	case content := <-read:
		if !json.Valid(content) {
			return nil
		}
		return json.RawMessage(content)
	case <-time.After(standardInputTimeout):
		return nil
	}
}

func isInteractive(reader io.Reader) bool {
	file, ok := reader.(*os.File)
	if !ok {
		return false
	}
	information, err := file.Stat()
	return err == nil && information.Mode()&os.ModeCharDevice != 0
}
