package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
)

type recordedInvocations struct {
	mutex     sync.Mutex
	arguments [][]string
}

func (recorded *recordedInvocations) invoke(_ context.Context, arguments []string) (reply, error) {
	recorded.mutex.Lock()
	defer recorded.mutex.Unlock()
	recorded.arguments = append(recorded.arguments, arguments)
	if arguments[1] == "run" {
		return reply{Error: "the user denied the use of prod"}, nil
	}
	return reply{Result: []SSHConnection{{Name: "prod"}}}, nil
}

// exchange sends the lines to a server and returns its responses by id.
func exchange(t *testing.T, recorded *recordedInvocations, lines ...string) map[string]mcpMessage {
	t.Helper()
	return exchangeLeavingOut(t, recorded, nil, lines...)
}

// exchangeLeavingOut is exchange with tools the user turned off.
func exchangeLeavingOut(t *testing.T, recorded *recordedInvocations, leftOut []string, lines ...string) map[string]mcpMessage {
	t.Helper()
	var output bytes.Buffer
	server := &mcpServer{version: "test", invoke: recorded.invoke, output: &output,
		running: map[string]context.CancelFunc{}, cancelled: map[string]bool{}, leftOut: leftOut}
	if err := server.serve(strings.NewReader(strings.Join(lines, "\n") + "\n")); err != nil {
		t.Fatal(err)
	}
	responses := map[string]mcpMessage{}
	for _, line := range strings.Split(strings.TrimSpace(output.String()), "\n") {
		var message mcpMessage
		if err := json.Unmarshal([]byte(line), &message); err != nil {
			t.Fatalf("invalid response %q: %v", line, err)
		}
		responses[string(message.ID)] = message
	}
	return responses
}

func TestMCPServerAnswersTheHandshakeAndListsItsTools(t *testing.T) {
	responses := exchange(t, &recordedInvocations{},
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/list"}`,
		`not json`,
	)
	if len(responses) != 4 {
		t.Fatalf("responses = %+v", responses)
	}
	initialized := responses["1"].Result.(map[string]any)
	if initialized["protocolVersion"] != "2025-03-26" {
		t.Fatalf("initialize = %+v", initialized)
	}
	tools := responses["2"].Result.(map[string]any)["tools"].([]any)
	if len(tools) != len(mcpTools) {
		t.Fatalf("listed %d tools", len(tools))
	}
	if responses["3"].Error == nil || responses["3"].Error.Code != jsonRPCMethodNotFound {
		t.Fatalf("unknown method = %+v", responses["3"])
	}
	if responses["null"].Error == nil || responses["null"].Error.Code != jsonRPCParseError {
		t.Fatalf("invalid JSON = %+v", responses["null"])
	}
}

func TestMCPToolCallsRunTheCommandsAndReportFailuresAsToolErrors(t *testing.T) {
	recorded := &recordedInvocations{}
	responses := exchange(t, recorded,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ssh_list_connections"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"ssh_run","arguments":{"connection":"prod","command":"ls -la","reason":"look","timeout_seconds":30}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ssh_reboot"}}`,
	)
	listed := responses["1"].Result.(map[string]any)
	if listed["isError"] != false || !strings.Contains(listed["content"].([]any)[0].(map[string]any)["text"].(string), `"prod"`) {
		t.Fatalf("list = %+v", listed)
	}
	denied := responses["2"].Result.(map[string]any)
	if denied["isError"] != true {
		t.Fatalf("run = %+v", denied)
	}
	if responses["3"].Error == nil {
		t.Fatalf("unknown tool = %+v", responses["3"])
	}
	expected := []string{"ssh", "run", "prod", "--reason", "look", "--timeout", "30s", "--", "ls -la"}
	if !slices.ContainsFunc(recorded.arguments, func(arguments []string) bool { return slices.Equal(arguments, expected) }) {
		t.Fatalf("invocations = %q", recorded.arguments)
	}
}

func TestEveryToolTurnsIntoACommandTheCommandLineKnows(t *testing.T) {
	for _, tool := range mcpTools {
		arguments, err := commandForTool(tool.Name, json.RawMessage(`{"connection":"prod","command":"true","remote_port":80,"local_path":"a","remote_path":"b","tunnel_id":"t"}`))
		if err != nil {
			t.Fatalf("%s: %v", tool.Name, err)
		}
		if !slices.ContainsFunc(definitions, func(candidate definition) bool {
			return candidate.group == arguments[0] && candidate.action == arguments[1]
		}) {
			t.Errorf("%s runs the unknown command %q", tool.Name, arguments[:2])
		}
	}
}

func TestOptionalToolArgumentsAreLeftOutOfTheCommand(t *testing.T) {
	cases := map[string][]string{
		`{"name":"pull_request_status","arguments":{}}`:                                   {"review", "show"},
		`{"name":"pull_request_status","arguments":{"task":"login"}}`:                     {"review", "show", "login"},
		`{"name":"app_run","arguments":{"command":"npm start"}}`:                          {"app", "run", "--", "npm start"},
		`{"name":"task_create","arguments":{"title":"T","prompt":"P"}}`:                   {"task", "create", "--title", "T", "--prompt", "P"},
		`{"name":"task_create","arguments":{"title":"T","prompt":"P","model":"sonnet"}}`:  {"task", "create", "--title", "T", "--prompt", "P", "--model", "sonnet"},
		`{"name":"task_read","arguments":{"task":"login"}}`:                               {"task", "read", "login"},
		`{"name":"task_send","arguments":{"task":"login","message":"hi","terminal":"t"}}`: {"task", "send", "login", "--message", "hi", "--terminal", "t"},
	}
	for raw, expected := range cases {
		var call struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		_ = json.Unmarshal([]byte(raw), &call)
		arguments, err := commandForTool(call.Name, call.Arguments)
		if err != nil || !slices.Equal(arguments, expected) {
			t.Errorf("%s = %q, %v", raw, arguments, err)
		}
	}
}

func TestToolsTheUserTurnedOffAreNeitherListedNorRun(t *testing.T) {
	recorded := &recordedInvocations{}
	responses := exchangeLeavingOut(t, recorded, []string{"app_run"},
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"app_run"}}`,
	)
	listed := responses["1"].Result.(map[string]any)["tools"].([]any)
	if len(listed) != len(mcpTools)-1 || slices.ContainsFunc(listed, func(tool any) bool { return tool.(map[string]any)["name"] == "app_run" }) {
		t.Fatalf("listed = %v", listed)
	}
	if responses["2"].Error == nil || len(recorded.arguments) != 0 {
		t.Fatalf("call = %+v, invocations = %q", responses["2"], recorded.arguments)
	}
}
