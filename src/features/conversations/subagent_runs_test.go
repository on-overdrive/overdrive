package conversations

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// transcriptSizes counts a token for each byte of a transcript.
type transcriptSizes struct{}

func (transcriptSizes) TranscriptTokens(transcript string) SubagentTokens {
	content, _ := os.ReadFile(transcript)
	return SubagentTokens{Total: int64(len(content))}
}

func TestSubagentRunsTellTheModelTheEffortTheTokensAndWhoStillWorks(t *testing.T) {
	directory := t.TempDir()
	now := time.Now()
	write := func(name string, content string, at time.Time) {
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	subagent := func(identifier string, description string, transcript string, at time.Time) {
		write("agent-"+identifier+".meta.json", description, at)
		if transcript != "" {
			write("agent-"+identifier+".jsonl", transcript, at)
		}
	}
	answer := `{"type":"user","message":{"role":"user","content":"go"}}
{"type":"assistant","effort":"low","message":{"model":"claude-haiku-5-5"}}
`
	recently := now.Add(-time.Minute)
	subagent("a", `{"toolUseId":"done","model":"opus","finished":true}`, answer, recently)
	subagent("b", `{"toolUseId":"working","model":"opus"}`, answer, recently)
	subagent("c", `{"toolUseId":"starting","model":"claude-opus-5-5"}`, "", recently)
	subagent("d", `{"toolUseId":"earlier run","model":"claude-opus-5-5"}`, answer, now.Add(-12*time.Minute))
	subagent("e", `{"toolUseId":"half wri`, "", recently)

	service := NewService(nil, nil, nil, nil, nil)
	UseSubagentTokens(service, transcriptSizes{})
	used := SubagentTokens{Total: int64(len(answer))}
	want := []SubagentRun{
		{CallID: "done", SubagentID: "a", Model: "claude-haiku-5-5", Effort: "low", Tokens: used},
		{CallID: "working", SubagentID: "b", Model: "claude-haiku-5-5", Effort: "low", Running: true, Tokens: used},
		{CallID: "starting", SubagentID: "c", Model: "claude-opus-5-5", Running: true},
		{CallID: "earlier run", SubagentID: "d", Model: "claude-haiku-5-5", Effort: "low", Tokens: used},
	}
	if runs := service.subagentRunsIn(directory, now.Add(-10*time.Minute), now); !reflect.DeepEqual(runs, want) {
		t.Fatalf("runs = %+v, want %+v", runs, want)
	}
	for _, run := range service.subagentRunsIn(directory, now.Add(-time.Hour), now.Add(time.Hour)) {
		if run.Running {
			t.Errorf("%q still runs after an hour of silence", run.CallID)
		}
	}
}
