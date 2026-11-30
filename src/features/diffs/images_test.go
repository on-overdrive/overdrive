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

func TestReadImageVersionsRefusesOtherFiles(t *testing.T) {
	if _, err := ReadImageVersions(context.Background(), t.TempDir(), "notes.txt", "", false); err == nil {
		t.Fatal("read a text file as an image")
	}
}
