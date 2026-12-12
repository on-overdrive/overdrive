package conversations

import (
	"strings"
	"testing"
)

func TestWithoutPasteMarks(t *testing.T) {
	cases := map[string]struct{ text, want string }{
		"typed only":          {"Fix the login", "Fix the login"},
		"pasted only":         {"\n\n<pasted_content id=\"8e5d\">\n$ ls\n\n$ pwd\n</pasted_content id=\"8e5d\">\n", "$ ls\n\n$ pwd"},
		"typed around":        {"Look: \n\n<pasted_content id=\"a\">\none\n</pasted_content id=\"a\">\nand fix it", "Look: \none\nand fix it"},
		"pasted twice":        {"<pasted_content id=\"a\">\none\n</pasted_content id=\"a\">\n\n<pasted_content id=\"b\">\ntwo\n</pasted_content id=\"b\">", "one\ntwo"},
		"a mark never closed": {"What is <pasted_content id=\"a\"> for?", "What is <pasted_content id=\"a\"> for?"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if got := withoutPasteMarks(testCase.text); got != testCase.want {
				t.Fatalf("text = %q, want %q", got, testCase.want)
			}
		})
	}
}

// The chat waits for the message it sent to show in the transcript: with the
// marks, it never recognized a pasted one and showed it twice.
func TestReadClaudeCodeShowsPastedMessagesAsSent(t *testing.T) {
	pasted := `\n\n<pasted_content id=\"8e5d\">\n$ ls\n</pasted_content id=\"8e5d\">\n`
	transcript := `{"type":"user","uuid":"u1","message":{"content":"` + pasted + `"}}
{"type":"queue-operation","operation":"enqueue","content":"` + pasted + `"}
{"type":"queue-operation","operation":"enqueue","content":"` + pasted + `"}
{"type":"queue-operation","operation":"remove","content":"` + pasted + `"}
{"type":"attachment","uuid":"a1","attachment":{"type":"queued_command","prompt":"` + pasted + `","commandMode":"prompt"}}`
	messages, err := readClaudeCode(strings.NewReader(transcript))
	if err != nil || len(messages) != 3 {
		t.Fatalf("messages = %+v, %v, want the sent, the absorbed and the queued one", messages, err)
	}
	for _, message := range messages {
		if message.Parts[0].Text != "$ ls" {
			t.Errorf("%s message = %q, want it as sent", message.Role, message.Parts[0].Text)
		}
	}
}
