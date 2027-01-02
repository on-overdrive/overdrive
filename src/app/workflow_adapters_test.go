package app

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/checks"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/reviews"
	"github.com/overdrive-app/overdrive/src/features/settings"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

func TestAgentsGetTheToolsOfTheStagesOnlyWithTheFactory(t *testing.T) {
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	preferences := settings.NewRepository(connection)
	servers := withoutStages(overdriveMCPServers("/opt/overdrive"), preferences)
	leftOut := func() string { return servers("task", []string{"app_run"})[0].Environment[cli.LeftOutToolsVariable] }
	if got := leftOut(); got != "app_run,"+strings.Join(cli.StageTools(), ",") {
		t.Errorf("left out %q while the factory is off", got)
	}
	if err := preferences.Set("experimental.factory", "true"); err != nil {
		t.Fatal(err)
	}
	if got := leftOut(); got != "app_run" {
		t.Errorf("left out %q while the factory is on", got)
	}
	if len(overdriveTools{settings: preferences}.List()) != len(cli.MCPTools()) {
		t.Error("the settings do not list every tool")
	}
}

type readForge struct {
	connected bool
	activity  reviews.Activity
	err       error
}

func (forge readForge) IsConnected(string) bool { return forge.connected }

func (forge readForge) Activity(string, string) (reviews.Activity, error) {
	return forge.activity, forge.err
}

func TestTheBaseOfATaskIsWhereItsPullRequestGoes(t *testing.T) {
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	for _, statement := range []string{
		`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`,
		`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 't', 'b', '/w', 'develop', 'claude-code', 'idle', '', '')`,
		`INSERT INTO task_comparison_bases (task_id, branch) VALUES ('task', 'release')`,
	} {
		if _, err := connection.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	targeting := func(state string) reviews.Activity {
		return reviews.Activity{PullRequest: &reviews.PullRequest{State: state, BaseBranch: "stable"}}
	}
	unreachable := errors.New("could not reach GitHub")
	others := []string{"release", "develop", "main"}
	cases := map[string]struct {
		forge          readForge
		hasPullRequest bool
		want           []string
		unknown        bool
	}{
		"open":                         {readForge{true, targeting("open"), nil}, true, []string{"stable"}, false},
		"draft, the rest unread":       {readForge{true, targeting("draft"), unreachable}, true, []string{"stable"}, false},
		"merged":                       {readForge{true, targeting("merged"), nil}, false, others, false},
		"none":                         {readForge{connected: true}, false, others, false},
		"open, unreachable":            {readForge{connected: true, err: unreachable}, true, nil, true},
		"none known, unreachable":      {readForge{connected: true, err: unreachable}, false, others, false},
		"once open, not connected now": {readForge{err: unreachable}, true, others, false},
	}
	var logged bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })
	for name, testCase := range cases {
		logged.Reset()
		adapter := workflowChecks{tasks: tasks.NewRepository(connection), projects: projects.NewRepository(connection), forge: testCase.forge}
		task := domain.Task{ID: "task", ProjectID: "project", StartPoint: "develop"}
		bases, err := adapter.basesOf(task, testCase.hasPullRequest)
		if !slices.Equal(bases.Branches, testCase.want) || bases.Required != slices.Equal(testCase.want, []string{"stable"}) || errors.Is(err, checks.ErrUnknownTarget) != testCase.unknown {
			t.Errorf("%s: bases = %+v, %v", name, bases, err)
		}
		// Without a forge, as for a project without a remote, there is nothing to tell.
		if told := logged.Len() > 0; told != (name == "none known, unreachable") {
			t.Errorf("%s: logged %q", name, logged.String())
		}
	}
}

func TestAnAgentRestsUnlessItWorksOrLeadsWork(t *testing.T) {
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	featureServices, err := newServicesAt(paths, terminalhost.Local{})
	if err != nil {
		t.Fatal(err)
	}
	defer featureServices.shutdown()
	for _, statement := range []string{
		`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`,
		`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 't', 'b', '/w', '', 'claude-code', 'idle', '', '')`,
		`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at, lead_task_id)
			VALUES ('led', 'project', 'l', 'c', '/l', '', 'claude-code', 'idle', '', '', 'task')`,
	} {
		if _, err := featureServices.database.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	adapter := workflowAgents{
		agents: teamAgents{tasks: featureServices.taskRepository, agents: taskAgentsOf(featureServices)}, tasks: featureServices.Tasks,
	}
	for _, step := range []struct {
		task   string
		status domain.TaskStatus
		rests  bool
	}{
		{"task", domain.TaskStatusRunning, false},
		{"task", domain.TaskStatusWaitingForInput, false},
		{"task", domain.TaskStatusCompleted, true},
		{"led", domain.TaskStatusRunning, false},
		{"led", domain.TaskStatusCompleted, true},
	} {
		featureServices.orchestrator.SetAgentStatus(step.task, "", step.status)
		rest, rests := adapter.Rest("task")
		if rests != step.rests || rests && (rest.Runs || rest.Since.IsZero()) {
			t.Fatalf("%s %s: rest = %+v, %v", step.task, step.status, rest, rests)
		}
	}
	featureServices.orchestrator.SetStatus("task", domain.TaskStatusCreating)
	if _, rests := adapter.Rest("task"); rests {
		t.Fatal("a task being prepared rests")
	}
}

func TestAStoppedAgentTakesMessagesWhenItStartsWithOne(t *testing.T) {
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	featureServices, err := newServicesAt(paths, terminalhost.Local{})
	if err != nil {
		t.Fatal(err)
	}
	defer featureServices.shutdown()
	if _, err := featureServices.database.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`); err != nil {
		t.Fatal(err)
	}
	adapter := workflowAgents{
		agents: teamAgents{tasks: featureServices.taskRepository, agents: taskAgentsOf(featureServices)}, tasks: featureServices.Tasks,
	}
	for provider, takes := range map[string]bool{"claude-code": true, "codex": true, "opencode": true, "pi": true, "kimi": false} {
		if _, err := featureServices.database.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES (?, 'project', 't', ?, ?, '', ?, 'idle', '', '')`, provider, provider, "/"+provider, provider); err != nil {
			t.Fatal(err)
		}
		if got, err := adapter.TakesMessages(provider); err != nil || got != takes {
			t.Errorf("TakesMessages(%s) = %v, %v, want %v", provider, got, err, takes)
		}
	}
}
