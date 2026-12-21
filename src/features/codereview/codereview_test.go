package codereview

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

var reviewedChanges = []domain.FileChange{
	{Path: "src/a.go", Status: domain.FileChangeStatusModified},
	{Path: "go.sum", Status: domain.FileChangeStatusModified},
}

func TestParseTriage(t *testing.T) {
	tests := []struct {
		name     string
		reply    string
		expected Triage
	}{
		{
			name:  "fenced answer",
			reply: "Here is the review:\n```json\n{\"summary\": \" Adds retries. \", \"files\": [{\"path\": \"src/a.go\", \"importance\": \"critical\", \"reason\": \"retry loop\"}], \"findings\": [{\"path\": \"src/a.go\", \"line\": 12, \"severity\": \"bug\", \"title\": \"Never stops\", \"detail\": \"No limit.\"}]}\n```",
			expected: Triage{
				Summary:  "Adds retries.",
				Files:    []FileAssessment{{Path: "src/a.go", Importance: ImportanceCritical, Reason: "retry loop"}},
				Findings: []Finding{{Path: "src/a.go", Line: 12, Severity: SeverityBug, Title: "Never stops", Detail: "No limit."}},
			},
		},
		{
			name:  "unknown values become neutral",
			reply: `{"summary": "", "files": [{"path": "go.sum", "importance": "boring"}], "findings": [{"path": "go.sum", "line": -4, "severity": "nit", "title": "Pinned"}]}`,
			expected: Triage{
				Files:    []FileAssessment{{Path: "go.sum", Importance: ImportanceMedium}},
				Findings: []Finding{{Path: "go.sum", Severity: SeverityQuestion, Title: "Pinned"}},
			},
		},
		{
			name:  "files outside the changes and untitled findings are dropped",
			reply: `{"files": [{"path": "other.go", "importance": "high"}], "findings": [{"path": "other.go", "line": 1, "title": "Elsewhere"}, {"path": "src/a.go", "line": 2, "title": " "}]}`,
			expected: Triage{
				Files:    []FileAssessment{},
				Findings: []Finding{},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			triage, err := parseTriage(test.reply, reviewedChanges)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(triage, test.expected) {
				t.Fatalf("triage = %+v, want %+v", triage, test.expected)
			}
		})
	}
}

func TestParseTriageRefusesAReplyWithoutJSON(t *testing.T) {
	for _, reply := range []string{"I cannot review this.", "{not json}"} {
		if _, err := parseTriage(reply, reviewedChanges); err == nil {
			t.Fatalf("parsed %q", reply)
		}
	}
}

func TestWriteDiffListsTheFilesBeyondTheBudget(t *testing.T) {
	small := domain.FileChange{Path: "small.go", Status: domain.FileChangeStatusModified, Hunks: []domain.Hunk{{
		OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1,
		Lines: []domain.DiffLine{
			{Kind: domain.DiffLineKindDeletion, Content: "old"},
			{Kind: domain.DiffLineKindAddition, Content: "new"},
		},
	}}}
	huge := domain.FileChange{Path: "huge.json", Status: domain.FileChangeStatusAdded, Additions: 1, Hunks: []domain.Hunk{{
		NewStart: 1, NewLines: 1,
		Lines: []domain.DiffLine{{Kind: domain.DiffLineKindAddition, Content: strings.Repeat("x", maximumDiffLength)}},
	}}}
	image := domain.FileChange{Path: "logo.png", Status: domain.FileChangeStatusAdded, Binary: true}

	diff := writeDiff([]domain.FileChange{small, huge, image})

	expected := "diff --git a/small.go b/small.go (modified)\n@@ -1,1 +1,1 @@\n-old\n+new\n" +
		"\nFiles whose diff is left out, read them if they matter:\n- huge.json (added, +1 -0)\n- logo.png (added, +0 -0)\n"
	if diff != expected {
		t.Fatalf("diff = %q", diff)
	}
}

