package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadAnswersCountsTheSubagents(t *testing.T) {
	directory := t.TempDir()
	at := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	line := func(id string, at time.Time, stopReason string) string {
		return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"effort":"high","message":{"id":%q,"model":"claude-opus-5-5","stop_reason":%q,"usage":{"output_tokens":10}}}`, at.Format(time.RFC3339), id, stopReason)
	}
	writeTranscript(t, directory, "project", "session", line("main", at.Add(time.Minute), "end_turn"))
	subagents := filepath.Join(directory, "project", "session", "subagents")
	if err := os.MkdirAll(subagents, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subagents, "agent-1.jsonl"), []byte(line("sub", at, "tool_use")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	answers := (&transcriptLogs{}).readAnswers(directory, at.Add(-time.Hour))
	if len(answers) != 2 {
		t.Fatalf("answers = %+v, want those of the agent and its subagent", answers)
	}
	if first := answers[0]; !first.at.Equal(at) || !first.continues || first.effort != "high" || first.transcript == answers[1].transcript {
		t.Fatalf("first answer = %+v, want the one of the subagent", first)
	}
	if answers[1].continues {
		t.Fatal("a finished turn goes on")
	}
}
