package tasks

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

func TestATaskKeepsTheBranchItComparesWith(t *testing.T) {
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	for _, statement := range []string{
		`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`,
		`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 't', 'b', '/w', '', 'claude-code', 'idle', '', '')`,
	} {
		if _, err := connection.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	service := NewService(nil, NewRepository(connection))
	for _, step := range []struct{ task, branch, want string }{
		{"task", " origin/develop ", "origin/develop"},
		{"task", "release", "release"},
		{"deleted", "main", ""},
		{"task", "", ""},
	} {
		if err := service.SetComparisonBase(step.task, step.branch); err != nil {
			t.Fatal(err)
		}
		bases, err := service.ComparisonBases()
		if err != nil || bases[step.task] != step.want {
			t.Fatalf("bases = %+v, %v, want %q for %s", bases, err, step.want, step.task)
		}
	}
}
