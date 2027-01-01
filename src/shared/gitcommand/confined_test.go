package gitcommand_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// confine protects every folder, with a sandbox for what writes files.
func confine(t *testing.T, sandbox gittest.Sandbox) *[]gitcommand.Workplace {
	t.Helper()
	workplaces := &[]gitcommand.Workplace{}
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Confine: func(workplace gitcommand.Workplace) (gitcommand.Sandbox, error) {
			*workplaces = append(*workplaces, workplace)
			return sandbox, nil
		},
		Guarded: []string{".claude/settings.json"},
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	return workplaces
}

// onlyConfined reports the programs that ran outside the sandbox.
func onlyConfined(t *testing.T, ran []string) {
	t.Helper()
	for _, name := range ran {
		if !strings.HasSuffix(name, gittest.Confined("")) {
			t.Errorf("%s ran outside the sandbox", name)
		}
	}
}

func TestWhatWritesFilesRunsInTheSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	// An edit of the nested repository would stop a rebase before it starts.
	nested := filepath.Join(planted.Worktree, "nested")
	start := strings.TrimSpace(gittest.Run(t, planted.Worktree, "rev-parse", "HEAD"))
	for _, step := range []struct {
		arguments []string
		runs      string
	}{
		{[]string{"add", "--all", "--", gittest.EditedFile}, "filter"},
		{[]string{"reset", "--quiet", "--", gittest.EditedFile}, "hook"},
		{[]string{"checkout", "--", gittest.EditedFile}, "filter"},
		{[]string{"commit", "--all", "--message", "more"}, "filter"},
		{[]string{"stash", "push"}, "filter"},
		{[]string{"switch", "--discard-changes", gittest.PlantedBranch}, "hook"},
		{[]string{"-c", "core.editor=true", "cherry-pick", gittest.RivalBranch}, "merge-driver"},
		{[]string{"merge", "--no-edit", "--autostash", gittest.RivalBranch}, "merge-driver"},
		{[]string{"rebase", "--autostash", gittest.RivalBranch}, "filter"},
	} {
		t.Run(strings.Join(step.arguments, " "), func(t *testing.T) {
			gitcommand.Protect(nil)
			gittest.Run(t, planted.Worktree, "-c", "core.hooksPath=/dev/null", "reset", "--quiet", "--hard", start)
			planted.Edit(t)
			gittest.Run(t, nested, "checkout", "--", ".")
			confine(t, gittest.Sandbox{})
			planted.Ran(t)
			_, _ = gitcommand.NewRunner(planted.Worktree).Run(context.Background(), step.arguments...)
			ran := planted.Ran(t)
			if !slices.Contains(ran, gittest.Confined(step.runs)) {
				t.Errorf("git ran %v, not %s: the test proves nothing", ran, step.runs)
			}
			onlyConfined(t, ran)
			gitcommand.Protect(nil)
			for _, operation := range []string{"merge", "rebase", "cherry-pick"} {
				_, _ = gitcommand.NewRunner(planted.Worktree).Run(context.Background(), operation, "--abort")
			}
		})
	}
}

func TestACommandIsConfinedToItsCheckout(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	workplaces := confine(t, gittest.Sandbox{})
	gittest.WriteFile(t, planted.Worktree, "folder/new.txt", "new\n")
	run(t, filepath.Join(planted.Worktree, "folder"), "add", "new.txt")
	if len(*workplaces) != 1 {
		t.Fatalf("workplaces = %+v", *workplaces)
	}
	got := (*workplaces)[0]
	if got.Directory != planted.Worktree || got.Target != "" || got.TemporaryFolder == "" {
		t.Errorf("workplace = %+v", got)
	}
	if _, err := os.Stat(got.TemporaryFolder); err == nil {
		t.Error("the temporary folder is left")
	}
}

func TestNothingRunsWhenTheSandboxCannotStart(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	reason := errors.New("no sandbox here")
	for name, prepare := range map[string]func(){
		"it does not start": func() { confine(t, gittest.Sandbox{Unavailable: reason}) },
		"there is none": func() {
			gitcommand.Protect(&gitcommand.Protection{
				Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
			})
		},
	} {
		prepare()
		planted.Edit(t)
		planted.Ran(t)
		for _, arguments := range [][]string{{"add", "--all"}, {"commit", "--all", "--message", "more"}, {"merge", "main"}} {
			_, err := gitcommand.NewRunner(planted.Worktree).Run(context.Background(), arguments...)
			var unavailable *gitcommand.SandboxError
			if !errors.As(err, &unavailable) {
				t.Errorf("%s: git %v gave %v", name, arguments, err)
			}
		}
		if ran := planted.Ran(t); len(ran) > 0 {
			t.Errorf("%s: git ran %v", name, ran)
		}
	}
}

func TestAHookThatFailsIsNamed(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	confine(t, gittest.Sandbox{})
	planted.PlantHook(t, "pre-commit", "echo 'line 3: missing semicolon'; exit 1")
	runner := gitcommand.NewRunner(planted.Worktree)
	_, err := runner.Run(context.Background(), "commit", "--all", "--message", "more")
	var failure *gitcommand.HookError
	if !errors.As(err, &failure) || failure.Hook != "pre-commit" || !strings.Contains(failure.Error(), "missing semicolon") {
		t.Fatalf("error = %#v", err)
	}
	onlyConfined(t, planted.Ran(t))

	// What fails for another reason blames no hook.
	planted.PlantHook(t, "pre-commit", "true")
	_, err = runner.Run(context.Background(), "merge", "nowhere")
	if err == nil || errors.As(err, &failure) && failure.Hook == "" {
		t.Errorf("error = %v", err)
	}
	var commandError *gitcommand.CommandError
	if !errors.As(err, &commandError) || !slices.Equal(commandError.Arguments, []string{"merge", "nowhere"}) {
		t.Errorf("error = %#v", err)
	}
}

