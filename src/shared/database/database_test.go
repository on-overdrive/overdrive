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

// openBefore makes a database as it was before a migration, and returns how to
// change it.
func openBefore(t *testing.T, path string, migration string) (*sql.DB, func(statement string)) {
	t.Helper()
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
		if name < "migrations/"+migration {
			if err := applyMigration(connection, name); err != nil {
				t.Fatal(err)
			}
		}
	}
	return connection, run
}

// Earlier lines tell the agent of the conversation they kept, and no other.
func TestTheFormerMovesTellOnlyTheAgentTheyKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	connection, run := openBefore(t, path, "0034")
	for id, provider := range map[string]string{"1": "codex", "2": ""} {
		run(`INSERT INTO workflow_moves (id, task_id, workflow_id, from_stage_id, from_stage, to_stage_id, to_stage, moved_at, moved_by,
				report, session_id, provider_identifier, checks, output, stopped, act)
			VALUES (` + id + `, 'gone', 'full', '', '', 'build', 'Build', '2026-12-01', 'agent', 'said', 'session', '` + provider + `', '', 'out', 0, 'taken')`)
	}
	connection.Close()

	migrated, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer migrated.Close()
	for id, want := range map[int]string{1: "codex", 2: ""} {
		var agent, report, act string
		if err := migrated.QueryRow(`SELECT agent, report, act FROM workflow_moves WHERE id = ?`, id).Scan(&agent, &report, &act); err != nil {
			t.Fatal(err)
		}
		if agent != want || report != "said" || act != "taken" {
			t.Errorf("line %d = %q, %q, %q, want the agent %q", id, agent, report, act, want)
		}
	}
}

// A database of a version before holds moves, which the new table keeps.
func TestTheMovesSurviveTheirNewTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	connection, run := openBefore(t, path, "0024")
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
		AND report = 'said' AND session_id = 'session' AND checks = 'passed' AND output = 'out' AND stopped = 1 AND base = '' AND act = ''`).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("kept %d moves, %v", kept, err)
	}
}

// Agents ran in the sandbox before their projects were remembered.
func TestTheProjectsOfFormerSandboxesAreRemembered(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	connection, err := sql.Open("sqlite", path+connectionOptions)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	connection.SetMaxOpenConns(1)
	run := func(statement string) {
		t.Helper()
		if _, err := connection.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	const added = "migrations/0030_sandboxed_projects.sql"
	run(`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY)`)
	for _, name := range names {
		if name < added {
			if err := applyMigration(connection, name); err != nil {
				t.Fatal(err)
			}
		}
	}
	for project, sandbox := range map[string]string{"confined": "on", "free": "off", "older": ""} {
		run(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('` + project + `', 'p', '/` + project + `', 'main', '')`)
		for _, number := range []string{"1", "2"} {
			identifier := project + number
			run(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
				VALUES ('` + identifier + `', '` + project + `', 't', 'b', '/w', 'main', 'claude-code', 'idle', '', '')`)
			run(`INSERT INTO agent_sessions (id, task_id, provider_identifier, started_at, sandbox) VALUES ('` + identifier + `', '` + identifier + `', 'claude-code', '', '` + sandbox + `')`)
		}
	}
	if err := applyMigration(connection, added); err != nil {
		t.Fatal(err)
	}
	var count int
	var project string
	if err := connection.QueryRow(`SELECT COUNT(*), MAX(project_id) FROM sandboxed_projects`).Scan(&count, &project); err != nil {
		t.Fatal(err)
	}
	if count != 1 || project != "confined" {
		t.Errorf("%d projects remembered, the last one %q; want only the confined one", count, project)
	}
}
