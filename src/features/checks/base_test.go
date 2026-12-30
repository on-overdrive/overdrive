package checks

import (
	"context"
	"fmt"
	"os/exec"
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
	configure(t, directory)
	gittest.Run(t, directory, "switch", "--quiet", "-c", "feature")
	commitFile(t, directory, "feature.txt", "feature\n")
	gittest.Run(t, directory, "push", "--quiet", "origin", "feature")

	gittest.Run(t, origin, "remote", "add", "origin", remote)
	commitFile(t, origin, "base.txt", "base\n")
	gittest.Run(t, origin, "push", "--quiet", "origin", "main")
	return forked{directory: directory, remote: remote}
}

// configure lets git commit there without the configuration of the user.
func configure(t *testing.T, directory string) {
	t.Helper()
	for name, value := range map[string]string{"user.name": "Test", "user.email": "test@example.com", "commit.gpgsign": "false"} {
		gittest.Run(t, directory, "config", name, value)
	}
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
	base, err := bringBase(context.Background(), directory, func() (Candidates, error) { return Candidates{Branches: candidates}, nil })
	if err != nil {
		t.Fatal(err)
	}
	return base
}

func TestTheLatestBaseComesIntoTheBranch(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	request.LatestBase, request.Bases = true, func() (Candidates, error) { return Candidates{Branches: []string{"main"}}, nil }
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
	t.Parallel()
	repository := newForked(t)
	outcome, err := Run(context.Background(), NewService(memorySettings{}), Request{
		ProjectID: "project", Directory: repository.directory, LatestBase: true, Bases: func() (Candidates, error) { return Candidates{Branches: []string{"main"}}, nil },
	})
	if err != nil || !outcome.Passed || outcome.Base.Result != BaseMerged || outcome.Base.Unpushed {
		t.Fatalf("outcome = %+v, %v", outcome, err)
	}
}

func TestABaseDeletedOnTheRemoteIsNoBaseAnyMore(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	directory := repository.directory
	gittest.Run(t, directory, "push", "--quiet", "origin", "origin/main:refs/heads/tracked", "origin/main:refs/heads/pruned")
	gittest.Run(t, directory, "fetch", "--quiet")
	gittest.Run(t, directory, "branch", "--quiet", "pruned", "origin/pruned")
	for _, name := range []string{"tracked", "pruned"} {
		gittest.Run(t, repository.remote, "update-ref", "-d", "refs/heads/"+name)
	}
	gittest.Run(t, directory, "update-ref", "-d", "refs/remotes/origin/pruned")
	gittest.Run(t, directory, "branch", "--quiet", "private", "HEAD")
	if base := bring(t, directory, "origin/HEAD", "origin/tracked", "pruned", "main"); base.Branch != "origin/main" || base.Result != BaseMerged {
		t.Fatalf("base = %+v, want the next one", base)
	}
	if base := bring(t, directory, "private"); base.Branch != "private" {
		t.Fatalf("base = %+v, want a branch never pushed", base)
	}
}

func TestTheBaseIsTheBranchRatherThanATagOfItsName(t *testing.T) {
	t.Parallel()
	directory := gittest.NewRepository(t)
	configure(t, directory)
	gittest.Run(t, directory, "tag", "main")
	gittest.Run(t, directory, "switch", "--quiet", "-c", "feature")
	commitFile(t, directory, "feature.txt", "feature\n")
	gittest.Run(t, directory, "switch", "--quiet", "main")
	commitFile(t, directory, "base.txt", "base\n")
	gittest.Run(t, directory, "switch", "--quiet", "feature")
	if base := bring(t, directory, "main"); base.Result != BaseMerged {
		t.Fatalf("base = %+v", base)
	}
	gittest.Run(t, directory, "cat-file", "-e", "HEAD:base.txt")
	if message := gittest.Run(t, directory, "log", "-1", "--format=%s"); !strings.Contains(message, "main") || strings.Contains(message, "refs/") {
		t.Fatalf("message = %q", message)
	}
}

func TestAnOperationUnderWayKeepsTheBaseOut(t *testing.T) {
	t.Parallel()
	for _, operation := range []string{"rebase", "merge"} {
		repository := newForked(t)
		commitFile(t, repository.directory, "base.txt", "another base\n")
		gittest.Run(t, repository.directory, "fetch", "--quiet")
		command := exec.Command("git", operation, "origin/main")
		command.Dir = repository.directory
		if err := command.Run(); err == nil {
			t.Fatalf("the %s met no conflict", operation)
		}
		if base := bring(t, repository.directory, "main"); base.Result != BaseBlocked {
			t.Fatalf("base = %+v during a %s", base, operation)
		}
	}
}

func TestTheBaseComesInWhateverTheConfiguration(t *testing.T) {
	t.Parallel()
	for _, setting := range []string{"only", "false"} {
		repository := newForked(t)
		gittest.Run(t, repository.directory, "config", "merge.ff", setting)
		if base := bring(t, repository.directory, "main"); base.Result != BaseMerged {
			t.Fatalf("base = %+v with merge.ff=%s", base, setting)
		}
	}
}

