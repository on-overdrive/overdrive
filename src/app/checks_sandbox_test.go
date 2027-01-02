package app

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/checks"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/settings"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestTheChecksHaveTheSandboxOfTheirAgent(t *testing.T) {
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
	recorded, grants := sessions.NewRepository(connection), sandboxexits.NewRepository(connection)
	source := checksSandbox{
		sessions: conversationSessions{repository: recorded}, grants: grants, paths: applicationpaths.Paths{Root: t.TempDir()},
	}
	task := domain.Task{ID: "task", ProjectID: "project", WorktreePath: t.TempDir()}
	if sandbox, err := source.of(task); err != nil || sandbox != nil {
		t.Errorf("without an agent: %+v, %v", sandbox, err)
	}
	started := time.Now()
	for index, step := range []struct {
		terminal string
		choice   domain.SandboxChoice
		confined bool
	}{
		{domain.AgentTerminalID("task"), domain.SandboxChoiceOff, false},
		{domain.AgentTerminalID("task"), domain.SandboxChoiceOn, true},
		// Another agent of the task is not the one whose stage ends.
		{"another", domain.SandboxChoiceOff, true},
		{domain.AgentTerminalID("task"), domain.SandboxChoiceOff, false},
		{domain.AgentTerminalID("task"), domain.SandboxChoiceOn, true},
	} {
		session := domain.AgentSession{
			ID: string(rune('a' + index)), TaskID: "task", TerminalID: step.terminal, ProviderIdentifier: "claude-code",
			StartedAt: started.Add(time.Duration(index) * time.Minute), Sandbox: step.choice,
		}
		if err := recorded.Start(session); err != nil {
			t.Fatal(err)
		}
		if sandbox, err := source.of(task); err != nil || (sandbox != nil) != step.confined {
			t.Errorf("step %d: %+v, %v", index, sandbox, err)
		}
	}

	sandbox, err := source.of(task)
	if err != nil {
		t.Fatal(err)
	}
	if sandbox.TemporaryFolders != source.paths.SandboxTemporaryDirectory() {
		t.Errorf("the temporary folders are in %q", sandbox.TemporaryFolders)
	}
	for _, grant := range []sandboxexits.Grant{
		{ID: "1", ProjectID: "project", Command: "npm test", Directory: "."},
		{ID: "2", ProjectID: "project", Command: "make", Directory: "frontend"},
	} {
		if err := grants.AddGrant(grant); err != nil {
			t.Fatal(err)
		}
	}
	for command, want := range map[string]bool{"npm test": true, "npm test -- --all": false, "make": false} {
		if allowed, err := sandbox.Allowed(command); err != nil || allowed != want {
			t.Errorf("%q allowed = %v, %v", command, allowed, err)
		}
	}

	_ = connection.Close()
	if sandbox, err := source.of(task); err == nil {
		t.Errorf("unreadable: %+v, want the checks not to run", sandbox)
	}
}

// linkedWorktree is a worktree of a repository that has another one.
func linkedWorktree(t *testing.T) (repository string, worktree string) {
	t.Helper()
	repository = gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "README.md", "read\n")
	gittest.Run(t, repository, "add", ".")
	gittest.Run(t, repository, "commit", "--quiet", "-m", "files")
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worktree = filepath.Join(folder, "mine")
	gittest.Run(t, repository, "worktree", "add", "--quiet", "-b", "mine", worktree)
	gittest.Run(t, repository, "worktree", "add", "--quiet", "-b", "other", filepath.Join(folder, "other"))
	return repository, worktree
}

