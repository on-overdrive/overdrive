package agents

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		first, second string
		want          int
	}{
		{"2.1.348", "2.1.347", 1},
		{"2.1.347", "2.1.348", -1},
		{"2.1.348", "2.1.348", 0},
		{"2.10.0", "2.9.9", 1},
		{"3.0.0", "2.99.99", 1},
	}
	for _, test := range tests {
		got := compareVersions(test.first, test.second)
		if (got > 0) != (test.want > 0) || (got < 0) != (test.want < 0) {
			t.Errorf("compareVersions(%s, %s) = %d, want the sign of %d", test.first, test.second, got, test.want)
		}
	}
}

func TestLatestChangelogVersion(t *testing.T) {
	tests := []struct {
		name, changelog, want string
	}{
		{"first title", "# Changelog\n\n## 2.1.347\n\n- fix\n\n## 2.1.346\n", "2.1.347"},
		{"bracketed title", "## [0.9.2] - 2026-12-01\n", "0.9.2"},
		{"no title", "# Changelog\n", ""},
	}
	for _, test := range tests {
		if got := latestChangelogVersion(test.changelog); got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}

func TestCodexLatestReadsTheVersionCodexNoted(t *testing.T) {
	home := t.TempDir()
	if codexLatest(home) != "" {
		t.Fatal("found a version without the file")
	}
	if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".codex", "version.json"), []byte(`{"latest_version":"0.80.1","last_checked_at":"2026-12-16T10:00:00Z"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := codexLatest(home); got != "0.80.1" {
		t.Fatalf("got %q, want 0.80.1", got)
	}
}

func TestCodexUpdatesThroughThePackageManagerThatInstalledIt(t *testing.T) {
	tests := []struct {
		executable string
		want       string
	}{
		{"/opt/homebrew/Cellar/codex/0.80.0/bin/codex", "brew"},
		{"/usr/local/lib/node_modules/@openai/codex/bin/codex.js", "npm"},
	}
	for _, test := range tests {
		if got := codexUpdateCommand(test.executable)[0]; got != test.want {
			t.Errorf("%s: updates with %s, want %s", test.executable, got, test.want)
		}
	}
}
