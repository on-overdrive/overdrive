package babysitter

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// remoteSetup is a bare origin, a clone working on a feature branch pushed
// to it, and another clone that moves main.
type remoteSetup struct {
	origin, worktree, other string
}

func newRemoteSetup(t *testing.T) remoteSetup {
	t.Helper()
	// The git the babysitter runs reads the environment, not the test helper's.
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, variable := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(variable, "Test")
	}
	for _, variable := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(variable, "test@example.com")
	}
	seed := gittest.NewRepository(t)
	parent := filepath.Dir(seed)
	setup := remoteSetup{
		origin:   filepath.Join(parent, "origin.git"),
		worktree: filepath.Join(parent, "worktree"),
		other:    filepath.Join(parent, "other"),
	}
	gittest.Run(t, parent, "clone", "--bare", "--quiet", seed, setup.origin)
	gittest.Run(t, parent, "clone", "--quiet", setup.origin, setup.worktree)
	gittest.Run(t, parent, "clone", "--quiet", setup.origin, setup.other)

	gittest.Run(t, setup.worktree, "switch", "--quiet", "-c", "feature")
	commit(t, setup.worktree, "feature.txt", "feature\n", "add the feature")
	gittest.Run(t, setup.worktree, "push", "--quiet", "-u", "origin", "feature")
	return setup
}

func commit(t *testing.T, directory string, file string, content string, message string) {
	t.Helper()
	gittest.WriteFile(t, directory, file, content)
	gittest.Run(t, directory, "add", file)
	gittest.Run(t, directory, "commit", "--quiet", "--message", message)
}

// moveMain pushes a commit to main from the other clone.
func (setup remoteSetup) moveMain(t *testing.T, file string, content string) {
	t.Helper()
	commit(t, setup.other, file, content, "change "+file+" on main")
	gittest.Run(t, setup.other, "push", "--quiet", "origin", "main")
}

func revision(t *testing.T, directory string, reference string) string {
	t.Helper()
	return strings.TrimSpace(gittest.Run(t, directory, "rev-parse", reference))
}

func TestRebaseIsUpToDateWhenTheBaseDidNotMove(t *testing.T) {
	setup := newRemoteSetup(t)
	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	if err != nil || result.outcome != rebaseUpToDate {
		t.Fatalf("result = %+v, %v", result, err)
	}
}

func TestRebaseOntoAMovedBasePushesWithALease(t *testing.T) {
	setup := newRemoteSetup(t)
	setup.moveMain(t, "main.txt", "main\n")

	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	if err != nil || result.outcome != rebaseDone {
		t.Fatalf("result = %+v, %v", result, err)
	}
	pushed := revision(t, setup.origin, "refs/heads/feature")
	if pushed != revision(t, setup.worktree, "HEAD") {
		t.Fatal("the rebased branch was not pushed")
	}
	gittest.Run(t, setup.origin, "merge-base", "--is-ancestor", "refs/heads/main", "refs/heads/feature")
}

func TestRebaseConflictsAreAbortedAndListed(t *testing.T) {
	setup := newRemoteSetup(t)
	setup.moveMain(t, "feature.txt", "main's own version\n")
	before := revision(t, setup.worktree, "HEAD")

	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	if err != nil || result.outcome != rebaseConflicts {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if len(result.files) != 1 || result.files[0] != "feature.txt" {
		t.Fatalf("conflicting files = %v", result.files)
	}
	if revision(t, setup.worktree, "HEAD") != before || revision(t, setup.origin, "refs/heads/feature") != before {
		t.Fatal("an aborted rebase changed the branch")
	}
	if status := gittest.Run(t, setup.worktree, "status", "--porcelain"); status != "" {
		t.Fatalf("the worktree is left with %q", status)
	}
}

func TestRebaseLeavesUncommittedChangesAlone(t *testing.T) {
	setup := newRemoteSetup(t)
	setup.moveMain(t, "main.txt", "main\n")
	gittest.WriteFile(t, setup.worktree, "feature.txt", "work in progress\n")

	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	if err != nil || result.outcome != rebaseSkipped || !strings.Contains(result.reason, "uncommitted") {
		t.Fatalf("result = %+v, %v", result, err)
	}
}

func TestRebaseNeverDropsCommitsPushedFromElsewhere(t *testing.T) {
	setup := newRemoteSetup(t)
	gittest.Run(t, setup.other, "fetch", "--quiet", "origin")
	gittest.Run(t, setup.other, "switch", "--quiet", "feature")
	commit(t, setup.other, "reviewer.txt", "fix\n", "a fix pushed by someone else")
	gittest.Run(t, setup.other, "push", "--quiet", "origin", "feature")
	gittest.Run(t, setup.other, "switch", "--quiet", "main")
	setup.moveMain(t, "main.txt", "main\n")
	pushed := revision(t, setup.origin, "refs/heads/feature")

	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	if err != nil || result.outcome != rebaseSkipped {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if revision(t, setup.origin, "refs/heads/feature") != pushed {
		t.Fatal("the commits pushed from elsewhere were overwritten")
	}
}

func TestRebaseLeavesCommitsNotPushedYetToTheAgent(t *testing.T) {
	setup := newRemoteSetup(t)
	setup.moveMain(t, "main.txt", "main\n")
	commit(t, setup.worktree, "draft.txt", "draft\n", "not pushed yet")
	pushed := revision(t, setup.origin, "refs/heads/feature")

	result, err := rebaseOntoBase(setup.worktree, "feature", "main")
	if err != nil || result.outcome != rebaseSkipped {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if revision(t, setup.origin, "refs/heads/feature") != pushed {
		t.Fatal("a commit not pushed yet was published")
	}
}
