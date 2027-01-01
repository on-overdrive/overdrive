package usage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTranscriptCounterFollowsATranscriptAndCountsEachAnswerOnce(t *testing.T) {
	file := filepath.Join(t.TempDir(), "agent-a.jsonl")
	first := `{"type":"assistant","requestId":"r1","message":{"id":"m1","model":"claude-haiku-5-5","usage":{"input_tokens":10,"output_tokens":20,"cache_creation_input_tokens":300,"cache_read_input_tokens":4000}}}` + "\n"
	second := `{"type":"assistant","requestId":"r2","message":{"id":"m2","model":"claude-haiku-5-5","usage":{"input_tokens":1,"output_tokens":2,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}}` + "\n"
	counter := NewTranscriptCounter()
	if tokens := counter.TokensOf(file); tokens.Total != 0 {
		t.Fatalf("a missing transcript counts %d tokens", tokens.Total)
	}
	// Claude Code writes an answer on a line per block.
	for _, step := range []struct {
		content string
		total   int64
	}{{first + first, 4330}, {first + first + second, 4333}} {
		if err := os.WriteFile(file, []byte(step.content), 0o600); err != nil {
			t.Fatal(err)
		}
		if tokens := counter.TokensOf(file); tokens.Total != step.total {
			t.Errorf("total = %d, want %d", tokens.Total, step.total)
		}
	}
}
