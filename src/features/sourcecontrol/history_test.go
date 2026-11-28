package sourcecontrol

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestHistoryShowsTheBranchAndItsBase(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "a.txt", "a\n")
	gittest.Run(t, repository, "add", ".")
	gittest.Run(t, repository, "commit", "--message", "first")
	base := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "--abbrev-ref", "HEAD"))
	gittest.Run(t, repository, "switch", "--create", "feature")
	gittest.WriteFile(t, repository, "b.txt", "b\n")
	gittest.Run(t, repository, "add", ".")
	gittest.Run(t, repository, "commit", "--message", "on feature")
	gittest.Run(t, repository, "switch", base)
	gittest.WriteFile(t, repository, "c.txt", "c\n")
	gittest.Run(t, repository, "add", ".")
	gittest.Run(t, repository, "commit", "--message", "on base")
	gittest.Run(t, repository, "switch", "feature")

	commits, err := NewService(nil).History(HistoryRequest{WorktreePath: repository, BaseBranch: base})
	if err != nil {
		t.Fatal(err)
	}
	subjects := map[string]Commit{}
	for _, commit := range commits {
		subjects[commit.Subject] = commit
	}
	if len(commits) != 4 || subjects["first"].Hash == "" || subjects["on feature"].Hash == "" || subjects["on base"].Hash == "" {
		t.Fatalf("commits = %+v", commits)
	}
	if parents := subjects["on feature"].Parents; len(parents) != 1 || parents[0] != subjects["first"].Hash {
		t.Fatalf("parents of the feature commit = %v", parents)
	}
	if references := subjects["on feature"].References; len(references) != 1 || references[0] != (Reference{Name: "feature", Kind: ReferenceKindHead}) {
		t.Fatalf("references = %v", references)
	}
	if commits[len(commits)-1].Subject != "initial commit" {
		t.Fatalf("the root commit is not last: %+v", commits)
	}
}

func TestParseReferencesTellsTheirKinds(t *testing.T) {
	got := parseReferences("HEAD -> refs/heads/feature/login, refs/remotes/origin/main, refs/remotes/origin/HEAD, tag: refs/tags/v1.2, refs/heads/main")
	want := []Reference{
		{Name: "feature/login", Kind: ReferenceKindHead},
		{Name: "origin/main", Kind: ReferenceKindRemote},
		{Name: "v1.2", Kind: ReferenceKindTag},
		{Name: "main", Kind: ReferenceKindBranch},
	}
	if len(got) != len(want) {
		t.Fatalf("references = %v", got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("references = %v, want %v", got, want)
		}
	}
}
