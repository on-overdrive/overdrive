package sessions

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

func TestWithProviderSessionSinceKeepsTheSessionsThatMayStillBeWarm(t *testing.T) {
	connection, err := database.Open(filepath.Join(t.TempDir(), "overdrive.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	// A session belongs to a task, which belongs to a project.
	_, err = connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'api', '/work/api', 'main', '')`)
	if err == nil {
		_, err = connection.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 'Task', 'feature', '/work/api', 'main', 'claude-code', 'idle', '', '')`)
	}
	if err != nil {
		t.Fatal(err)
	}
	repository := NewRepository(connection)
	now := time.Now()
	start := func(id string, provider string, identifier string) {
		t.Helper()
		session := domain.AgentSession{ID: id, TaskID: "task", TerminalID: "terminal-" + id, ProviderIdentifier: provider, ProviderSessionIdentifier: identifier, StartedAt: now.Add(-3 * time.Hour)}
		if err := repository.Start(session); err != nil {
			t.Fatal(err)
		}
	}
	start("open", "claude-code", "a")
	start("recent", "claude-code", "b")
	start("old", "claude-code", "c")
	start("unnamed", "claude-code", "")
	start("other", "codex", "d")
	_ = repository.End("recent", now.Add(-10*time.Minute), 0)
	_ = repository.End("old", now.Add(-2*time.Hour), 0)

	sessions, err := repository.WithProviderSessionSince("claude-code", now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, session := range sessions {
		found[session.ID] = true
	}
	if len(found) != 2 || !found["open"] || !found["recent"] {
		t.Errorf("sessions = %v; want open and recent", found)
	}
}

func TestInterruptOpenSparesTheSessionsStillRunning(t *testing.T) {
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
	for _, id := range []string{"running", "cut short"} {
		session := domain.AgentSession{ID: id, TaskID: "task", TerminalID: id, ProviderIdentifier: "claude-code", StartedAt: time.Now(), Choice: domain.ModelChoice{Model: "haiku", Effort: "low"}}
		if err := repository.Start(session); err != nil {
			t.Fatal(err)
		}
	}

	if err := repository.InterruptOpen([]string{"running"}); err != nil {
		t.Fatal(err)
	}

	sessions, err := repository.List("task")
	if err != nil {
		t.Fatal(err)
	}
	for _, session := range sessions {
		if open := session.EndedAt == nil; open != (session.ID == "running") {
			t.Errorf("session %q open = %v", session.ID, open)
		}
		if session.Choice != (domain.ModelChoice{Model: "haiku", Effort: "low"}) {
			t.Errorf("session %q choice = %+v", session.ID, session.Choice)
		}
	}
}

func TestASessionKeepsItsSandboxAndItsMode(t *testing.T) {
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
	session := domain.AgentSession{ID: "session", TaskID: "task", TerminalID: "task:agent", ProviderIdentifier: "claude-code", StartedAt: time.Now(), Sandbox: domain.SandboxChoiceOff}
	if err := repository.Start(session); err != nil {
		t.Fatal(err)
	}
	if found, _ := repository.Find("session"); found.Sandbox != domain.SandboxChoiceOff {
		t.Fatalf("sandbox = %q, want off", found.Sandbox)
	}

	session.Sandbox, session.Mode, session.ModeChosen = domain.SandboxChoiceOn, "plan", true
	if err := repository.Reopen(session); err != nil {
		t.Fatal(err)
	}
	if found, _ := repository.Find("session"); found.Sandbox != domain.SandboxChoiceOn {
		t.Fatalf("sandbox = %q, want on once resumed in the sandbox", found.Sandbox)
	} else if found.Mode != "plan" || !found.ModeChosen {
		t.Fatalf("mode = %q, chosen %t, want plan, chosen", found.Mode, found.ModeChosen)
	}
	if err := repository.SetMode("session", "auto"); err != nil {
		t.Fatal(err)
	}
	if found, _ := repository.Find("session"); found.Mode != "auto" || !found.ModeChosen {
		t.Fatalf("mode = %q, chosen %t, want auto, still chosen", found.Mode, found.ModeChosen)
	}
}
