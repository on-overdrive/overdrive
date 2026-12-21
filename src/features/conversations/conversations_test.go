package conversations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const claudeTranscript = `{"type":"summary","summary":"Login fix"}
{"type":"user","uuid":"u1","timestamp":"2026-12-08T10:00:00Z","message":{"role":"user","content":"Fix the login redirect"}}
{"type":"assistant","uuid":"a1","timestamp":"2026-12-08T10:00:01Z","message":{"id":"m1","role":"assistant","content":[{"type":"thinking","thinking":"Look at the router."}]}}
{"type":"assistant","uuid":"a2","timestamp":"2026-12-08T10:00:02Z","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"grep -rn login src\nwc -l"}}]}}
{"type":"user","uuid":"u2","timestamp":"2026-12-08T10:00:03Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"src/router.ts:12: login"}]}}
{"type":"assistant","uuid":"a3","timestamp":"2026-12-08T10:00:04Z","message":{"id":"m2","role":"assistant","content":[{"type":"tool_use","id":"t2","name":"Edit","input":{"file_path":"src/router.ts","old_string":"loop()","new_string":"redirect()"}}]}}
{"type":"user","uuid":"u3","timestamp":"2026-12-08T10:00:05Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","content":[{"type":"text","text":"denied"}],"is_error":true}]}}
{"type":"assistant","uuid":"sub","isSidechain":true,"message":{"role":"assistant","content":[{"type":"text","text":"subagent noise"}]}}
{"type":"user","uuid":"meta","isMeta":true,"message":{"role":"user","content":"<local-command-caveat>hidden</local-command-caveat>"}}
{"type":"assistant","uuid":"a4","timestamp":"2026-12-08T10:00:06Z","message":{"id":"m3","role":"assistant","content":[{"type":"text","text":"Fixed the redirect."}]}}
{"type":"user","uuid":"u4","timestamp":"2026-12-08T10:01:00Z","message":{"role":"user","content":"<command-name>/model</command-name>\n<command-message>model</command-message>\n<command-args>opus</command-args>"}}
{"type":"user","uuid":"u5","timestamp":"2026-12-08T10:01:01Z","message":{"role":"user","content":"<local-command-stdout>Set model</local-command-stdout>"}}
{"type":"assistant","uuid":"a5","timestamp":"2026-12-08T10:01:30Z","message":{"id":"m4","role":"assistant","content":[{"type":"tool_use","id":"t3","name":"Task","input":{"description":"Map the router","subagent_type":"Explore","prompt":"Find every redirect.","model":"haiku"}}]}}
{"type":"user","uuid":"u6","timestamp":"2026-12-08T10:02:00Z","message":{"role":"user","content":[{"type":"text","text":"[Request interrupted by user]"}]}}
not json
`

func TestReadClaudeCodeShowsShellModeCommands(t *testing.T) {
	transcript := `{"type":"user","uuid":"u1","timestamp":"2026-12-16T11:34:48Z","message":{"role":"user","content":"<bash-input>echo probe-ok</bash-input>"}}
{"type":"user","uuid":"u2","timestamp":"2026-12-16T11:34:49Z","message":{"role":"user","content":"<bash-stdout>probe-ok</bash-stdout><bash-stderr></bash-stderr>"}}
`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].Role != RoleUser || messages[0].Parts[0].Text != "!echo probe-ok" {
		t.Fatalf("messages = %+v", messages)
	}
	tool := messages[1].Parts[0].Tool
	if messages[1].Role != RoleAssistant || tool == nil || tool.Name != "Bash" || tool.Summary != "echo probe-ok" || tool.Output != "probe-ok" || !tool.Done || tool.Failed {
		t.Fatalf("output = %+v", messages[1])
	}
}

