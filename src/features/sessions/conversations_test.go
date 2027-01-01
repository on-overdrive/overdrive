package sessions

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

type fakeTranscripts map[string]TranscriptSummary

func (transcripts fakeTranscripts) Summary(providerIdentifier string, identifier string) TranscriptSummary {
	if providerIdentifier == "untold" {
		return TranscriptSummary{}
	}
	summary := transcripts[identifier]
	summary.Kept = true
	return summary
}

func TestEachConversationIsListedOnceAndOnlyIfSomethingWasSaid(t *testing.T) {
	connection, err := database.Open(filepath.Join(t.TempDir(), "overdrive.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	_, err = connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'api', '/work/api', 'main', '')`)
	if err == nil {
		_, err = connection.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 'Task', 'feature', '/work/api', 'main', 'claude-code', 'idle', '', '')`)
	}
	if err != nil {
		t.Fatal(err)
	}
	repository := NewRepository(connection)
	now := time.Now().UTC().Truncate(time.Second)
	record := func(id string, provider string, identifier string, hoursAgo int, ended bool) {
		t.Helper()
		started := now.Add(-time.Duration(hoursAgo) * time.Hour)
		err := repository.Start(domain.AgentSession{ID: id, TaskID: "task", TerminalID: id, ProviderIdentifier: provider, ProviderSessionIdentifier: identifier, StartedAt: started})
		if err == nil && ended {
			err = repository.Interrupt(id, started.Add(time.Minute))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	record("empty", "claude-code", "nothing-said", 1, true)
	record("running", "claude-code", "login", 2, false)
	record("fresh", "claude-code", "just-started", 3, false)
	record("other-agent", "untold", "unknown", 4, true)
	record("earlier-run", "claude-code", "login", 5, true)
	record("tests", "claude-code", "tests", 9, true)

	service := NewService(repository, fakeTranscripts{
		"login": {Found: true, Title: "Login repair", LastPrompt: "Go on", LastActivityAt: now},
		"tests": {Found: true, Title: "Tests", LastActivityAt: now.Add(-time.Hour)},
	})
	conversations, err := service.Conversations("task")
	if err != nil {
		t.Fatal(err)
	}
	listed := []string{}
	for _, conversation := range conversations {
		listed = append(listed, conversation.Session.ID)
	}
	// The last use counts, not the start: the tests come before the other agent.
	if want := []string{"running", "fresh", "tests", "other-agent"}; !slices.Equal(listed, want) {
		t.Fatalf("listed = %v, want %v", listed, want)
	}
	if first := conversations[0]; first.Title != "Login repair" || first.LastPrompt != "Go on" || !first.LastActivityAt.Equal(now) {
		t.Errorf("conversation = %+v", first)
	}
}
