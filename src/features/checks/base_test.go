package checks

import (
	"context"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// forked is a clone on the branch “feature”, pushed, while “main” went on both
// changing its file and adding another one.
type forked struct {
	directory string
	remote    string
}

func newForked(t *testing.T) forked {
	t.Helper()
	origin := gittest.NewRepository(t)
	remote := filepath.Join(t.TempDir(), "remote.git")
	gittest.Run(t, origin, "clone", "--quiet", "--bare", origin, remote)
	directory := filepath.Join(t.TempDir(), "clone")
	gittest.Run(t, origin, "clone", "--quiet", remote, directory)
	for name, value := range map[string]string{"user.name": "Test", "user.email": "test@example.com", "commit.gpgsign": "false"} {
		gittest.Run(t, directory, "config", name, value)
	}
	gittest.Run(t, directory, "switch", "--quiet", "-c", "feature")
	commitFile(t, directory, "feature.txt", "feature\n")
	gittest.Run(t, directory, "push", "--quiet", "origin", "feature")

	gittest.Run(t, origin, "remote", "add", "origin", remote)
	commitFile(t, origin, "base.txt", "base\n")
	gittest.Run(t, origin, "push", "--quiet", "origin", "main")
	return forked{directory: directory, remote: remote}
}

func commitFile(t *testing.T, directory string, name string, content string) {
	t.Helper()
	gittest.WriteFile(t, directory, name, content)
	gittest.Run(t, directory, "add", name)
	gittest.Run(t, directory, "commit", "--quiet", "-m", "change "+name)
}

func head(t *testing.T, directory string, reference string) string {
	t.Helper()
	return strings.TrimSpace(gittest.Run(t, directory, "rev-parse", reference))
}

func bring(t *testing.T, directory string, candidates ...string) Base {
	t.Helper()
	base, err := bringBase(context.Background(), directory, candidates)
	if err != nil {
		t.Fatal(err)
	}
	return base
}

func TestTheLatestBaseComesIntoTheBranch(t *testing.T) {
	repository := newForked(t)
	base := bring(t, repository.directory, "", "feature", "gone", "main")
	if base.Result != BaseMerged || base.Branch != "origin/main" || base.Stale || !base.Unpushed {
		t.Fatalf("base = %+v", base)
	}
	gittest.Run(t, repository.directory, "cat-file", "-e", "HEAD:base.txt")

	base.publish(context.Background(), repository.directory)
	if base.Unpushed || head(t, repository.remote, "feature") != head(t, repository.directory, "HEAD") {
		t.Fatalf("base = %+v, want the merge pushed", base)
	}
	if again := bring(t, repository.directory, "origin/main"); again.Result != BaseUpToDate {
		t.Fatalf("base = %+v, want it up to date", again)
	}
}

func TestAMergeIsPushedOnlyOverAPushedBranch(t *testing.T) {
	repository := newForked(t)
	commitFile(t, repository.directory, "private.txt", "not pushed\n")
	before := head(t, repository.remote, "feature")
	base := bring(t, repository.directory, "main")
	base.publish(context.Background(), repository.directory)
	if !base.Unpushed || head(t, repository.remote, "feature") != before {
		t.Fatalf("base = %+v, want nothing pushed", base)
	}
}

func TestAConflictingBaseLeavesTheBranchAsItWas(t *testing.T) {
	repository := newForked(t)
	commitFile(t, repository.directory, "base.txt", "another base\n")
	before := head(t, repository.directory, "HEAD")
	base := bring(t, repository.directory, "main")
	if base.Result != BaseConflicts || !slices.Equal(base.Files, []string{"base.txt"}) {
		t.Fatalf("base = %+v", base)
	}
	if status := gittest.Run(t, repository.directory, "status", "--porcelain"); status != "" || head(t, repository.directory, "HEAD") != before {
		t.Fatalf("status = %q, want the merge undone", status)
	}
}

func TestUncommittedChangesKeepTheBaseOut(t *testing.T) {
	repository := newForked(t)
	gittest.WriteFile(t, repository.directory, "feature.txt", "changed\n")
	if base := bring(t, repository.directory, "main"); base.Result != BaseBlocked {
		t.Fatalf("base = %+v", base)
	}
	// A new file is in nobody's way.
	gittest.Run(t, repository.directory, "checkout", "--quiet", "feature.txt")
	gittest.WriteFile(t, repository.directory, "draft.txt", "draft\n")
	if base := bring(t, repository.directory, "main"); base.Result != BaseMerged {
		t.Fatalf("base = %+v", base)
	}
}

func TestABaseWithoutItsRemoteIsTheOneHere(t *testing.T) {
	repository := newForked(t)
	gittest.Run(t, repository.directory, "fetch", "--quiet")
	gittest.Run(t, repository.directory, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "unreachable"))
	base := bring(t, repository.directory, "main")
	if base.Result != BaseMerged || !base.Stale {
		t.Fatalf("base = %+v, want the last copy known", base)
	}

	local := gittest.NewRepository(t)
	gittest.Run(t, local, "switch", "--quiet", "-c", "feature")
	if base := bring(t, local, "main"); base.Result != BaseUpToDate || base.Branch != "main" || base.Stale {
		t.Fatalf("base = %+v, want the local branch", base)
	}
	if base := bring(t, local, "feature", "gone"); base.Result != "" {
		t.Fatalf("base = %+v, want none", base)
	}
}

// Each branch passes alone, and they merge without a conflict.
func TestTheChecksRunOnTheMergedWork(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	repository := newForked(t)
	service := NewService(memorySettings{})
	if err := service.Save("project", "! (test -f feature.txt && test -f base.txt)"); err != nil {
		t.Fatal(err)
	}
	request := Request{ProjectID: "project", Directory: repository.directory, Command: true}
	if outcome, err := Run(context.Background(), service, request); err != nil || !outcome.Passed {
		t.Fatalf("outcome = %+v, %v, want the branch alone to pass", outcome, err)
	}
	request.LatestBase, request.Bases = true, func() []string { return []string{"main"} }
	before := head(t, repository.remote, "feature")
	outcome, err := Run(context.Background(), service, request)
	if err != nil || outcome.Passed || outcome.Changed || outcome.Base.Result != BaseMerged {
		t.Fatalf("outcome = %+v, %v, want both together to fail", outcome, err)
	}
	if head(t, repository.remote, "feature") != before {
		t.Fatal("a merge that fails its checks was pushed")
	}
}

func TestTheBaseNeedsNoCommand(t *testing.T) {
	repository := newForked(t)
	outcome, err := Run(context.Background(), NewService(memorySettings{}), Request{
		ProjectID: "project", Directory: repository.directory, LatestBase: true, Bases: func() []string { return []string{"main"} },
	})
	if err != nil || !outcome.Passed || outcome.Base.Result != BaseMerged || outcome.Base.Unpushed {
		t.Fatalf("outcome = %+v, %v", outcome, err)
	}
}
