package diffs

import (
	"context"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

const pngPrefix = "data:image/png;base64,"

func TestReadImageVersionsOfStagedAndUnstagedChanges(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "logo.png", "committed")
	gittest.Run(t, repository, "add", "logo.png")
	gittest.Run(t, repository, "commit", "--message", "add logo")
	gittest.WriteFile(t, repository, "logo.png", "staged")
	gittest.Run(t, repository, "add", "logo.png")
	gittest.WriteFile(t, repository, "logo.png", "worktree")

	staged, err := ReadImageVersions(context.Background(), repository, "logo.png", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if staged.Before != pngPrefix+"Y29tbWl0dGVk" || staged.After != pngPrefix+"c3RhZ2Vk" {
		t.Fatalf("staged versions = %+v", staged)
	}

	unstaged, err := ReadImageVersions(context.Background(), repository, "logo.png", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if unstaged.Before != pngPrefix+"c3RhZ2Vk" || unstaged.After != pngPrefix+"d29ya3RyZWU=" {
		t.Fatalf("unstaged versions = %+v", unstaged)
	}
}

func TestReadImageVersionsLeavesMissingSidesEmpty(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "new.jpg", "fresh")

	versions, err := ReadImageVersions(context.Background(), repository, "new.jpg", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if versions.Before != "" || !strings.HasPrefix(versions.After, "data:image/jpeg;base64,") {
		t.Fatalf("untracked versions = %+v", versions)
	}
}

func TestReadImageVersionsAgainstBaseComparesTheWorktreeWithTheMergeBase(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "logo.png", "committed")
	gittest.Run(t, repository, "add", "logo.png")
	gittest.Run(t, repository, "commit", "--message", "add logo")
	base := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD"))
	gittest.WriteFile(t, repository, "logo.png", "branch")
	gittest.Run(t, repository, "commit", "--all", "--message", "change logo")
	gittest.WriteFile(t, repository, "logo.png", "worktree")
	gittest.WriteFile(t, repository, "new.png", "fresh")

	changed, err := ReadImageVersionsAgainstBase(context.Background(), repository, base, "logo.png", "")
	if err != nil {
		t.Fatal(err)
	}
	if changed.Before != pngPrefix+"Y29tbWl0dGVk" || changed.After != pngPrefix+"d29ya3RyZWU=" {
		t.Fatalf("changed versions = %+v", changed)
	}

	untracked, err := ReadImageVersionsAgainstBase(context.Background(), repository, base, "new.png", "")
	if err != nil {
		t.Fatal(err)
	}
	if untracked.Before != "" || untracked.After != pngPrefix+"ZnJlc2g=" {
		t.Fatalf("untracked versions = %+v", untracked)
	}
}

func TestReadImageVersionsRefusesOtherFiles(t *testing.T) {
	if _, err := ReadImageVersions(context.Background(), t.TempDir(), "notes.txt", "", false); err == nil {
		t.Fatal("read a text file as an image")
	}
}