// Skipping the hooks and running free are not the same: an agent may have left
// links where the commit is written.
func TestACommitWithoutHooksIsConfinedToo(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	workplaces := confine(t, gittest.Sandbox{})
	planted.PlantHook(t, "pre-commit", "exit 1")
	run(t, planted.Worktree, "add", gittest.EditedFile)
	planted.Ran(t)
	*workplaces = nil
	commit := func() error {
		_, err := gitcommand.NewRunner(planted.Worktree).WithoutHooks().RunWithInput(
			context.Background(), strings.NewReader("more\n"), "commit", "--allow-empty", "--file", "-", "--cleanup=strip")
		return err
	}
	if err := commit(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(gittest.Run(t, planted.Worktree, "log", "-1", "--format=%s", "--no-show-signature")); got != "more" {
		t.Errorf("the last commit is %q", got)
	}
	if len(*workplaces) == 0 {
		t.Error("the commit ran outside the sandbox")
	}
	planted.Ran(t)
	before := run(t, planted.Worktree, "rev-parse", "HEAD")
	confine(t, gittest.Sandbox{Unavailable: errors.New("no sandbox here")})
	var unavailable *gitcommand.SandboxError
	if err := commit(); !errors.As(err, &unavailable) {
		t.Errorf("without a sandbox, the commit gave %v", err)
	}
	if got := run(t, planted.Worktree, "rev-parse", "HEAD"); got != before {
		t.Error("the commit was made without a sandbox")
	}
}

// Only what changes the configuration or the list of worktrees may write them.
func TestOnlyAdministrationOpensTheConfiguration(t *testing.T) {
	repository := gittest.NewRepository(t)
	workplaces := confine(t, gittest.Sandbox{})
	for _, step := range []struct {
		administers bool
		arguments   []string
	}{
		{true, []string{"branch", "new", "HEAD"}},
		{true, []string{"worktree", "prune"}},
		{true, []string{"config", "user.name", "Ada"}},
		{false, []string{"tag", "mark", "HEAD"}},
		{false, []string{"update-ref", "refs/heads/other", "HEAD"}},
		{false, []string{"symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main"}},
		{false, []string{"switch", "--quiet", "new"}},
		{false, []string{"commit", "--allow-empty", "--message", "more"}},
	} {
		*workplaces = nil
		run(t, repository, step.arguments...)
		if len(*workplaces) != 1 || (*workplaces)[0].Administers != step.administers {
			t.Errorf("git %v worked with %+v", step.arguments, *workplaces)
		}
	}
	*workplaces = nil
	for _, arguments := range [][]string{{"branch", "--show-current"}, {"symbolic-ref", "--short", "HEAD"}, {"config", "--get", "user.name"}, {"worktree", "list"}, {"remote"}} {
		run(t, repository, arguments...)
	}
	if len(*workplaces) != 0 {
		t.Errorf("looking started %d sandboxes", len(*workplaces))
	}
}

func TestAPullHasToBeSplit(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	confine(t, gittest.Sandbox{})
	if _, err := gitcommand.NewRunner(planted.Worktree).Run(context.Background(), "pull", "--ff-only"); err == nil {
		t.Error("a pull both reaches the remote and writes files: it cannot be protected at once")
	}
}

// A new worktree gets the files that name programs as they were committed,
// before any filter of the repository runs there.
func TestANewWorktreeIsCheckedOutInTheSandbox(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	gittest.WriteFile(t, planted.Worktree, ".claude/settings.json", "{}\n")
	gittest.WriteFile(t, planted.Worktree, ".gitattributes", "* filter=planted\n")
	gittest.Run(t, planted.Worktree, "add", "--force", ".claude", ".gitattributes")
	gittest.Run(t, planted.Worktree, "commit", "--message", "settings")
	place := filepath.Join(t.TempDir(), "place")
	workplaces := confine(t, gittest.Sandbox{})
	planted.Ran(t)
	ctx := context.Background()
	if _, err := gitcommand.NewRunner(planted.Repository).WithoutHooks().Writing(place).Run(ctx, "worktree", "add", "--no-checkout", "--no-track", "-b", "fresh", place, gittest.PlantedBranch); err != nil {
		t.Fatal(err)
	}
	if got := (*workplaces)[0]; got.Target != place {
		t.Errorf("workplace = %+v", got)
	}
	if err := gitcommand.NewRunner(place).CheckOut(ctx); err != nil {
		t.Fatal(err)
	}
	ran := planted.Ran(t)
	if !slices.Contains(ran, gittest.Confined("filter")) {
		t.Errorf("git ran %v: the test proves nothing", ran)
	}
	onlyConfined(t, ran)
	for name, want := range map[string]string{gittest.EditedFile: "feature\n", ".claude/settings.json": "{}\n"} {
		if got, err := os.ReadFile(filepath.Join(place, name)); err != nil || string(got) != want {
			t.Errorf("%s holds %q, %v", name, got, err)
		}
	}
	gitcommand.Protect(nil)
	if got := gittest.Run(t, place, "-c", "core.fsmonitor=false", "status", "--porcelain", "--ignore-submodules=all"); got != "" {
		t.Errorf("the new worktree has changes: %q", got)
	}
}