func TestAMergeWhoseChecksDidNotEndIsNotForgotten(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	bring(t, repository.directory, "main")
	again := bring(t, repository.directory, "main")
	if again.Result != BaseMerged || !again.Unpushed {
		t.Fatalf("base = %+v, want the merge told of", again)
	}
	again.publish(context.Background(), repository.directory)
	if again.Unpushed || head(t, repository.remote, "feature") != head(t, repository.directory, "HEAD") {
		t.Fatalf("base = %+v, want the merge pushed", again)
	}
	if last := bring(t, repository.directory, "main"); last.Result != BaseUpToDate {
		t.Fatalf("base = %+v, want nothing more to tell", last)
	}

	// The commit under the merge is the agent's to push.
	repository = newForked(t)
	commitFile(t, repository.directory, "private.txt", "not pushed\n")
	before := head(t, repository.remote, "feature")
	bring(t, repository.directory, "main")
	again = bring(t, repository.directory, "main")
	again.publish(context.Background(), repository.directory)
	if !again.Unpushed || head(t, repository.remote, "feature") != before {
		t.Fatalf("base = %+v, want nothing pushed", again)
	}
}

func TestAMergeOfTheAgentIsNotPushedForIt(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	gittest.Run(t, repository.directory, "fetch", "--quiet")
	gittest.Run(t, repository.directory, "merge", "--quiet", "--no-edit", "origin/main")
	if base := bring(t, repository.directory, "main"); base.Result != BaseUpToDate || base.Unpushed {
		t.Fatalf("base = %+v", base)
	}
}

func TestNothingIsMergedWithoutKnowingTheTarget(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	before := head(t, repository.directory, "HEAD")
	outcome, err := Run(context.Background(), NewService(memorySettings{}), Request{
		ProjectID: "project", Directory: repository.directory, LatestBase: true,
		Bases: func() (Candidates, error) { return Candidates{}, fmt.Errorf("%w: no network", ErrUnknownTarget) },
	})
	if err != nil || outcome.Passed || outcome.Base.Result != BaseUnknown || head(t, repository.directory, "HEAD") != before {
		t.Fatalf("outcome = %+v, %v", outcome, err)
	}
}

func TestALocalBaseMayTrackAnotherBranch(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	gittest.Run(t, repository.directory, "switch", "--quiet", "-c", "integration", "origin/main")
	commitFile(t, repository.directory, "integration.txt", "not pushed\n")
	gittest.Run(t, repository.directory, "switch", "--quiet", "feature")
	if base := bring(t, repository.directory, "integration", "main"); base.Branch != "integration" {
		t.Fatalf("base = %+v, want the branch never pushed", base)
	}
}

// brought runs the base step to its end, as a stage without checks does.
func brought(t *testing.T, directory string) Base {
	t.Helper()
	outcome, err := Run(context.Background(), NewService(memorySettings{}), Request{
		ProjectID: "project", Directory: directory, LatestBase: true,
		Bases: func() (Candidates, error) { return Candidates{Branches: []string{"main"}}, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return outcome.Base
}

func TestAMergeIsToldOfOnce(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	gittest.Run(t, repository.remote, "update-ref", "-d", "refs/heads/feature")
	if base := brought(t, repository.directory); base.Result != BaseMerged || !base.Unpushed {
		t.Fatalf("base = %+v", base)
	}
	if base := brought(t, repository.directory); base.Result != BaseUpToDate || base.Unpushed {
		t.Fatalf("base = %+v, want nothing told again", base)
	}
}

func TestAMergeWaitsForItsRemoteToBeToldOf(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	bring(t, repository.directory, "main")
	address := strings.TrimSpace(gittest.Run(t, repository.directory, "remote", "get-url", "origin"))
	gittest.Run(t, repository.directory, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "unreachable"))
	if base := brought(t, repository.directory); base.Result != BaseUpToDate || base.Unpushed {
		t.Fatalf("base = %+v, want nothing claimed of a remote that does not answer", base)
	}
	gittest.Run(t, repository.directory, "remote", "set-url", "origin", address)
	if base := brought(t, repository.directory); base.Result != BaseMerged || base.Unpushed {
		t.Fatalf("base = %+v, want the merge told of and pushed", base)
	}
}

func TestTheTargetOfAPullRequestHasToBeFound(t *testing.T) {
	t.Parallel()
	repository := newForked(t)
	for required, want := range map[bool]BaseResult{true: BaseUnknown, false: ""} {
		base, err := bringBase(context.Background(), repository.directory, func() (Candidates, error) {
			return Candidates{Branches: []string{"release-2"}, Required: required}, nil
		})
		if err != nil || base.Result != want {
			t.Fatalf("required %v: base = %+v, %v", required, base, err)
		}
	}
}