func TestReadClaudeCode(t *testing.T) {
	messages, err := readClaudeCode(strings.NewReader(claudeTranscript))
	if err != nil {
		t.Fatal(err)
	}
	roles := []string{}
	for _, message := range messages {
		roles = append(roles, message.Role)
	}
	if strings.Join(roles, ",") != "user,assistant,notice,assistant,notice" {
		t.Fatalf("roles = %v", roles)
	}
	if messages[0].Parts[0].Text != "Fix the login redirect" {
		t.Fatalf("user message = %+v", messages[0])
	}
	parts := messages[1].Parts
	if len(parts) != 4 || parts[0].Kind != PartThinking || parts[3].Text != "Fixed the redirect." {
		t.Fatalf("agent parts = %+v", parts)
	}
	bash, edit := parts[1].Tool, parts[2].Tool
	if bash.Summary != "grep -rn login src" || !bash.Done || bash.Failed || bash.Output != "src/router.ts:12: login" {
		t.Fatalf("bash = %+v", bash)
	}
	if edit.Summary != "src/router.ts" || edit.Diff != "-loop()\n+redirect()" || !edit.Failed || edit.Output != "denied" {
		t.Fatalf("edit = %+v", edit)
	}
	if messages[2].Parts[0].Text != "/model opus" || messages[4].Parts[0].Text != "Interrupted" {
		t.Fatalf("notices = %+v %+v", messages[2], messages[4])
	}
	task := messages[3].Parts[0].Tool
	if task.Summary != "Map the router" || task.Done || task.Subagent == nil ||
		*task.Subagent != (Subagent{Type: "Explore", Description: "Map the router", Prompt: "Find every redirect.", Model: "haiku"}) {
		t.Fatalf("subagent call = %+v", task)
	}
}

const codexTranscript = `{"timestamp":"t0","type":"session_meta","payload":{"id":"s1","cwd":"/work"}}
{"timestamp":"t1","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"<environment_context>cwd</environment_context>"}]}}
{"timestamp":"t2","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"List the files"}]}}
{"timestamp":"t2","type":"event_msg","payload":{"type":"user_message","message":"List the files"}}
{"timestamp":"t3","type":"response_item","payload":{"type":"reasoning","summary":[{"type":"summary_text","text":"Run ls."}]}}
{"timestamp":"t4","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"bash\",\"-lc\",\"ls -la\"]}","call_id":"c1"}}
{"timestamp":"t5","type":"response_item","payload":{"type":"function_call_output","call_id":"c1","output":"{\"output\":\"README.md\",\"metadata\":{\"exit_code\":1}}"}}
{"timestamp":"t6","type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","input":"*** Begin Patch\n*** Update File: a.go\n-x\n+y\n*** End Patch","call_id":"c2"}}
{"timestamp":"t7","type":"response_item","payload":{"type":"custom_tool_call_output","call_id":"c2","output":"Success"}}
{"timestamp":"t8","type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Done."}]}}
`

func TestReadCodex(t *testing.T) {
	messages, err := readCodex(strings.NewReader(codexTranscript))
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].Role != RoleUser || messages[0].Parts[0].Text != "List the files" {
		t.Fatalf("messages = %+v", messages)
	}
	parts := messages[1].Parts
	if len(parts) != 4 || parts[0].Kind != PartThinking || parts[3].Text != "Done." {
		t.Fatalf("agent parts = %+v", parts)
	}
	shell, patch := parts[1].Tool, parts[2].Tool
	if shell.Summary != "ls -la" || shell.Output != "README.md" || !shell.Failed {
		t.Fatalf("shell = %+v", shell)
	}
	if patch.Summary != "a.go" || !strings.Contains(patch.Diff, "+y") || patch.Output != "Success" || patch.Failed {
		t.Fatalf("patch = %+v", patch)
	}
}

func TestClipKeepsWholeCharacters(t *testing.T) {
	text := strings.Repeat("é", maximumFieldLength)
	clipped := clip(text)
	if !strings.HasSuffix(clipped, "\n…") || !strings.HasPrefix(clipped, "é") || len(clipped) > maximumFieldLength+len("\n…") {
		t.Fatalf("clip kept %d bytes", len(clipped))
	}
}

type fakeSessions map[string]domain.AgentSession

