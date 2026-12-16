package layouts

import (
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

func TestLayoutsSavedBeforeTabsOpenAsOneTab(t *testing.T) {
	connection, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if _, err := connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
		VALUES ('task', 'project', 't', 'b', '/w', 'main', 'claude-code', 'idle', '', '')`); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(`INSERT INTO terminal_layouts (task_id, layout) VALUES ('task', '{"kind":"pane","paneId":"task:agent","role":"agent"}')`); err != nil {
		t.Fatal(err)
	}
	service := NewService(NewRepository(connection), existingTerminals{})

	layout, err := service.Get("task")
	if err != nil || len(layout.Tabs) != 1 || layout.Tabs[0].Root.PaneID != "task:agent" || layout.ActiveTabID != layout.Tabs[0].ID {
		t.Fatalf("Get() = %+v, %v", layout, err)
	}

	layout.Tabs = append(layout.Tabs, domain.LayoutTab{ID: "second", Title: "Terminal", Root: domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: "shell", Role: domain.TerminalRoleShell}})
	if err := service.Save(layout); err != nil {
		t.Fatal(err)
	}
	reloaded, _ := service.Get("task")
	if len(reloaded.Tabs) != 2 || reloaded.Tabs[1].Title != "Terminal" {
		t.Fatalf("reloaded = %+v", reloaded)
	}
}

func TestFileTabSurvivesSaveAndGet(t *testing.T) {
	connection, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if _, err := connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
		VALUES ('task', 'project', 't', 'b', '/w', 'main', 'claude-code', 'idle', '', '')`); err != nil {
		t.Fatal(err)
	}
	service := NewService(NewRepository(connection), existingTerminals{})
	terminalTab := domain.LayoutTab{ID: "terminal", Title: "Terminal", Root: domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: "shell", Role: domain.TerminalRoleShell}}
	fileTab := domain.LayoutTab{ID: "file", Title: "main.go", FilePath: "src/main.go"}
	if err := service.Save(domain.TerminalLayout{TaskID: "task", Tabs: []domain.LayoutTab{terminalTab, fileTab}, ActiveTabID: "file"}); err != nil {
		t.Fatal(err)
	}

	layout, err := service.Get("task")
	if err != nil || len(layout.Tabs) != 2 || layout.Tabs[1].FilePath != "src/main.go" || layout.Tabs[0].Root.PaneID != "shell" {
		t.Fatalf("Get() = %+v, %v", layout, err)
	}
}
