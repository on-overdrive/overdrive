package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

type fakeRunningSessions map[string]string

func (running fakeRunningSessions) RunningSession(terminalID string) string {
	return running[terminalID]
}

func TestTheChatFollowsTheSessionRunningInItsTerminal(t *testing.T) {
	connection, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	now := database.FormatTime(time.Now())
	if _, err := connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'demo', '/demo', 'main', ?)`, now); err != nil {
		t.Fatal(err)
	}
	task := domain.Task{
		ID: "task", ProjectID: "project", Title: "Login", Branch: "login", WorktreePath: "/demo/login",
		ProviderIdentifier: "claude-code", Status: domain.TaskStatusIdle, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := tasks.NewRepository(connection).Save(task); err != nil {
		t.Fatal(err)
	}
	repository := sessions.NewRepository(connection)
	terminalID := domain.AgentTerminalID("task")
	// Another application on the same data started the agent again later.
	for index, identifier := range []string{"here", "elsewhere"} {
		if err := repository.Start(domain.AgentSession{
			ID: identifier, TaskID: "task", TerminalID: terminalID, ProviderIdentifier: "claude-code",
			ProviderSessionIdentifier: identifier, StartedAt: time.Now().Add(time.Duration(index) * time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}

	for _, expected := range []struct {
		name    string
		running runningSessions
		session string
	}{
		{"the running agent", fakeRunningSessions{terminalID: "here"}, "here"},
		{"no running agent", fakeRunningSessions{}, "elsewhere"},
		{"a session forgotten since", fakeRunningSessions{terminalID: "gone"}, "elsewhere"},
		{"recorded sessions only", nil, "elsewhere"},
	} {
		session, found, err := conversationSessions{repository: repository, running: expected.running}.LatestSession("task", terminalID)
		if err != nil || !found || session.ID != expected.session {
			t.Errorf("with %s: session = %q, %v, %v, want %q", expected.name, session.ID, found, err, expected.session)
		}
	}
}