func TestBuildTriagePromptAsksForTheLanguageOfTheInterface(t *testing.T) {
	if prompt := buildTriagePrompt(reviewedChanges, "fr"); !strings.Contains(prompt, "ISO 639-1 code is fr") {
		t.Fatal("the prompt does not name the language")
	}
	if prompt := buildTriagePrompt(reviewedChanges, ""); strings.Contains(prompt, "ISO 639-1") {
		t.Fatal("the prompt names a language it was not given")
	}
}

func TestSaveFile(t *testing.T) {
	tests := []struct {
		name     string
		existing string
		content  string
		expected string
	}{
		{"keeps Unix line endings", "a\nb\n", "a\nc\n", "a\nc\n"},
		{"keeps Windows line endings", "a\r\nb\r\n", "a\nc\n", "a\r\nc\r\n"},
		{"creates a missing file", "", "fresh\n", "fresh\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			worktree := t.TempDir()
			path := filepath.Join(worktree, "folder", "file.txt")
			if test.existing != "" {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(test.existing), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := SaveFile(worktree, "folder/file.txt", test.content, test.existing); err != nil {
				t.Fatal(err)
			}
			saved, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(saved) != test.expected {
				t.Fatalf("saved %q, want %q", saved, test.expected)
			}
		})
	}
}

func TestSaveFileRefusesPathsOutsideTheWorktree(t *testing.T) {
	worktree := t.TempDir()
	for _, path := range []string{"../escape.txt", "folder/../../escape.txt", filepath.Join(worktree, "absolute.txt")} {
		if err := SaveFile(worktree, path, "text", ""); err == nil {
			t.Fatalf("saved %s", path)
		}
	}
}

func TestSaveFileRefusesToWriteThroughALinkLeavingTheWorktree(t *testing.T) {
	worktree := t.TempDir()
	elsewhere := t.TempDir()
	if err := os.Symlink(elsewhere, filepath.Join(worktree, "link")); err != nil {
		t.Skip("symbolic links unavailable")
	}
	if err := SaveFile(worktree, "link/escape.txt", "text", ""); err == nil {
		t.Fatal("saved through a link leaving the worktree")
	}
	if _, err := os.Stat(filepath.Join(elsewhere, "escape.txt")); !os.IsNotExist(err) {
		t.Fatal("a file was written outside the worktree")
	}
}

func TestSaveFileRefusesAFileChangedSinceTheReviewLoadedIt(t *testing.T) {
	tests := []struct {
		name     string
		existing string
		loaded   string
	}{
		{"edited by an agent", "agent edit\n", "loaded\n"},
		{"deleted", "", "loaded\n"},
		{"created", "agent file\n", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			worktree := t.TempDir()
			path := filepath.Join(worktree, "file.txt")
			if test.existing != "" {
				if err := os.WriteFile(path, []byte(test.existing), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			err := SaveFile(worktree, "file.txt", "review edit\n", test.loaded)
			if !failures.Is(err, failures.KindConflict) {
				t.Fatalf("error = %v, want a conflict", err)
			}
			saved, _ := os.ReadFile(path)
			if string(saved) != test.existing {
				t.Fatalf("the file holds %q, want it untouched", saved)
			}
		})
	}
}

type fixedChanges []domain.FileChange

func (changes fixedChanges) AgainstBase(string, string) ([]domain.FileChange, error) {
	return changes, nil
}

type unusedAgents struct{ t *testing.T }

func (agents unusedAgents) Command(string) (oneshot.Command, error) {
	agents.t.Fatal("asked an agent with nothing to review")
	return oneshot.Command{}, nil
}

func TestTriageWithoutChangesAsksNoAgent(t *testing.T) {
	service := NewService(unusedAgents{t: t}, fixedChanges{})
	if _, err := service.Triage(context.Background(), TriageRequest{WorktreePath: t.TempDir()}); err == nil {
		t.Fatal("triaged an empty change")
	}
}
