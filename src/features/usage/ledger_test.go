package usage

import (
	"database/sql"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

func openLedger(t *testing.T) (*Ledger, *sql.DB) {
	t.Helper()
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	execute(t, connection, `INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'App', '/app', 'main', '')`)
	return NewLedger(connection), connection
}

func execute(t *testing.T, connection *sql.DB, statement string, arguments ...any) {
	t.Helper()
	if _, err := connection.Exec(statement, arguments...); err != nil {
		t.Fatal(err)
	}
}

func addTask(t *testing.T, connection *sql.DB, identifier string, kind domain.TaskKind, createdAt time.Time) {
	t.Helper()
	execute(t, connection, `INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at, kind)
		VALUES (?, 'project', ?, 'branch', '/worktree', '', 'claude-code', 'idle', ?, '', ?)`,
		identifier, "Task "+identifier, database.FormatTime(createdAt), string(kind))
}

func addSession(t *testing.T, connection *sql.DB, identifier string, taskID string, conversation string, work domain.AgentWork) {
	t.Helper()
	execute(t, connection, `INSERT INTO agent_sessions (id, task_id, provider_identifier, provider_session_identifier, started_at, work)
		VALUES (?, ?, 'claude-code', ?, '2026-12-01T09:00:00Z', ?)`, identifier, taskID, conversation, string(work))
}

func TestLedgerKeepsTheConversationsOfAClearedSessionAndOfARemovedTask(t *testing.T) {
	ledger, connection := openLedger(t)
	addTask(t, connection, "login", domain.TaskKindWorktree, time.Now())
	addSession(t, connection, "session", "login", "first", domain.AgentWorkSchedule)
	// After a /clear, the session goes on with another conversation.
	execute(t, connection, `UPDATE agent_sessions SET provider_session_identifier = 'second' WHERE id = 'session'`)
	// An agent that chooses its conversation itself tells it later.
	addSession(t, connection, "late", "login", "", domain.AgentWorkUser)
	execute(t, connection, `UPDATE agent_sessions SET provider_session_identifier = 'third' WHERE id = 'late'`)
	execute(t, connection, `DELETE FROM projects WHERE id = 'project'`)

	history := TokenHistory{Labels: map[string]ConversationLabel{"first": {Title: "One"}, "second": {}, "third": {}, "outside": {}}}
	if err := ledger.labelTasks(&history); err != nil {
		t.Fatal(err)
	}

	if first := history.Labels["first"]; first.TaskID != "login" || first.Work != domain.AgentWorkSchedule || first.Title != "One" {
		t.Fatalf("first = %+v", first)
	}
	if history.Labels["second"].TaskID != "login" || history.Labels["third"].TaskID != "login" || history.Labels["outside"].TaskID != "" {
		t.Fatalf("labels = %+v", history.Labels)
	}
	if task := history.Tasks["login"]; task.Title != "Task login" || task.Main || task.PullRequest != nil {
		t.Fatalf("tasks = %+v", history.Tasks)
	}
}

func TestLedgerRecordsOnlyTheMergesOfATask(t *testing.T) {
	created := time.Date(2026, 12, 1, 9, 0, 0, 500, time.UTC)
	tests := []struct {
		name     string
		kind     domain.TaskKind
		mergedAt time.Time
		want     bool
	}{
		{"a merge of the task", domain.TaskKindWorktree, created.Add(time.Hour), true},
		{"an older pull request of the same branch name", domain.TaskKindWorktree, created.Add(-time.Hour), false},
		{"the folder of the project", domain.TaskKindMain, created.Add(time.Hour), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ledger, connection := openLedger(t)
			addTask(t, connection, "task", test.kind, created)
			addSession(t, connection, "session", "task", "conversation", domain.AgentWorkUser)
			// The pull request is read every few minutes.
			for range 2 {
				if err := ledger.RecordMerge("task", MergedPullRequest{Number: 7, URL: "url", MergedAt: test.mergedAt}); err != nil {
					t.Fatal(err)
				}
			}
			labels, err := ledger.tasks()
			if err != nil {
				t.Fatal(err)
			}
			pull := labels["task"].PullRequest
			if (pull != nil) != test.want || pull != nil && (pull.Number != 7 || !pull.MergedAt.Equal(test.mergedAt)) {
				t.Fatalf("pull request = %+v, want recorded %v", pull, test.want)
			}
		})
	}
}
