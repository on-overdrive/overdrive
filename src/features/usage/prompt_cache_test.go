package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func assistantLine(at string, cwd string, oneHour int, fiveMinutes int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"cwd":%q,"message":{"usage":{"cache_creation":{"ephemeral_1h_input_tokens":%d,"ephemeral_5m_input_tokens":%d}}}}`, at, cwd, oneHour, fiveMinutes)
}

func writeTranscript(t *testing.T, projectsDirectory string, worktreePath string, name string, lines ...string) {
	t.Helper()
	folder := transcriptFolder(projectsDirectory, worktreePath)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, name), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTranscriptFolderNamesTheWorkingDirectoryLikeClaudeCode(t *testing.T) {
	got := transcriptFolder("/home/ada/.claude/projects", "/Users/ada/dev/my_app.v2")
	if want := "/home/ada/.claude/projects/-Users-ada-dev-my-app-v2"; got != want {
		t.Errorf("transcriptFolder = %q; want %q", got, want)
	}
}

func TestPromptCaches(t *testing.T) {
	const worktree = "/work/api"
	now, _ := time.Parse(time.RFC3339, "2026-11-28T10:10:00Z")
	cases := []struct {
		name     string
		lines    []string
		lifetime int
		warm     bool
	}{
		{
			name:     "a one hour cache written at the last request",
			lines:    []string{assistantLine("2026-11-28T10:00:00Z", worktree, 1200, 0)},
			lifetime: 60, warm: true,
		},
		{
			name:     "a five minute cache gone cold",
			lines:    []string{assistantLine("2026-11-28T10:00:00Z", worktree, 0, 1200)},
			lifetime: 5, warm: false,
		},
		{
			name: "a read-only request keeps the lifetime of the earlier write",
			lines: []string{
				assistantLine("2026-11-28T09:30:00Z", worktree, 800, 0),
				`{"type":"user","timestamp":"2026-11-28T10:00:00Z"}`,
				assistantLine("2026-11-28T10:05:00Z", worktree, 0, 0),
			},
			lifetime: 60, warm: true,
		},
		{
			name:  "an answer from another folder is ignored",
			lines: []string{assistantLine("2026-11-28T10:09:00Z", "/work/other", 1200, 0)},
			warm:  false,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			projectsDirectory := t.TempDir()
			writeTranscript(t, projectsDirectory, worktree, "session.jsonl", testCase.lines...)
			caches := promptCaches(projectsDirectory, []string{worktree, "/work/without-transcript"}, now)
			if !testCase.warm {
				if len(caches) != 0 {
					t.Errorf("caches = %+v; want none", caches)
				}
				return
			}
			if len(caches) != 1 || caches[0].LifetimeMinutes != testCase.lifetime || caches[0].WorktreePath != worktree {
				t.Fatalf("caches = %+v; want one of %d minutes", caches, testCase.lifetime)
			}
		})
	}
}

func TestPromptCacheTakesTheLatestSession(t *testing.T) {
	const worktree = "/work/api"
	projectsDirectory := t.TempDir()
	writeTranscript(t, projectsDirectory, worktree, "old.jsonl", assistantLine("2026-11-28T09:00:00Z", worktree, 1200, 0))
	writeTranscript(t, projectsDirectory, worktree, "new.jsonl", assistantLine("2026-11-28T10:00:00Z", worktree, 0, 1200))
	older := time.Now().Add(-time.Hour)
	_ = os.Chtimes(filepath.Join(transcriptFolder(projectsDirectory, worktree), "old.jsonl"), older, older)

	cache, found := latestPromptCache(projectsDirectory, worktree)
	if !found || cache.LastRequestAt.Format(time.RFC3339) != "2026-11-28T10:00:00Z" || cache.LifetimeMinutes != 5 {
		t.Errorf("cache = %+v, %v", cache, found)
	}
}
