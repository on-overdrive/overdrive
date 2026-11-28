package sourcecontrol

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

// twoClones returns a bare origin and two clones of it on main.
func twoClones(t *testing.T) (string, string) {
	t.Helper()
	source := gittest.NewRepository(t)
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.Run(t, filepath.Dir(origin), "clone", "--quiet", "--bare", source, origin)
	mine := filepath.Join(t.TempDir(), "mine")
	theirs := filepath.Join(t.TempDir(), "theirs")
	for _, clone := range []string{mine, theirs} {
		gittest.Run(t, filepath.Dir(clone), "clone", "--quiet", origin, clone)
		gittest.Run(t, clone, "config", "user.email", "test@example.com")
		gittest.Run(t, clone, "config", "user.name", "Test")
	}
	return mine, theirs
}

func commitFile(t *testing.T, clone string, name string, content string) {
	t.Helper()
	gittest.WriteFile(t, clone, name, content)
	gittest.Run(t, clone, "add", name)
	gittest.Run(t, clone, "commit", "--quiet", "--message", "change "+name)
}

func TestFetchThenPullFastForwards(t *testing.T) {
	mine, theirs := twoClones(t)
	commitFile(t, theirs, "theirs.txt", "theirs\n")
	gittest.Run(t, theirs, "push", "--quiet")
	service := NewService(nil)

	if err := service.Fetch(mine); err != nil {
		t.Fatal(err)
	}
	if status, _ := service.Status(mine); status.Behind != 1 || status.Ahead != 0 {
		t.Fatalf("status after fetch = %+v", status)
	}
	if err := service.Pull(mine); err != nil {
		t.Fatal(err)
	}
	if status, _ := service.Status(mine); status.Behind != 0 {
		t.Fatalf("status after pull = %+v", status)
	}
}

func TestPullRefusesADivergedBranchAndRebaseReplaysIt(t *testing.T) {
	mine, theirs := twoClones(t)
	commitFile(t, theirs, "theirs.txt", "theirs\n")
	gittest.Run(t, theirs, "push", "--quiet")
	commitFile(t, mine, "mine.txt", "mine\n")
	service := NewService(nil)
	if err := service.Fetch(mine); err != nil {
		t.Fatal(err)
	}

	var failure *failures.Failure
	if err := service.Pull(mine); !errors.As(err, &failure) || failure.Kind != failures.KindConflict {
		t.Fatalf("pull of a diverged branch = %v", err)
	}
	gittest.WriteFile(t, mine, "README.md", "# uncommitted\n")
	if err := service.PullRebase(mine); err != nil {
		t.Fatal(err)
	}
	if status, _ := service.Status(mine); status.Ahead != 1 || status.Behind != 0 {
		t.Fatalf("status after rebase = %+v", status)
	}
	if diff := gittest.Run(t, mine, "diff", "--name-only"); strings.TrimSpace(diff) != "README.md" {
		t.Fatalf("uncommitted changes after rebase = %q", diff)
	}
}

func TestPullRebaseUndoesAConflictingRebase(t *testing.T) {
	mine, theirs := twoClones(t)
	commitFile(t, theirs, "README.md", "theirs\n")
	gittest.Run(t, theirs, "push", "--quiet")
	commitFile(t, mine, "README.md", "mine\n")
	service := NewService(nil)

	var failure *failures.Failure
	if err := service.PullRebase(mine); !errors.As(err, &failure) || failure.Kind != failures.KindConflict {
		t.Fatalf("conflicting rebase = %v", err)
	}
	if rebaseInProgress(mine) {
		t.Fatal("the rebase was left in progress")
	}
	if status, _ := service.Status(mine); status.Ahead != 1 || status.Behind != 1 {
		t.Fatalf("status after the undone rebase = %+v", status)
	}
}

func TestPullNeedsAnUpstream(t *testing.T) {
	if err := NewService(nil).Pull(gittest.NewRepository(t)); err == nil {
		t.Fatal("pull without upstream succeeded")
	}
}

func TestStatusTellsAGoneUpstream(t *testing.T) {
	status := parseBranchStatus("# branch.head feature\n# branch.upstream origin/feature\n")
	if !status.UpstreamGone {
		t.Fatalf("status = %+v", status)
	}
}

func TestFetchInterval(t *testing.T) {
	service := NewService(memorySettings{})
	if minutes := service.FetchInterval(); minutes != DefaultFetchIntervalMinutes {
		t.Fatalf("default interval = %d", minutes)
	}
	if err := service.SetFetchInterval(0); err != nil || service.FetchInterval() != 0 {
		t.Fatalf("interval turned off = %d, %v", service.FetchInterval(), err)
	}
	if err := service.SetFetchInterval(-1); err == nil {
		t.Fatal("a negative interval was accepted")
	}
}
