package usage

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func workingLine(id string, at time.Time, folder string, content string, output int) string {
	return `{"type":"assistant","timestamp":"` + at.UTC().Format(time.RFC3339) + `","sessionId":"session-1","cwd":"` + folder + `","requestId":"req_` + id + `","message":{"id":"msg_` + id + `","model":"claude-opus-5-5","content":` + content + `,"usage":{"input_tokens":0,"output_tokens":` + strconv.Itoa(output) + `,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}}` + "\n"
}

func promptLine(at time.Time, content string) string {
	return `{"type":"user","timestamp":"` + at.UTC().Format(time.RFC3339) + `","sessionId":"session-1","message":{"role":"user","content":` + content + `}}` + "\n"
}

func shareOf(shares []DayShare, key string) DayShare {
	for _, share := range shares {
		if share.Key == key {
			return share
		}
	}
	return DayShare{}
}

func TestTokenHistoryBreaksTheTokensDownByProjectConversationAndTool(t *testing.T) {
	repository := t.TempDir()
	if err := os.Mkdir(filepath.Join(repository, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(repository, "frontend")
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	content := promptLine(at, `"Fix the build"`) +
		// One answer written on two lines, the second calling a tool.
		workingLine("a", at, folder, `[{"type":"thinking"}]`, 100) +
		workingLine("a", at, folder, `[{"type":"tool_use","id":"t1","name":"Bash"}]`, 100) +
		promptLine(at, `[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]`) +
		workingLine("b", at, folder, `[{"type":"tool_use","id":"t2","name":"Read"},{"type":"tool_use","id":"t3","name":"Grep"}]`, 31) +
		promptLine(at, `[{"type":"tool_result","tool_use_id":"t2","content":"file"},{"type":"tool_result","tool_use_id":"t3","content":"match"}]`) +
		workingLine("c", at, folder, `[{"type":"text","text":"Done"}]`, 51) +
		`{"type":"ai-title","aiTitle":"Fix the build","sessionId":"session-1"}` + "\n"
	directory := t.TempDir()
	writeDailyTranscript(t, directory, "session-1.jsonl", content)
	tracker := NewTracker(discardingPublisher{}, memorySettings{}, directory)

	history := tracker.RefreshTokenHistory()

	if project := shareOf(history.Projects, repository); project.Total != 182 || project.Day != "2026-12-01" {
		t.Fatalf("projects = %+v, want the repository with 182 tokens", history.Projects)
	}
	if conversation := shareOf(history.Conversations, "session-1"); conversation.Total != 182 {
		t.Fatalf("conversations = %+v", history.Conversations)
	}
	if label := history.Labels["session-1"]; label.Title != "Fix the build" || label.Project != repository {
		t.Fatalf("label = %+v", label)
	}
	expected := map[string][2]int64{UserMessagesKey: {100, 0}, "Bash": {31, 1}, "Read": {26, 1}, "Grep": {25, 1}}
	for tool, want := range expected {
		if share := shareOf(history.Tools, tool); share.Total != want[0] || share.Calls != want[1] {
			t.Fatalf("tool %q = %+v, want %v tokens in %v calls", tool, share, want[0], want[1])
		}
	}
}

func TestTokenHistoryReadsEveryTranscriptAgainForAHistoryWithoutBreakdown(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	directory := t.TempDir()
	writeDailyTranscript(t, directory, "session-1.jsonl", workingLine("a", at, "/nowhere", `[]`, 10))
	settings := memorySettings{dailySettingKey: `{"days":[],"readAt":"2026-12-10T09:00:00Z"}`}
	tracker := NewTracker(discardingPublisher{}, settings, directory)

	history := tracker.RefreshTokenHistory()

	if len(history.Conversations) != 1 || len(history.Days) != 1 {
		t.Fatalf("history = %+v, want the day read again", history)
	}
}

func TestRepositoryOf(t *testing.T) {
	root := t.TempDir()
	repository := filepath.Join(root, "app")
	linked := filepath.Join(root, "elsewhere", "task")
	for _, folder := range []string{filepath.Join(repository, ".git", "worktrees", "task"), linked} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: "+filepath.Join(repository, ".git", "worktrees", "task")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		folder string
		want   string
	}{
		{"the repository itself", repository, repository},
		{"a linked worktree", filepath.Join(linked, "src"), repository},
		{"a removed worktree of Overdrive", filepath.Join(root, "gone.worktrees", "task"), filepath.Join(root, "gone")},
		{"a removed worktree of Claude Code", filepath.Join(root, "gone", ".claude", "worktrees", "task"), filepath.Join(root, "gone")},
		{"a folder outside any repository", filepath.Join(root, "notes"), filepath.Join(root, "notes")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := repositoryOf(test.folder); got != test.want {
				t.Fatalf("repositoryOf(%q) = %q, want %q", test.folder, got, test.want)
			}
		})
	}
}
