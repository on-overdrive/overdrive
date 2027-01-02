package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// MCPCommand is the argument that starts the MCP server: `overdrive mcp`.
const MCPCommand = "mcp"

// MCP protocol versions the server speaks, the newest first.
var mcpProtocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// maximumMCPMessageSize bounds a message read from the client.
const maximumMCPMessageSize = 4 * 1024 * 1024

// JSON-RPC error codes.
const (
	jsonRPCParseError     = -32700
	jsonRPCMethodNotFound = -32601
	jsonRPCInvalidParams  = -32602
)

const mcpInstructions = `Overdrive runs this agent, in a task: a worktree and a branch of a project. Its tools read the pull requests of the user and the status of a branch, list and create tasks, talk to their agents, coordinate the agents of a change across projects, and run the project where the user sees it. The ssh tools use the SSH connections the user saved in Overdrive: list them, run a command on a host, copy files between the worktree and a host, or forward a remote port to a local one. The user is asked before each use, unless they already allowed the connection for this task or project, so a call may wait for their answer: say why in the reason. A denied request fails; do not retry it unless the user asks.`

// mcpMessage is a JSON-RPC request, notification or response.
type mcpMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// invoker sends a command to the running application.
type invoker func(ctx context.Context, arguments []string) (reply, error)

// mcpServer answers one client over its standard streams. Tool calls run in
// parallel, since one may wait minutes for the user.
type mcpServer struct {
	version string
	invoke  invoker
	output  io.Writer

	writing sync.Mutex
	calls   sync.WaitGroup
	mutex   sync.Mutex
	running map[string]context.CancelFunc
	// cancelled are the calls the client cancelled, which get no response.
	cancelled map[string]bool
	// leftOut are the tools the user turned off.
	leftOut []string
}

// RunMCPServer serves the tools of Overdrive over MCP on the standard
// streams until the client closes them, and returns the exit code.
func RunMCPServer(connectionFile string, version string, streams Streams) int {
	server := &mcpServer{
		version:   version,
		output:    streams.Output,
		running:   map[string]context.CancelFunc{},
		cancelled: map[string]bool{},
		leftOut:   strings.Split(os.Getenv(LeftOutToolsVariable), ","),
		invoke: func(ctx context.Context, arguments []string) (reply, error) {
			return send(ctx, arguments, connectionFile, nil)
		},
	}
	if err := server.serve(streams.Input); err != nil {
		fmt.Fprintln(streams.Errors, "overdrive mcp: "+err.Error())
		return exitFailure
	}
	return exitSuccess
}

func (server *mcpServer) serve(input io.Reader) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumMCPMessageSize)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var message mcpMessage
		if err := json.Unmarshal(line, &message); err != nil {
			server.write(mcpMessage{ID: json.RawMessage("null"), Error: &mcpError{Code: jsonRPCParseError, Message: "invalid JSON"}})
			continue
		}
		server.handle(ctx, message)
	}
	// The client left: calls still waiting withdraw their requests.
	cancel()
	server.calls.Wait()
	return scanner.Err()
}

func (server *mcpServer) handle(ctx context.Context, message mcpMessage) {
	isRequest := len(message.ID) > 0
	switch message.Method {
	case "initialize":
		server.respond(message.ID, server.initialize(message.Params), nil)
	case "ping":
		server.respond(message.ID, struct{}{}, nil)
	case "tools/list":
		offered := slices.DeleteFunc(MCPTools(), func(tool MCPTool) bool { return slices.Contains(server.leftOut, tool.Name) })
		server.respond(message.ID, map[string]any{"tools": offered}, nil)
	case "tools/call":
		server.startCall(ctx, message)
	case "notifications/cancelled":
		server.cancel(message.Params)
	default:
		if isRequest {
			server.respond(message.ID, nil, &mcpError{Code: jsonRPCMethodNotFound, Message: "unknown method " + message.Method})
		}
	}
}

func (server *mcpServer) initialize(parameters json.RawMessage) map[string]any {
	var request struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(parameters, &request)
	version := mcpProtocolVersions[0]
	if slices.Contains(mcpProtocolVersions, request.ProtocolVersion) {
		version = request.ProtocolVersion
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "overdrive", "version": server.version},
		"instructions":    mcpInstructions,
	}
}