func (sessions fakeSessions) LatestSession(_ string, terminalID string) (domain.AgentSession, bool, error) {
	session, found := sessions[terminalID]
	return session, found, nil
}

type fakeTranscripts map[string]string

func (transcripts fakeTranscripts) Transcript(_ string, sessionIdentifier string) string {
	return transcripts[sessionIdentifier]
}

type recordingTerminal struct{ writes []string }

func (terminal *recordingTerminal) Write(_ string, data string) error {
	terminal.writes = append(terminal.writes, data)
	return nil
}

func (terminal *recordingTerminal) Output(string) ([]byte, int64, error) {
	return nil, 0, nil
}

func TestConversationFollowsTheTranscript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s1.jsonl")
	if err := os.WriteFile(path, []byte(claudeTranscript), 0o644); err != nil {
		t.Fatal(err)
	}
	terminalID := domain.AgentTerminalID("task")
	service := NewService(
		fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}},
		fakeTranscripts{"s1": path},
		&recordingTerminal{},
		fakeWorktrees{},
		nil,
	)

	conversation, err := service.Conversation("task", terminalID, "")
	if err != nil || !conversation.Supported || !conversation.Changed || len(conversation.Messages) != 5 {
		t.Fatalf("conversation = %+v, %v", conversation, err)
	}
	again, err := service.Conversation("task", terminalID, conversation.Revision)
	if err != nil || again.Changed || again.Messages != nil {
		t.Fatalf("an unchanged transcript was sent again: %+v, %v", again, err)
	}
	if _, err := service.Conversation("task", "task:shell-1", ""); err == nil {
		t.Fatal("a shell terminal was read as an agent")
	}
}

func TestConversationOfAnUnsupportedAgent(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	service := NewService(fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "opencode"}}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	conversation, err := service.Conversation("task", terminalID, "")
	if err != nil || conversation.Supported {
		t.Fatalf("conversation = %+v, %v", conversation, err)
	}
}

func TestSendTypesThenSubmits(t *testing.T) {
	cases := map[string]struct {
		text string
		want []string
	}{
		"a message is pasted":      {text: " fix /tmp/shot.png ", want: []string{"\x1b[200~fix /tmp/shot.png\x1b[201~", "\r"}},
		"several lines are pasted": {text: "first\r\nsecond", want: []string{"\x1b[200~first\nsecond\x1b[201~", "\r"}},
		"a command is typed":       {text: "/model opus", want: []string{"/model opus", "\r"}},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			terminal := &recordingTerminal{}
			service := NewService(fakeSessions{}, fakeTranscripts{}, terminal, fakeWorktrees{}, nil)
			if err := service.Send("task", domain.AgentTerminalID("task"), testCase.text); err != nil {
				t.Fatal(err)
			}
			if strings.Join(terminal.writes, "|") != strings.Join(testCase.want, "|") {
				t.Fatalf("writes = %q, want %q", terminal.writes, testCase.want)
			}
		})
	}
	service := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	if service.Send("task", domain.AgentTerminalID("task"), "   ") == nil {
		t.Fatal("an empty message was sent")
	}
}

func TestSendNowHasTheAgentTakeItsQueue(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	claude := fakeSessions{terminalID: {ProviderIdentifier: "claude-code"}}
	cases := map[string]struct {
		sessions fakeSessions
		text     string
		want     []string
	}{
		"the waiting messages alone": {sessions: claude, want: []string{"\x18\x13"}},
		"a message behind them":      {sessions: claude, text: "stop there", want: []string{"\x1b[200~stop there\x1b[201~", "\r", "\x18\x13"}},
		"another agent":              {sessions: fakeSessions{terminalID: {ProviderIdentifier: "codex"}}, text: "stop there"},
		"no session yet":             {sessions: fakeSessions{}, text: "stop there"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			terminal := &recordingTerminal{}
			service := NewService(testCase.sessions, fakeTranscripts{}, terminal, fakeWorktrees{}, nil)
			err := service.SendNow("task", terminalID, testCase.text)
			if (err != nil) != (testCase.want == nil) {
				t.Fatalf("error = %v", err)
			}
			if strings.Join(terminal.writes, "|") != strings.Join(testCase.want, "|") {
				t.Fatalf("writes = %q, want %q", terminal.writes, testCase.want)
			}
		})
	}
}

