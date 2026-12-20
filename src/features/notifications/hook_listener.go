package notifications

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Hook environment variables, the same as those the agents feature declares.
const (
	hookURLVariable     = "OVERDRIVE_HOOK_URL"
	hookTokenVariable   = "OVERDRIVE_HOOK_TOKEN"
	hookTaskIDVariable  = "OVERDRIVE_TASK_ID"
	hookAgentIDVariable = "OVERDRIVE_AGENT_ID"
	hookSpoolVariable   = "OVERDRIVE_HOOK_SPOOL"
	// HookTokenHeader carries the token that proves a request comes from an
	// agent started by this application.
	HookTokenHeader = "X-Overdrive-Token"
	hookPath        = "/hook"

	tokenByteCount       = 32
	maximumHookBodySize  = 1024 * 1024
	hookServerReadTimout = 5 * time.Second
)

// Hook event names, the same as those the agents feature declares.
const (
	hookEventPromptSubmitted  = "promptSubmitted"
	hookEventToolStarted      = "toolStarted"
	hookEventToolFinished     = "toolFinished"
	hookEventNeedsInput       = "needsInput"
	hookEventTurnCompleted    = "turnCompleted"
	hookEventTurnFailed       = "turnFailed"
	hookEventSessionStarted   = "sessionStarted"
	hookEventSubagentStarted  = "subagentStarted"
	hookEventSubagentFinished = "subagentFinished"
	// HookEventStatusLine reports context and plan usage, not a status.
	HookEventStatusLine = "statusLine"
	// HookEventQuestion and HookEventPermission wait for the user's answer.
	HookEventQuestion   = "question"
	HookEventPermission = "permission"
)

// IsAnswerHook reports whether a hook event waits for the user's answer.
func IsAnswerHook(event string) bool {
	return event == HookEventQuestion || event == HookEventPermission
}

// HookReport is what the hook subcommand sends.
type HookReport struct {
	TaskID  string          `json:"taskId"`
	AgentID string          `json:"agentId"`
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

// HookListener receives the events agent hooks report over HTTP on the
// loopback interface, authenticated by a random token.
type HookListener struct {
	sink      StatusSink
	usage     UsageSink
	subagents *SubagentTracker
	token     string
	listener  net.Listener
	server    *http.Server
	// address is the one to listen on again, empty for any free port.
	address        string
	spoolDirectory string
	desk           RequestDesk
	openRequests   *OpenRequestTracker
}

// NewHookListener returns a listener that reports to the sink. Call Start
// before starting agents.
func NewHookListener(sink StatusSink) (*HookListener, error) {
	tokenBytes := make([]byte, tokenByteCount)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("generating the hook token: %w", err)
	}
	return &HookListener{sink: sink, token: hex.EncodeToString(tokenBytes)}, nil
}

// SetSink sets the receiver of the statuses, wired after both exist.
func (listener *HookListener) SetSink(sink StatusSink) {
	listener.sink = sink
}

// SetUsageSink sets the receiver of the status line reports.
func (listener *HookListener) SetUsageSink(usage UsageSink) {
	listener.usage = usage
}

// SetRequestDesk sets what holds questions and permission requests until the
// user answers them in the chat.
func (listener *HookListener) SetRequestDesk(desk RequestDesk) {
	listener.desk = desk
}

// SetSubagentTracker sets the counter of the subagents of each task.
func (listener *HookListener) SetSubagentTracker(subagents *SubagentTracker) {
	listener.subagents = subagents
}

// SetOpenRequestTracker sets what follows the requests open in the terminals.
func (listener *HookListener) SetOpenRequestTracker(openRequests *OpenRequestTracker) {
	listener.openRequests = openRequests
}

// Start listens on a free loopback port, or on the one taken over.
func (listener *HookListener) Start() error {
	socket, err := listenAgain(listener.address)
	if err != nil {
		return fmt.Errorf("listening for agent hooks: %w", err)
	}
	listener.listener = socket

	routes := http.NewServeMux()
	routes.HandleFunc(hookPath, listener.handle)
	listener.server = &http.Server{Handler: routes, ReadHeaderTimeout: hookServerReadTimout}
	go func() { _ = listener.server.Serve(socket) }()
	return nil
}

// listenAgain listens on the address, or on any free port when it is taken.
func listenAgain(address string) (net.Listener, error) {
	if address != "" {
		if socket, err := net.Listen("tcp", address); err == nil {
			return socket, nil
		}
	}
	return net.Listen("tcp", "127.0.0.1:0")
}

