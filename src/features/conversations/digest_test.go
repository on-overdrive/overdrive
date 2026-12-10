package conversations

import (
	"strings"
	"testing"
)

func TestDigestKeepsTheWordsAndLeavesTheToolsOut(t *testing.T) {
	messages := []Message{
		{Role: RoleUser, Parts: []Part{{Kind: PartText, Text: "Fix the login"}}},
		{Role: RoleAssistant, Parts: []Part{
			{Kind: PartThinking, Text: "Let me think"},
			{Kind: PartTool, Tool: &ToolCall{Name: "Bash", Output: "a long log"}},
			{Kind: PartText, Text: "Fixed: the token expired."},
		}},
		{Role: RoleNotice, Parts: []Part{{Kind: PartText, Text: "Interrupted"}}},
	}

	digest, found := DigestOf(messages)

	if !found {
		t.Fatal("digest not found")
	}
	want := "**User:** Fix the login\n\n**Agent:** Fixed: the token expired."
	if digest != want {
		t.Fatalf("digest = %q, want %q", digest, want)
	}
}

func TestDigestKeepsTheEndOfALongConversation(t *testing.T) {
	var messages []Message
	for range 100 {
		messages = append(messages, Message{Role: RoleUser, Parts: []Part{{Kind: PartText, Text: strings.Repeat("old ", 1000)}}})
	}
	messages = append(messages, Message{Role: RoleAssistant, Parts: []Part{{Kind: PartText, Text: "The latest answer"}}})

	digest, _ := DigestOf(messages)

	if len(digest) > digestBudget+digestMessageLimit+100 || !strings.HasSuffix(digest, "The latest answer") {
		t.Fatalf("digest of %d characters ends with %q", len(digest), digest[max(0, len(digest)-40):])
	}
}