func TestReadClaudeCodeMarksCompactionsAndLeavesOutTheirSummaries(t *testing.T) {
	transcript := `{"type":"user","uuid":"u1","timestamp":"2026-12-08T10:00:00Z","message":{"role":"user","content":"Fix the login redirect"}}
{"type":"system","subtype":"compact_boundary","uuid":"c1","content":"Conversation compacted","timestamp":"2026-12-08T10:05:00Z"}
{"type":"user","uuid":"c2","timestamp":"2026-12-08T10:05:00Z","isCompactSummary":true,"isVisibleInTranscriptOnly":true,"message":{"role":"user","content":"This session is being continued from a previous conversation that ran out of context."}}
{"type":"assistant","uuid":"a1","timestamp":"2026-12-08T10:05:10Z","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"Carrying on."}]}}
`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 3 || messages[0].Parts[0].Text != "Fix the login redirect" ||
		messages[1].Role != RoleNotice || messages[1].Parts[0].Text != CompactedNotice || messages[2].Parts[0].Text != "Carrying on." {
		t.Fatalf("messages = %+v", messages)
	}
}

func TestClaudeCodeImagesAreReferencedThenRead(t *testing.T) {
	transcript := `{"type":"user","uuid":"u9","timestamp":"2026-12-08T10:00:00Z","message":{"role":"user","content":[{"type":"text","text":"Look at [Image #1]"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"iVBORw0K"}}]}}
`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil || len(messages) != 1 || len(messages[0].Parts) != 2 {
		t.Fatalf("messages = %+v, %v", messages, err)
	}
	image := messages[0].Parts[1]
	if image.Kind != PartImage || image.Image != "u9/1" {
		t.Fatalf("image part = %+v", image)
	}

	path := filepath.Join(t.TempDir(), "s1.jsonl")
	if err := os.WriteFile(path, []byte(claudeTranscript+transcript), 0o644); err != nil {
		t.Fatal(err)
	}
	terminalID := domain.AgentTerminalID("task")
	service := NewService(
		fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}},
		fakeTranscripts{"s1": path},
		&recordingTerminal{},
		fakeWorktrees{},
		nil,
	)
	data, err := service.Image("task", terminalID, image.Image)
	if err != nil || data != "data:image/png;base64,iVBORw0K" {
		t.Fatalf("image = %q, %v", data, err)
	}
	for _, reference := range []string{"u9/0", "u9/7", "missing/1", "nonsense"} {
		if _, err := service.Image("task", terminalID, reference); !failures.Is(err, failures.KindNotFound) {
			t.Fatalf("image %q: %v", reference, err)
		}
	}
}

func TestClaudeCodeShowsQueuedMessages(t *testing.T) {
	transcript := `{"type":"user","uuid":"u1","timestamp":"2026-12-08T10:00:00Z","message":{"role":"user","content":"Build the page"}}
{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-08T10:00:05Z","content":"Use the blue theme"}
{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-08T10:00:06Z","content":"Then add tests"}
{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-08T10:00:07Z","content":"And a changelog"}
{"type":"queue-operation","operation":"remove","timestamp":"2026-12-08T10:00:09Z","content":"Use the blue theme","reason":"absorbed_mid_turn"}
{"type":"attachment","uuid":"a1","timestamp":"2026-12-08T10:00:09Z","attachment":{"type":"queued_command","prompt":"Use the blue theme","commandMode":"prompt"}}
{"type":"assistant","uuid":"a2","timestamp":"2026-12-08T10:00:10Z","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"Switching to blue."}]}}
{"type":"queue-operation","operation":"dequeue","timestamp":"2026-12-08T10:00:20Z"}
{"type":"user","uuid":"u2","timestamp":"2026-12-08T10:00:20Z","message":{"role":"user","content":"Then add tests"}}
`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	summary := []string{}
	for _, message := range messages {
		summary = append(summary, message.Role+":"+message.Parts[0].Text)
	}
	want := "user:Build the page|user:Use the blue theme|assistant:Switching to blue.|user:Then add tests|queued:And a changelog"
	if strings.Join(summary, "|") != want {
		t.Fatalf("messages = %q", summary)
	}
}

