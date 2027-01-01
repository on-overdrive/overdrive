package gitcommand_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// cloneOf makes a remote with a few branches, and a repository that has it.
func cloneOf(t *testing.T, branches ...string) (repository string, remote string) {
	t.Helper()
	origin := gittest.NewRepository(t)
	for _, branch := range branches {
		gittest.Run(t, origin, "branch", branch)
	}
	folder := t.TempDir()
	remote, repository = filepath.Join(folder, "remote.git"), filepath.Join(folder, "clone")
	gittest.Run(t, folder, "clone", "--quiet", "--bare", origin, remote)
	gittest.Run(t, folder, "clone", "--quiet", remote, repository)
	gittest.Run(t, repository, "config", "user.name", "Ada")
	gittest.Run(t, repository, "config", "user.email", "ada@example.com")
	return repository, remote
}

// A branch may take the place of a folder of branches, and the other way.
func TestAFetchPrunesBeforeItAdds(t *testing.T) {
	repository, remote := cloneOf(t, "a", "b/c")
	gittest.Run(t, remote, "branch", "-D", "a", "b/c")
	gittest.Run(t, remote, "branch", "a/d", "main")
	gittest.Run(t, remote, "branch", "b", "main")
	gittest.Run(t, remote, "tag", "mark", "main")
	protect(t)
	run(t, repository, "fetch", "--prune", "--quiet")
	if got := run(t, repository, "for-each-ref", "--format=%(refname)"); got != strings.Join([]string{
		"refs/heads/main", "refs/remotes/origin/HEAD", "refs/remotes/origin/a/d", "refs/remotes/origin/b", "refs/remotes/origin/main", "refs/tags/mark",
	}, "\n") {
		t.Errorf("the references are\n%s", got)
	}
}

func TestAFetchWithNothingNewStartsNoSandbox(t *testing.T) {
	repository, _ := cloneOf(t)
	workplaces := confine(t, gittest.Sandbox{})
	run(t, repository, "fetch", "--prune", "--quiet")
	run(t, repository, "ls-remote", "--quiet", "origin")
	if len(*workplaces) != 0 {
		t.Errorf("%d sandboxes started", len(*workplaces))
	}
}

func TestAFetchLeavesTheRepositoryWhole(t *testing.T) {
	repository, remote := cloneOf(t)
	commit := ""
	for _, message := range []string{"one", "two"} {
		commit = strings.TrimSpace(gittest.Run(t, remote, "-c", "user.name=a", "-c", "user.email=b", "commit-tree", "-p", "main", "-m", message, "main^{tree}"))
		gittest.Run(t, remote, "update-ref", "refs/heads/main", commit)
	}
	folder := t.TempDir()
	gitcommand.Protect(&gitcommand.Protection{
		Folder: folder, TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Confine: func(gitcommand.Workplace) (gitcommand.Sandbox, error) { return gittest.Sandbox{}, nil },
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	run(t, repository, "fetch", "--quiet")
	run(t, repository, "merge", "--ff-only", "@{upstream}")
	gitcommand.Protect(nil)
	if got := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD")); got != commit {
		t.Errorf("the branch is at %q, want %q", got, commit)
	}
	gittest.Run(t, repository, "fsck", "--strict", "--full")
	if left, _ := filepath.Glob(filepath.Join(folder, "once-*")); len(left) != 0 {
		t.Errorf("%v is left", left)
	}
}

// The user may have settings for the repositories of one folder, such as the
// key of an account.
func TestTheSettingsOfTheUserForAFolderHold(t *testing.T) {
	repository, _ := cloneOf(t)
	resolved, err := filepath.EvalSymlinks(repository)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	gittest.WriteFile(t, folder, "work", "[url \"/nowhere/\"]\n\tinsteadOf = work:\n")
	gittest.WriteFile(t, folder, "configuration", "[includeIf \"gitdir:"+filepath.ToSlash(resolved)+"/\"]\n\tpath = work\n")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(folder, "configuration"))
	gittest.Run(t, repository, "config", "remote.origin.url", "work:project")
	protect(t)
	_, err = gitcommand.NewRunner(repository).Run(context.Background(), "fetch")
	if err == nil || !strings.Contains(err.Error(), "/nowhere/project") {
		t.Errorf("the fetch gave %v", err)
	}
}

// A lease may ask what the branch saw of the remote.
func TestAForcedPushKnowsTheHistoryOfTheBranch(t *testing.T) {
	repository, remote := cloneOf(t)
	gittest.Run(t, repository, "config", "push.useForceIfIncludes", "true")
	edit(t, repository, "one.txt", "one")
	protect(t)
	run(t, repository, "push", "--quiet")
	gittest.Run(t, repository, "commit", "--quiet", "--amend", "--message", "other")
	run(t, repository, "push", "--quiet", "--force-with-lease")
	if got, want := strings.TrimSpace(gittest.Run(t, remote, "rev-parse", "main")), run(t, repository, "rev-parse", "HEAD"); got != want {
		t.Errorf("the remote has %q, want %q", got, want)
	}
}

func TestAFetchLeavesACheckedOutBranchAlone(t *testing.T) {
	repository, remote := cloneOf(t)
	before := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "main"))
	commit := strings.TrimSpace(gittest.Run(t, remote, "-c", "user.name=a", "-c", "user.email=b", "commit-tree", "-p", "main", "-m", "far", "main^{tree}"))
	gittest.Run(t, remote, "update-ref", "refs/heads/main", commit)
	protect(t)
	if _, err := gitcommand.NewRunner(repository).Run(context.Background(), "fetch", "origin", "main:main"); err == nil {
		t.Error("the fetch changed the branch under its checkout")
	}
	if got := run(t, repository, "rev-parse", "main"); got != before {
		t.Errorf("the branch moved to %q", got)
	}
}

// What a read makes for itself stays out of the repository.
func TestReadsWriteNoObjectToTheRepository(t *testing.T) {
	repository := gittest.NewRepository(t)
	protect(t)
	made := run(t, repository, "commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", "trial")
	if got := run(t, repository, "log", "-1", "--format=%s", made); got != "trial" {
		t.Errorf("the next read finds %q", got)
	}
	if _, err := os.Stat(filepath.Join(repository, ".git", "objects", made[:2], made[2:])); err == nil {
		t.Error("the object is in the repository")
	}
}
