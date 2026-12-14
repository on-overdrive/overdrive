package onboarding

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

func write(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// layout makes a repository with a linked worktree and a sub-folder, and a
// plain folder.
func layout(t *testing.T) (repository, worktree, subfolder, plain string) {
	root := t.TempDir()
	repository = filepath.Join(root, "api")
	worktree = filepath.Join(root, "api-feature")
	subfolder = filepath.Join(repository, "web")
	plain = filepath.Join(root, "notes")
	for _, directory := range []string{filepath.Join(repository, ".git", "worktrees", "feature"), worktree, subfolder, plain} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(worktree, ".git"), "gitdir: "+filepath.Join(repository, ".git", "worktrees", "feature")+"\n")
	return repository, worktree, subfolder, plain
}

func TestReadsTheSessionsOfClaudeCodeAndCodex(t *testing.T) {
	claude := t.TempDir()
	write(t, filepath.Join(claude, "-work-api", "1111.jsonl"),
		`{"type":"summary"}`+"\n"+`{"cwd":"/work/api","timestamp":"2026-11-02T10:00:00Z"}`+"\n")
	write(t, filepath.Join(claude, "-work-empty", "2222.jsonl"), `{"type":"summary"}`+"\n")
	codex := t.TempDir()
	write(t, filepath.Join(codex, "2026", "11", "03", "rollout-2026-11-03-abc.jsonl"),
		`{"type":"session_meta","payload":{"id":"abc","cwd":"/work/web","timestamp":"2026-11-03T09:00:00Z"}}`+"\n")
	write(t, filepath.Join(codex, "2026", "11", "03", "notes.txt"), "not a rollout")

	cases := []struct {
		name   string
		source Source
		want   FoundSession
	}{
		{"claude code", ClaudeCodeSessions(claude), FoundSession{ProviderIdentifier: ClaudeCode, Identifier: "1111", Directory: "/work/api", StartedAt: time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)}},
		{"codex", CodexSessions(codex), FoundSession{ProviderIdentifier: Codex, Identifier: "abc", Directory: "/work/web", StartedAt: time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sessions, err := testCase.source()
			if err != nil {
				t.Fatal(err)
			}
			if len(sessions) != 1 {
				t.Fatalf("sessions = %+v, want one", sessions)
			}
			got := sessions[0]
			got.UpdatedAt = time.Time{}
			if !got.StartedAt.Equal(testCase.want.StartedAt) {
				t.Fatalf("started at %v, want %v", got.StartedAt, testCase.want.StartedAt)
			}
			got.StartedAt = testCase.want.StartedAt
			if got != testCase.want {
				t.Fatalf("session = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestMissingFoldersHaveNoSessions(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	for _, source := range []Source{ClaudeCodeSessions(missing), CodexSessions(missing), OpenCodeSessions(filepath.Join(missing, "opencode.db"))} {
		if sessions, err := source(); err != nil || len(sessions) != 0 {
			t.Fatalf("sessions = %v, error = %v", sessions, err)
		}
	}
}

func TestGroupsTheSessionsByRepository(t *testing.T) {
	repository, worktree, subfolder, plain := layout(t)
	known := filepath.Join(filepath.Dir(repository), "known")
	if err := os.MkdirAll(known, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	sessions := []FoundSession{
		{ProviderIdentifier: ClaudeCode, Identifier: "a", Directory: repository, UpdatedAt: now.Add(-time.Hour)},
		{ProviderIdentifier: ClaudeCode, Identifier: "b", Directory: worktree, UpdatedAt: now.Add(-2 * time.Hour)},
		{ProviderIdentifier: Codex, Identifier: "c", Directory: subfolder, UpdatedAt: now.Add(-3 * time.Hour)},
		{ProviderIdentifier: OpenCode, Identifier: "d", Directory: plain, UpdatedAt: now},
		{ProviderIdentifier: ClaudeCode, Identifier: "e", Directory: filepath.Join(filepath.Dir(repository), "gone"), UpdatedAt: now},
		{ProviderIdentifier: ClaudeCode, Identifier: "f", Directory: known, UpdatedAt: now},
	}
	candidates, _ := groupByRepository(sessions, Places{}, map[string]bool{known: true})
	if len(candidates) != 2 {
		t.Fatalf("candidates = %+v, want the plain folder and the repository", candidates)
	}
	if candidates[0].Path != plain || candidates[0].GitRepository {
		t.Fatalf("first candidate = %+v, want the plain folder, the latest worked in", candidates[0])
	}
	api := candidates[1]
	if api.Path != repository || !api.GitRepository || api.Sessions != 3 {
		t.Fatalf("repository = %+v, want its three sessions, the worktree's among them", api)
	}
	// Claude Code resumes only where it ran: at the root, not in the worktree.
	if api.Resumable != 2 {
		t.Fatalf("resumable = %d, want 2", api.Resumable)
	}
	if api.Agents[0] != ClaudeCode || len(api.Agents) != 2 {
		t.Fatalf("agents = %v", api.Agents)
	}
}

func TestLeavesOutTheHomeAndExcludedFolders(t *testing.T) {
	home := t.TempDir()
	excluded := t.TempDir()
	inside := filepath.Join(excluded, "scratch")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	sessions := []FoundSession{
		{ProviderIdentifier: ClaudeCode, Identifier: "a", Directory: home},
		{ProviderIdentifier: ClaudeCode, Identifier: "b", Directory: inside},
	}
	candidates, _ := groupByRepository(sessions, Places{Home: home, Excluded: []string{excluded}}, nil)
	if len(candidates) != 0 {
		t.Fatalf("candidates = %+v, want none", candidates)
	}
}

type fakeProjects struct{ added []string }

func (projects *fakeProjects) Paths() ([]string, error) { return nil, nil }
func (projects *fakeProjects) Add(path string) (string, string, error) {
	projects.added = append(projects.added, path)
	return "project", "main", nil
}

type fakeSessions struct{ imported map[string]bool }

func (sessions *fakeSessions) Import(taskID, provider, identifier string, _, _ time.Time) (bool, error) {
	key := taskID + "/" + provider + "/" + identifier
	if sessions.imported[key] {
		return false, nil
	}
	sessions.imported[key] = true
	return true, nil
}

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

func TestImportBringsTheResumableSessions(t *testing.T) {
	repository, worktree, _, _ := layout(t)
	source := func() ([]FoundSession, error) {
		return []FoundSession{
			{ProviderIdentifier: ClaudeCode, Identifier: "root", Directory: repository},
			{ProviderIdentifier: ClaudeCode, Identifier: "worktree", Directory: worktree},
			{ProviderIdentifier: Codex, Identifier: "codex", Directory: worktree},
		}, nil
	}
	sessions := &fakeSessions{imported: map[string]bool{}}
	service := NewService(&fakeProjects{}, sessions, memorySettings{}, Places{}, source)
	if _, err := service.Discover(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		request ImportRequest
		want    int
	}{
		{"without the sessions", ImportRequest{Path: repository}, 0},
		{"with the sessions", ImportRequest{Path: repository, WithSessions: true}, 2},
		{"a second time", ImportRequest{Path: repository, WithSessions: true}, 0},
	}
	for _, testCase := range cases {
		result, err := service.Import(testCase.request)
		if err != nil {
			t.Fatal(err)
		}
		if result.Sessions != testCase.want {
			t.Errorf("%s: sessions = %d, want %d", testCase.name, result.Sessions, testCase.want)
		}
	}
	if !sessions.imported["main/claude-code/root"] || !sessions.imported["main/codex/codex"] {
		t.Fatalf("imported = %v", sessions.imported)
	}
}

func TestRemembersTheWelcome(t *testing.T) {
	service := NewService(&fakeProjects{}, &fakeSessions{}, memorySettings{}, Places{})
	if service.Completed() {
		t.Fatal("completed before the welcome")
	}
	if err := service.Complete(); err != nil {
		t.Fatal(err)
	}
	if !service.Completed() {
		t.Fatal("the welcome is not remembered")
	}
}

func TestOffersAFolderOnceWhateverTheCaseOfItsPathOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows ignores the case of the paths")
	}
	folder := t.TempDir()
	sessions := []FoundSession{
		{ProviderIdentifier: ClaudeCode, Identifier: "a", Directory: strings.ToLower(folder)},
		{ProviderIdentifier: Codex, Identifier: "b", Directory: strings.ToUpper(folder)},
	}
	candidates, _ := groupByRepository(sessions, Places{}, map[string]bool{})
	if len(candidates) != 1 || candidates[0].Sessions != 2 || candidates[0].Resumable != 2 {
		t.Fatalf("candidates = %+v, want the folder once with both sessions", candidates)
	}
	known := map[string]bool{pathidentity.Key(filepath.ToSlash(folder)): true}
	if candidates, _ := groupByRepository(sessions, Places{}, known); len(candidates) != 0 {
		t.Fatalf("candidates = %+v, want none for a known project", candidates)
	}
}
