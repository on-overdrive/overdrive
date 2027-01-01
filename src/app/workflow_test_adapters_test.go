package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

type knownPrompts string

func (prompts knownPrompts) FirstPrompt(string, string) string { return string(prompts) }

func TestTheWorkToTestIsWhatTheBranchChanged(t *testing.T) {
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	worktree := gittest.NewRepository(t)
	base := strings.TrimSpace(gittest.Run(t, worktree, "branch", "--show-current"))
	gittest.Run(t, worktree, "switch", "--create", "cart")
	for _, statement := range []string{
		`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', '` + base + `', '')`,
		`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 'Cart', 'cart', '` + worktree + `', 'gone', 'claude-code', 'idle', '', '')`,
		`INSERT INTO agent_sessions (id, task_id, terminal_id, provider_identifier, provider_session_identifier, started_at)
			VALUES ('session', 'task', 'task:agent', 'claude-code', 'known', '2027-01-01T00:00:00Z')`,
	} {
		if _, err := connection.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	taskRepository := tasks.NewRepository(connection)
	adapter := workflowTesters{
		tasks: taskRepository, sessions: sessions.NewRepository(connection), prompts: knownPrompts("Add a cart"),
		bases: workflowChecks{tasks: taskRepository, projects: projects.NewRepository(connection), forge: readForge{}},
	}
	if _, err := adapter.Change(context.Background(), "task", ""); err == nil || !strings.Contains(err.Error(), "no change to test") {
		t.Fatalf("error = %v", err)
	}
	commit := func(name string) {
		gittest.WriteFile(t, worktree, name, name+"\n")
		gittest.Run(t, worktree, "add", ".")
		gittest.Run(t, worktree, "commit", "-m", name)
	}
	commit("cart.txt")
	first, err := adapter.Change(context.Background(), "task", "")
	if err != nil || first.Title != "Cart" || first.Request != "Add a cart" || !strings.Contains(first.Diff, "+cart.txt") || first.Since != "" {
		t.Fatalf("first = %+v, %v", first, err)
	}
	commit("code.txt")
	second, err := adapter.Change(context.Background(), "task", first.Commit)
	if err != nil || second.Fingerprint == first.Fingerprint || strings.Contains(second.Since, "cart.txt") || !strings.Contains(second.Since, "+code.txt") {
		t.Fatalf("second = %+v, %v", second, err)
	}
	// What is not committed yet counts too, and a commit that is gone tells nothing.
	if err := os.Remove(filepath.Join(worktree, "code.txt")); err != nil {
		t.Fatal(err)
	}
	third, err := adapter.Change(context.Background(), "task", "0123456789012345678901234567890123456789")
	if err != nil || third.Fingerprint != first.Fingerprint || third.Since != "" {
		t.Fatalf("third = %+v, %v", third, err)
	}
}

func TestTheWriterOpensTheScreenshotsThereAre(t *testing.T) {
	directory := t.TempDir()
	if arguments := readingArguments("claude-code", directory); len(arguments) != 2 || arguments[1] != directory {
		t.Errorf("arguments = %v", arguments)
	}
	for writer, folder := range map[string]string{"codex": directory, "claude-code": filepath.Join(directory, "none")} {
		if arguments := readingArguments(writer, folder); arguments != nil {
			t.Errorf("%s: arguments = %v", writer, arguments)
		}
	}
}
