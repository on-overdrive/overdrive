package database

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
)

func TestOpenAppliesMigrationsOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")

	first, err := Open(path)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	first.Close()

	second, err := Open(path)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	defer second.Close()

	var tableCount int
	if err := second.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('projects', 'tasks', 'agent_sessions')`).Scan(&tableCount); err != nil {
		t.Fatal(err)
	}
	if tableCount != 3 {
		t.Fatalf("found %d tables, expected 3", tableCount)
	}
}

// A database of a version before holds moves, which the new table keeps.
func TestTheMovesSurviveTheirNewTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	connection, err := sql.Open("sqlite", path+connectionOptions)
	if err != nil {
		t.Fatal(err)
	}
	connection.SetMaxOpenConns(1)
	run := func(statement string) {
		t.Helper()
		if _, err := connection.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	run(`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY)`)
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name < "migrations/0024" {
			if err := applyMigration(connection, name); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`)
	run(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
		VALUES ('task', 'project', 't', 'b', '/w', '', 'claude-code', 'idle', '', '')`)
	run(`INSERT INTO workflow_moves (id, task_id, workflow_id, from_stage_id, from_stage, to_stage_id, to_stage, moved_at, moved_by,
			report, session_id, provider_identifier, checks, output, stopped)
		VALUES (7, 'task', 'full', '', '', 'build', 'Build', '2026-12-01', 'agent', 'said', 'session', 'claude-code', 'passed', 'out', 1)`)
	connection.Close()

	migrated, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer migrated.Close()
	var kept int
	if err := migrated.QueryRow(`SELECT COUNT(*) FROM workflow_moves WHERE id = 7 AND task_id = 'task' AND to_stage = 'Build'
		AND report = 'said' AND session_id = 'session' AND checks = 'passed' AND output = 'out' AND stopped = 1 AND base = ''`).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("kept %d moves, %v", kept, err)
	}
}
