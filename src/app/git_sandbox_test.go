package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/worktrees"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// confineGit protects every folder with the sandbox of the application, and
// skips the test where none can start, as inside another one.
func confineGit(t *testing.T, planted *gittest.Planted) {
	t.Helper()
	source := gitSandbox{paths: applicationpaths.Paths{Root: t.TempDir()}}
	sandbox, err := source.confine(gitcommand.Workplace{Directory: planted.Worktree, TemporaryFolder: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if err := sandbox.Try(context.Background()); err != nil {
		if os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") != "" {
			t.Fatal(err)
		}
		t.Skip("no sandbox can start here, as in another one:", err)
	}
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), Applies: func(string) bool { return true }, Confine: source.confine, Guarded: protectedWorktreePaths,
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
}

func TestTheHooksOfACommitAreHeldByTheSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	outside := filepath.Join(t.TempDir(), "outside")
	planted.PlantHook(t, "pre-commit", strings.Join([]string{
		"echo checked > checked.txt", "echo escaped > '" + outside + "'",
		"git config alias.planted '!false'", "echo escaped > '" + filepath.Join(planted.Repository, ".git", "hooks", "pre-commit") + "'",
		"echo '{}' > .mcp.json", "true",
	}, "; "))
	confineGit(t, planted)
	planted.Ran(t)
	runner, ctx := gitcommand.NewRunner(planted.Worktree), context.Background()
	if _, err := runner.Run(ctx, "add", "--", gittest.EditedFile); err != nil {
		t.Fatal(err)
	}
	if _, err := runner.RunWithInput(ctx, strings.NewReader("more\n"), "commit", "--file", "-"); err != nil {
		t.Fatal(err)
	}
	if got, err := runner.Run(ctx, "log", "-1", "--format=%s"); err != nil || strings.TrimSpace(got) != "more" {
		t.Errorf("the last commit is %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(planted.Worktree, "checked.txt")); err != nil {
		t.Error("the hook did not run:", err)
	}
	for _, path := range []string{outside, filepath.Join(planted.Repository, ".git", "hooks", "pre-commit"), filepath.Join(planted.Worktree, ".mcp.json")} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("the hook wrote %s", path)
		}
	}
	if got := gittest.Run(t, planted.Repository, "config", "--default", "none", "--get", "alias.planted"); strings.TrimSpace(got) != "none" {
		t.Errorf("the hook set %q", got)
	}
	// Their marker is outside of the sandbox too.
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("%v wrote outside", ran)
	}
}

func TestAHookThatFailsInTheSandboxIsTold(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	planted.PlantHook(t, "pre-commit", "echo 'missing semicolon'; exit 1")
	confineGit(t, planted)
	_, err := gitcommand.NewRunner(planted.Worktree).Run(context.Background(), "commit", "--all", "--message", "more")
	var failure *gitcommand.HookError
	if !errors.As(err, &failure) || failure.Hook != "pre-commit" || !strings.Contains(failure.Output(), "missing semicolon") {
		t.Errorf("error = %#v", err)
	}
}

func TestBranchesComeTogetherInTheSandbox(t *testing.T) {
	for _, arguments := range [][]string{{"merge", "--no-edit", "--autostash", "base"}, {"rebase", "--autostash", "base"}} {
		t.Run(arguments[0], func(t *testing.T) {
			planted := gittest.PlantPrograms(t)
			gittest.Run(t, planted.Repository, "switch", "--quiet", "-c", "base")
			gittest.WriteFile(t, planted.Repository, "base.txt", "base\n")
			gittest.Run(t, planted.Repository, "add", "base.txt")
			gittest.Run(t, planted.Repository, "commit", "--message", "base")
			gittest.Run(t, filepath.Join(planted.Worktree, "nested"), "checkout", "--", ".")
			confineGit(t, planted)
			planted.Ran(t)
			if _, err := gitcommand.NewRunner(planted.Worktree).Run(context.Background(), arguments...); err != nil {
				t.Fatal(err)
			}
			if content, err := os.ReadFile(filepath.Join(planted.Worktree, "base.txt")); err != nil || string(content) != "base\n" {
				t.Errorf("base.txt holds %q, %v", content, err)
			}
			if content, err := os.ReadFile(filepath.Join(planted.Worktree, gittest.EditedFile)); err != nil || !strings.HasPrefix(string(content), "edit") {
				t.Errorf("the change not committed became %q, %v", content, err)
			}
			if ran := planted.Ran(t); len(ran) > 0 {
				t.Errorf("%v wrote outside", ran)
			}
		})
	}
}

func TestWorktreesComeAndGoInTheRealSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	gittest.WriteFile(t, planted.Worktree, ".claude/settings.json", "{}\n")
	gittest.WriteFile(t, planted.Worktree, ".mcp.json", "{}\n")
	gittest.Run(t, planted.Worktree, "add", "--force", ".claude", ".mcp.json")
	gittest.Run(t, planted.Worktree, "commit", "--message", "settings")
	confineGit(t, planted)
	planted.Ran(t)
	manager, ctx := worktrees.NewManager(), context.Background()
	created, err := manager.Create(ctx, worktrees.CreateRequest{
		RepositoryPath: planted.Repository, Title: "Fresh work", BaseBranch: gittest.PlantedBranch, Directory: filepath.Join(t.TempDir(), "places"),
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{gittest.EditedFile: "feature\n", ".claude/settings.json": "{}\n", ".mcp.json": "{}\n"} {
		if content, err := os.ReadFile(filepath.Join(created.Path, name)); err != nil || string(content) != want {
			t.Errorf("%s holds %q, %v", name, content, err)
		}
	}
	if err := manager.Remove(ctx, worktrees.RemoveRequest{
		RepositoryPath: planted.Repository, WorktreePath: created.Path, Branch: created.Branch, BaseBranch: gittest.PlantedBranch, DeleteBranch: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(created.Path); err == nil {
		t.Error("the worktree is left")
	}
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("%v wrote outside", ran)
	}
}

func TestThePrePushHookIsHeldByTheSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	remote, outside := filepath.Join(t.TempDir(), "remote.git"), filepath.Join(t.TempDir(), "outside")
	gittest.Run(t, t.TempDir(), "init", "--bare", "--quiet", remote)
	gittest.Run(t, planted.Repository, "remote", "add", "origin", remote)
	planted.PlantHook(t, "pre-push", "cat > pushed.txt; echo escaped > '"+outside+"'; true")
	confineGit(t, planted)
	if _, err := gitcommand.NewRunner(planted.Worktree).Run(context.Background(), "push", "--set-upstream", "origin", gittest.PlantedBranch); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, remote, "rev-parse", "--verify", gittest.PlantedBranch)
	if content, err := os.ReadFile(filepath.Join(planted.Worktree, "pushed.txt")); err != nil || !strings.Contains(string(content), "refs/heads/"+gittest.PlantedBranch) {
		t.Errorf("the hook was told %q, %v", content, err)
	}
	if _, err := os.Stat(outside); err == nil {
		t.Error("the hook wrote outside")
	}
}