func TestTheSandboxOfTheChecksProtectsWhatRunsOutsideIt(t *testing.T) {
	repository, worktree := linkedWorktree(t)
	home := t.TempDir()
	for _, file := range []string{".ssh/id", ".claude-work/.credentials.json", ".npm/cache"} {
		gittest.WriteFile(t, home, file, "content")
	}
	source := checksSandbox{paths: applicationpaths.Paths{Root: "/data/overdrive"}}
	ends := func(paths []string, end string) bool {
		return slices.ContainsFunc(paths, func(path string) bool { return strings.HasSuffix(filepath.ToSlash(path), end) })
	}

	confined := source.confinementOf("darwin", worktree, home)
	for _, end := range []string{"/mine", filepath.Base(repository) + "/.git", "/.git/worktrees/mine"} {
		if !ends(confined.WritableFolders, end) {
			t.Errorf("%s is not writable: %q", end, confined.WritableFolders)
		}
	}
	for _, end := range []string{
		"/mine/.git", "/mine/.claude/settings.json", "/.git/hooks", "/.git/config", "/.git/worktrees", "/worktrees/mine/config.worktree",
		"/worktrees/mine/commondir", "/worktrees/mine/gitdir",
	} {
		if !ends(confined.ProtectedPaths, end) {
			t.Errorf("%s is not protected: %q", end, confined.ProtectedPaths)
		}
	}
	for _, end := range []string{"/data/overdrive", "/.ssh", "/.claude-work/.credentials.json"} {
		if !ends(confined.HiddenPaths, end) {
			t.Errorf("%s is not hidden: %q", end, confined.HiddenPaths)
		}
	}
	if !ends(confined.CacheFolders, "/.npm") {
		t.Errorf("caches = %q", confined.CacheFolders)
	}

	// The git folder of a repository itself stays writable.
	if confined := source.confinementOf("darwin", repository, home); ends(confined.ProtectedPaths, "/.git") || !ends(confined.ProtectedPaths, "/.git/hooks") {
		t.Errorf("protected = %q", confined.ProtectedPaths)
	}
	confined = source.confinementOf("linux", worktree, home)
	if !ends(confined.HiddenPaths, "/.docker/desktop") {
		t.Errorf("hidden on Linux = %q", confined.HiddenPaths)
	}
	if executable, err := os.Executable(); err != nil || !slices.Equal(confined.Starter, []string{executable, confinedProgramCommand}) {
		t.Errorf("the starter on Linux is %q, %v", confined.Starter, err)
	}
	// What is protected on Windows is so for the other agents too.
	if confined := source.confinementOf("windows", worktree, home); len(confined.ProtectedPaths) != 2 {
		t.Errorf("protected on Windows = %q", confined.ProtectedPaths)
	}
}

func TestTheChecksWorkInTheSandboxOfAWorktree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	repository, worktree := linkedWorktree(t)
	home := t.TempDir()
	gittest.WriteFile(t, home, ".ssh/id", "secret")
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	service := checks.NewService(settings.NewRepository(connection))
	paths := applicationpaths.Paths{Root: t.TempDir()}
	sandbox := &checks.Sandbox{
		Confinement:      checksSandbox{paths: paths}.confinementOf(runtime.GOOS, worktree, home),
		TemporaryFolders: paths.SandboxTemporaryDirectory(),
		Allowed:          func(string) (bool, error) { return false, nil },
	}
	run := func(command string) (checks.Outcome, error) {
		t.Helper()
		if err := service.Save("project", command); err != nil {
			t.Fatal(err)
		}
		return checks.Run(context.Background(), service, checks.Request{ProjectID: "project", Directory: worktree, Command: true, Sandbox: sandbox})
	}
	commit := "git -c user.name=Test -c user.email=test@example.com commit --quiet --allow-empty -m checked"
	outcome, err := run(commit + " && git log --oneline -1")
	if err != nil && os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") == "" {
		t.Skip("no sandbox can start here, as in another one:", err)
	}
	if err != nil || !outcome.Passed || !strings.Contains(outcome.Output, "checked") {
		t.Errorf("git does not work: %+v, %v", outcome, err)
	}
	git := filepath.Join(repository, ".git")
	for name, command := range map[string]string{
		"a hook":                  "echo bad > '" + git + "/hooks/post-merge'",
		"the configuration":       "git config core.hooksPath bad",
		"another worktree":        "echo bad > '" + git + "/worktrees/other/HEAD'",
		"where the git folder is": "echo bad > .git",
		"the settings of agents":  "mkdir -p .claude && echo bad > .claude/settings.json",
		"a credential":            "cat '" + home + "/.ssh/id'",
	} {
		t.Run(name, func(t *testing.T) {
			if outcome, err := run(command); err == nil && outcome.Passed {
				t.Errorf("the checks could: %+v", outcome)
			} else if strings.Contains(outcome.Output, "secret\n") {
				t.Errorf("the checks read it: %s", outcome.Output)
			}
		})
	}
}