func TestReadClaudeCodeShowsTaskNotificationsAsNotices(t *testing.T) {
	transcript := `{"type":"queue-operation","operation":"enqueue","content":"<task-notification>\n<task-id>b1</task-id>\n</task-notification>"}
{"type":"queue-operation","operation":"enqueue","content":"and then deploy"}
{"type":"queue-operation","operation":"remove","content":"<task-notification>\n<task-id>b1</task-id>\n</task-notification>"}
{"type":"user","uuid":"n1","timestamp":"t2","message":{"role":"user","content":"<task-notification>\n<task-id>b1</task-id>\n<status>completed</status>\n<summary>Background command \"Wait\" completed (exit code 0)</summary>\n</task-notification>"}}
`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].Role != RoleNotice || messages[0].Parts[0].Text != `Background command "Wait" completed (exit code 0)` ||
		messages[1].Role != RoleQueued || messages[1].Parts[0].Text != "and then deploy" {
		t.Fatalf("messages = %+v", messages)
	}
}

func TestTakeBackQueuedMovesTheQueueToThePromptAndErasesIt(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	claude := fakeSessions{terminalID: {ProviderIdentifier: "claude-code"}}

	terminal := &recordingTerminal{}
	service := NewService(claude, fakeTranscripts{}, terminal, fakeWorktrees{}, nil)
	if err := service.TakeBackQueued("task", terminalID, "été\nok"); err != nil {
		t.Fatal(err)
	}
	if len(terminal.writes) != 2 || terminal.writes[0] != "\x1b[A" || terminal.writes[1] != strings.Repeat("\x7f", 6+2+8) {
		t.Fatalf("writes = %q", terminal.writes)
	}

	other := NewService(fakeSessions{terminalID: {ProviderIdentifier: "codex"}}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	if other.TakeBackQueued("task", terminalID, "été") == nil {
		t.Fatal("another agent gave back its queue")
	}
}

func TestReadClaudeCodeTellsTheModelACommandSwitchedTo(t *testing.T) {
	transcript := `{"type":"user","uuid":"u1","timestamp":"2026-12-20T13:38:22Z","message":{"role":"user","content":"<command-name>/model</command-name>\n<command-message>model</command-message>\n<command-args>haiku</command-args>"}}
{"type":"user","uuid":"u2","timestamp":"2026-12-20T13:38:22Z","message":{"role":"user","content":"<local-command-stdout>Set model to ` + "`Haiku 5.5`" + ` and saved as your default for new sessions</local-command-stdout>"}}
`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[1].Role != RoleNotice || messages[1].Parts[0].Model != "Haiku 5.5" || messages[1].Parts[0].ModelID != "haiku" {
		t.Fatalf("messages = %+v", messages)
	}
}

func TestReadClaudeCodeNamesAModelChosenInTheMenuOfModel(t *testing.T) {
	transcript := `{"type":"user","uuid":"u1","timestamp":"2026-12-20T13:38:22Z","message":{"role":"user","content":"<command-name>/model</command-name>\n<command-message>model</command-message>\n<command-args></command-args>"}}
{"type":"user","uuid":"u2","timestamp":"2026-12-20T13:38:22Z","message":{"role":"user","content":"<local-command-stdout>Set model to ` + "`Sonnet 5.5`" + `</local-command-stdout>"}}
`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	if got := messages[len(messages)-1].Parts[0].ModelID; got != "claude-sonnet-5-5" {
		t.Fatalf("model = %q", got)
	}
}