func (server *mcpServer) startCall(ctx context.Context, message mcpMessage) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(message.Params, &call); err != nil {
		server.respond(message.ID, nil, &mcpError{Code: jsonRPCInvalidParams, Message: "invalid tool call"})
		return
	}
	if slices.Contains(server.leftOut, call.Name) {
		server.respond(message.ID, nil, &mcpError{Code: jsonRPCInvalidParams, Message: "the user turned " + call.Name + " off in Overdrive"})
		return
	}
	arguments, err := commandForTool(call.Name, call.Arguments)
	if err != nil {
		server.respond(message.ID, nil, &mcpError{Code: jsonRPCInvalidParams, Message: err.Error()})
		return
	}
	callContext, cancel := context.WithCancel(ctx)
	key := string(message.ID)
	server.mutex.Lock()
	server.running[key] = cancel
	server.mutex.Unlock()
	server.calls.Add(1)
	go func() {
		defer server.calls.Done()
		answer, err := server.invoke(callContext, arguments)
		server.mutex.Lock()
		cancelledByClient := server.cancelled[key]
		delete(server.running, key)
		delete(server.cancelled, key)
		server.mutex.Unlock()
		cancel()
		if !cancelledByClient {
			server.respond(message.ID, toolResult(answer, err), nil)
		}
	}()
}

func (server *mcpServer) cancel(parameters json.RawMessage) {
	var notification struct {
		RequestID json.RawMessage `json:"requestId"`
	}
	if json.Unmarshal(parameters, &notification) != nil {
		return
	}
	key := string(notification.RequestID)
	server.mutex.Lock()
	cancel, found := server.running[key]
	if found {
		server.cancelled[key] = true
	}
	server.mutex.Unlock()
	if found {
		cancel()
	}
}

// toolResult reports a failed command as a tool error the agent reads, not
// as a protocol error.
func toolResult(answer reply, err error) map[string]any {
	text, isError := "", false
	switch {
	case err != nil:
		text, isError = err.Error(), true
	case answer.Error != "":
		text, isError = answer.Error, true
	default:
		encoded, _ := json.MarshalIndent(answer.Result, "", "  ")
		text = string(encoded)
	}
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": isError,
	}
}

func (server *mcpServer) respond(id json.RawMessage, result any, failure *mcpError) {
	if len(id) == 0 {
		return
	}
	if failure == nil && result == nil {
		result = struct{}{}
	}
	server.write(mcpMessage{ID: id, Result: result, Error: failure})
}

func (server *mcpServer) write(message mcpMessage) {
	message.JSONRPC = "2.0"
	encoded, err := json.Marshal(message)
	if err != nil {
		return
	}
	server.writing.Lock()
	defer server.writing.Unlock()
	_, _ = server.output.Write(append(encoded, '\n'))
}

