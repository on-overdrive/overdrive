package contexts

import (
	"strings"
	"testing"
)

func TestRenderHandoff(t *testing.T) {
	tests := []struct {
		name    string
		request HandoffRequest
		present string
		absent  string
	}{
		{"notes", HandoffRequest{Notes: "Finish the tests"}, "Finish the tests", "wait for the user"},
		{"without notes", HandoffRequest{}, "wait for the user", "## What to do next"},
		{"transcript", HandoffRequest{Transcript: "/session.jsonl"}, "`/session.jsonl`", "## What to do next"},
		{"without transcript", HandoffRequest{}, "git status", "## Previous conversation"},
		{"continuation", HandoffRequest{Continuation: true}, "new session", "another agent"},
		{"another worktree", HandoffRequest{PreviousWorktree: "/shop/cart", PreviousBranch: "feature/cart"}, "`/shop/cart`, on the branch `feature/cart`", "changes are in this folder"},
		{"another worktree without branch", HandoffRequest{PreviousWorktree: "/shop/cart"}, "`/shop/cart`. Its changes", "on the branch"},
		{"digest", HandoffRequest{Digest: "**User:** fix it", Transcript: "/session.jsonl"}, "**User:** fix it", "read its end first"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			content := RenderHandoff(test.request)
			if !strings.Contains(content, test.present) || strings.Contains(content, test.absent) {
				t.Fatalf("unexpected handoff:\n%s", content)
			}
		})
	}
}
