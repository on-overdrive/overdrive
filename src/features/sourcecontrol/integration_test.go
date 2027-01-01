package sourcecontrol

import (
	"errors"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// divergedBranches returns a repository on main with a feature branch: each
// added a file of its own since they parted.
func divergedBranches(t *testing.T, featureFile string, mainFile string) string {
	t.Helper()
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "switch", "--quiet", "--create", "feature")
	commitFile(t, repository, featureFile, "feature\n")
	gittest.Run(t, repository, "switch", "--quiet", "main")
	commitFile(t, repository, mainFile, "main\n")
	return repository
}

func TestMergeMergesABranchByName(t *testing.T) {
	repository := divergedBranches(t, "feature.txt", "main.txt")
	service := NewService(nil)

	if err := service.Merge(CommitActionRequest{WorktreePath: repository, Name: "feature"}); err != nil {
		t.Fatalf("Merge() error = %v", err)
	}
	subject := strings.TrimSpace(gittest.Run(t, repository, "log", "-1", "--format=%s"))
	if subject != "Merge branch 'feature'" {
		t.Fatalf("subject = %q", subject)
	}
	if _, err := run(repository, "cat-file", "-e", "HEAD:feature.txt"); err != nil {
		t.Fatal("feature.txt is not on main")
	}
}

func TestRebaseReplaysTheBranchOnACommit(t *testing.T) {
	repository := divergedBranches(t, "feature.txt", "main.txt")
	mainHead := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "main"))
	gittest.Run(t, repository, "switch", "--quiet", "feature")
	service := NewService(nil)

	if err := service.Rebase(CommitActionRequest{WorktreePath: repository, Hash: mainHead}); err != nil {
		t.Fatalf("Rebase() error = %v", err)
	}
	parent := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD~1"))
	if parent != mainHead {
		t.Fatalf("feature starts at %s, want %s", parent, mainHead)
	}
}

func TestMergeAndRebaseUndoConflicts(t *testing.T) {
	repository := divergedBranches(t, "README.md", "README.md")
	before := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD"))
	service := NewService(nil)
	request := CommitActionRequest{WorktreePath: repository, Name: "feature"}

	var failure *failures.Failure
	if err := service.Merge(request); !errors.As(err, &failure) || failure.Kind != failures.KindConflict {
		t.Fatalf("conflicting merge = %v", err)
	}
	if mergeInProgress(repository) {
		t.Fatal("the merge was left in progress")
	}
	if err := service.Rebase(request); !errors.As(err, &failure) || failure.Kind != failures.KindConflict {
		t.Fatalf("conflicting rebase = %v", err)
	}
	if rebaseInProgress(repository) {
		t.Fatal("the rebase was left in progress")
	}
	if after := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD")); after != before {
		t.Fatalf("HEAD moved from %s to %s", before, after)
	}
}

func TestIntegrationTargetRefusesOptionsAndUnknownBranches(t *testing.T) {
	repository := gittest.NewRepository(t)
	for _, name := range []string{"--hard", "missing"} {
		if _, err := integrationTarget(CommitActionRequest{WorktreePath: repository, Name: name}); err == nil {
			t.Fatalf("integrationTarget(%q) accepted it", name)
		}
	}
	if _, err := integrationTarget(CommitActionRequest{WorktreePath: repository, Hash: "HEAD"}); err == nil {
		t.Fatal("integrationTarget accepted a hash that is not one")
	}
}