// Stop closes the listener.
func (listener *HookListener) Stop() {
	if listener.server != nil {
		_ = listener.server.Shutdown(context.Background())
	}
}

// Environment returns the variables an agent needs to report to this
// listener.
func (listener *HookListener) Environment(taskID string, agentID string) map[string]string {
	environment := map[string]string{hookTaskIDVariable: taskID, hookAgentIDVariable: agentID}
	if listener.listener != nil {
		environment[hookURLVariable] = "http://" + listener.listener.Addr().String() + hookPath
		environment[hookTokenVariable] = listener.token
		if listener.spoolDirectory != "" {
			environment[hookSpoolVariable] = listener.spoolDirectory
		}
	}
	return environment
}

func (listener *HookListener) handle(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if subtle.ConstantTimeCompare([]byte(request.Header.Get(HookTokenHeader)), []byte(listener.token)) != 1 {
		http.Error(response, "forbidden", http.StatusForbidden)
		return
	}
	var report HookReport
	if err := json.NewDecoder(io.LimitReader(request.Body, maximumHookBodySize)).Decode(&report); err != nil {
		http.Error(response, "invalid report", http.StatusBadRequest)
		return
	}
	if IsAnswerHook(report.Event) {
		listener.answer(response, request, report)
		return
	}
	listener.dispatch(report)
	if listener.subagents != nil && listener.subagents.StopsAction(report) {
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write(subagentStopOutput())
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

// answer holds the hook until the user answers in the chat, then gives the
// hook what to print. Without an answer, the hook prints nothing and the
// agent asks in its terminal.
func (listener *HookListener) answer(response http.ResponseWriter, request *http.Request, report HookReport) {
	listener.dispatch(report)
	if listener.desk == nil || report.TaskID == "" {
		response.WriteHeader(http.StatusNoContent)
		return
	}
	output, answered := listener.desk.Ask(request.Context(), report.TaskID, report.AgentID, report.Event, report.Payload)
	if !answered {
		response.WriteHeader(http.StatusNoContent)
		return
	}
	if listener.openRequests != nil {
		listener.openRequests.Settle(report)
	}
	if listener.sink != nil {
		listener.sink.SetAgentStatus(report.TaskID, report.AgentID, domain.TaskStatusRunning)
	}
	response.Header().Set("Content-Type", "application/json")
	_, _ = response.Write(output)
}

// dispatch turns a hook report into a status and a session identifier.
func (listener *HookListener) dispatch(report HookReport) {
	if report.TaskID == "" || listener.sink == nil {
		return
	}
	if report.Event == HookEventStatusLine {
		if listener.usage != nil && len(report.Payload) > 0 {
			listener.usage.RecordStatusLine(report.TaskID, report.AgentID, report.Payload)
		}
		return
	}
	if listener.openRequests != nil {
		listener.openRequests.Observe(report)
	}
	if listener.subagents != nil && listener.subagents.Observe(report) {
		return
	}
	if identifier := sessionIdentifierOf(report.Payload); identifier != "" {
		listener.sink.RecordProviderSession(report.TaskID, report.AgentID, identifier)
	}
	if mode := permissionModeOf(report.Payload); mode != "" {
		listener.sink.RecordAgentMode(report.TaskID, report.AgentID, mode)
	}
	// A subagent at work does not hide that the agent itself waits for the user.
	if listener.openRequests != nil && subagentIdentifierOf(report.Payload) != "" && listener.openRequests.AgentAsks(report.AgentID) {
		return
	}
	if status, known := statusOfHook(report.Event, report.Payload); known {
		listener.sink.SetAgentStatus(report.TaskID, report.AgentID, status)
	}
}

// permissionModeOf reads the mode Claude Code gives its hooks; empty for a
// subagent, which may run in another mode than its agent.
func permissionModeOf(payload json.RawMessage) string {
	var fields struct {
		PermissionMode string `json:"permission_mode"`
	}
	if len(payload) == 0 || json.Unmarshal(payload, &fields) != nil || subagentIdentifierOf(payload) != "" {
		return ""
	}
	return fields.PermissionMode
}

// sessionIdentifierOf reads the session identifier Claude Code gives every
// hook on its standard input.
func sessionIdentifierOf(payload json.RawMessage) string {
	if len(payload) == 0 {
		return ""
	}
	var fields struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(payload, &fields); err != nil {
		return ""
	}
	return fields.SessionID
}

// ErrHookUnavailable is returned by SendHookReport outside an agent started
// by overdrive.
var ErrHookUnavailable = errors.New("not started by overdrive")