// toolArguments are the arguments every tool may take; each uses some.
type toolArguments struct {
	Connection     string `json:"connection"`
	Command        string `json:"command"`
	Reason         string `json:"reason"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	LocalPath      string `json:"local_path"`
	RemotePath     string `json:"remote_path"`
	RemoteHost     string `json:"remote_host"`
	RemotePort     int    `json:"remote_port"`
	TunnelID       string `json:"tunnel_id"`
	Task           string `json:"task"`
	Terminal       string `json:"terminal"`
	Project        string `json:"project"`
	Title          string `json:"title"`
	Prompt         string `json:"prompt"`
	Agent          string `json:"agent"`
	Model          string `json:"model"`
	Effort         string `json:"effort"`
	Message        string `json:"message"`
	Lines          int    `json:"lines"`
	Signal         string `json:"signal"`
	Failed         bool   `json:"failed"`
	Next           any    `json:"next"`
	Stage          string `json:"stage"`
	Report         string `json:"report"`
	OutsideSandbox bool   `json:"outside_sandbox"`
}

// withOptional appends the flag and its value when the value is given.
func withOptional(command []string, flag string, value string) []string {
	if value == "" {
		return command
	}
	return append(command, flag, value)
}

// withSwitch appends the flag when it is on.
func withSwitch(command []string, flag string, on bool) []string {
	if !on {
		return command
	}
	return append(command, flag)
}

// withTask appends the task when one is named; the command takes the task of
// the agent otherwise.
func withTask(command []string, task string) []string {
	if task == "" {
		return command
	}
	return append(command, task)
}

// commandForTool turns a tool call into the command line arguments of the
// same action.
func commandForTool(name string, raw json.RawMessage) ([]string, error) {
	var arguments toolArguments
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &arguments); err != nil {
			return nil, fmt.Errorf("invalid arguments for %s: %w", name, err)
		}
	}
	reason := []string{"--reason", arguments.Reason}
	switch name {
	case "pull_requests_list":
		return []string{"review", "board"}, nil
	case "pull_request_status":
		return withTask([]string{"review", "show"}, arguments.Task), nil
	case "project_list":
		return []string{"project", "list"}, nil
	case "task_list":
		return withOptional([]string{"task", "list"}, "--project", arguments.Project), nil
	case "task_show":
		return withTask([]string{"task", "show"}, arguments.Task), nil
	case "task_create":
		command := []string{"task", "create", "--title", arguments.Title, "--prompt", arguments.Prompt}
		command = withOptional(withOptional(command, "--project", arguments.Project), "--agent", arguments.Agent)
		return withOptional(withOptional(command, "--model", arguments.Model), "--effort", arguments.Effort), nil
	case "task_read":
		return withOptional(withTask([]string{"task", "read"}, arguments.Task), "--terminal", arguments.Terminal), nil
	case "task_send":
		return withOptional([]string{"task", "send", arguments.Task, "--message", arguments.Message}, "--terminal", arguments.Terminal), nil
	case "team_show":
		return withTask([]string{"team", "show"}, arguments.Task), nil
	case "team_signal":
		return withSwitch(withOptional([]string{"team", "signal", arguments.Signal}, "--message", arguments.Message), "--failed", arguments.Failed), nil
	case "team_wait":
		return withSwitch([]string{"team", "wait", arguments.Signal}, "--next", arguments.Next == true), nil
	case toolStageShow:
		return withTask([]string{"stage", "show"}, arguments.Task), nil
	case toolStageFinish:
		next, _ := arguments.Next.(string)
		finish := withOptional([]string{"stage", "finish", arguments.Stage}, "--next", next)
		return withOptional(finish, "--report", arguments.Report), nil
	case toolStageMove:
		move := append(withTask([]string{"stage", "move"}, arguments.Task), "--to", arguments.Stage)
		return withOptional(move, "--report", arguments.Report), nil
	case "app_run":
		command := withSwitch([]string{"app", "run"}, "--outside-sandbox", arguments.OutsideSandbox)
		command = withOptional(command, "--reason", arguments.Reason)
		return withOptional(command, commandSeparator, arguments.Command), nil
	case "app_logs":
		if arguments.Lines > 0 {
			return []string{"app", "logs", "--lines", strconv.Itoa(arguments.Lines)}, nil
		}
		return []string{"app", "logs"}, nil
	case "app_stop":
		return []string{"app", "stop"}, nil
	case toolSandboxRun:
		command := append([]string{"sandbox", "run"}, reason...)
		if arguments.TimeoutSeconds > 0 {
			command = append(command, "--timeout", strconv.Itoa(arguments.TimeoutSeconds)+"s")
		}
		return append(command, commandSeparator, arguments.Command), nil
	case "ssh_list_connections":
		return []string{"ssh", "list"}, nil
	case "ssh_run":
		command := append([]string{"ssh", "run", arguments.Connection}, reason...)
		if arguments.TimeoutSeconds > 0 {
			command = append(command, "--timeout", strconv.Itoa(arguments.TimeoutSeconds)+"s")
		}
		return append(command, commandSeparator, arguments.Command), nil
	case "ssh_upload":
		return append([]string{"ssh", "upload", arguments.Connection, arguments.LocalPath, arguments.RemotePath}, reason...), nil
	case "ssh_download":
		return append([]string{"ssh", "download", arguments.Connection, arguments.RemotePath, arguments.LocalPath}, reason...), nil
	case "ssh_forward_port":
		command := []string{"ssh", "forward", arguments.Connection, "--remote-port", strconv.Itoa(arguments.RemotePort)}
		if arguments.RemoteHost != "" {
			command = append(command, "--remote-host", arguments.RemoteHost)
		}
		return append(command, reason...), nil
	case "ssh_list_tunnels":
		return []string{"ssh", "tunnels"}, nil
	case "ssh_close_tunnel":
		return []string{"ssh", "close-tunnel", arguments.TunnelID}, nil
	}
	return nil, fmt.Errorf("unknown tool %s", name)
}
