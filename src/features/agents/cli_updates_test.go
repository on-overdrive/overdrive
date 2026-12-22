package agents

import (
	"net/http"
	"net/http/httptest"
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

func TestClaudeCodeRemoteLatestFollowsTheChannelOfTheUser(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/-/package/@anthropic-ai/claude-code/dist-tags" {
			http.NotFound(writer, request)
			return
		}
		_, _ = writer.Write([]byte(`{"latest":"2.1.353","stable":"2.1.352"}`))
	}))
	defer server.Close()
	previous := registryAddress
	registryAddress = server.URL
	defer func() { registryAddress = previous }()

	directory := t.TempDir()
	if latest := claudeCodeRemoteLatest(directory); latest != "2.1.353" {
		t.Fatalf("latest = %q", latest)
	}
	if err := os.WriteFile(filepath.Join(directory, "settings.json"), []byte(`{"autoUpdatesChannel":"stable"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if latest := claudeCodeRemoteLatest(directory); latest != "2.1.352" {
		t.Fatalf("stable = %q", latest)
	}
}

func TestRegistryTagIsEmptyWhenTheRegistryFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	previous := registryAddress
	registryAddress = server.URL
	defer func() { registryAddress = previous }()

	if latest := registryTag(claudeCodePackage, "latest"); latest != "" {
		t.Fatalf("latest = %q", latest)
	}
}

func TestOpenCodeLatestIsItsLatestGitHubRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/repos/anomalyco/opencode/releases/latest" {
			http.NotFound(writer, request)
			return
		}
		_, _ = writer.Write([]byte(`{"tag_name":"v2.6.4"}`))
	}))
	defer server.Close()
	previous := githubAddress
	githubAddress = server.URL
	defer func() { githubAddress = previous }()

	if latest := cliUpdateSources["opencode"].remoteLatest(""); latest != "2.6.4" {
		t.Fatalf("latest = %q", latest)
	}
}

func TestClaudeCodeUpdatesWithTheDefaultAccount(t *testing.T) {
	service := &Service{}
	if environment := service.updateEnvironment(claudeCodeIdentifier); environment != nil {
		t.Fatalf("environment = %v", environment)
	}
	account := ""
	service.UseClaudeAccount(func() string { return account })
	if environment := service.updateEnvironment(claudeCodeIdentifier); environment != nil {
		t.Fatalf("environment of the home account = %v", environment)
	}
	account = "/Users/me/.claude-work"
	if environment := service.updateEnvironment(claudeCodeIdentifier); environment[claudeDirectoryVariable] != account {
		t.Fatalf("environment = %v", environment)
	}
	if environment := service.updateEnvironment("codex"); environment != nil {
		t.Fatalf("environment of Codex = %v", environment)
	}
}
