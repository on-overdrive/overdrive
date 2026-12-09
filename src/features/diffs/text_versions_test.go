package diffs

import (
	"context"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestReadTextVersionsAgainstBaseComparesTheWorktreeWithTheMergeBase(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "main.go", "package main\n")
	gittest.Run(t, repository, "add", "main.go")
	gittest.Run(t, repository, "commit", "--message", "add main")
	base := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD"))
	gittest.WriteFile(t, repository, "main.go", "package main\n\nfunc main() {}\n")
	gittest.Run(t, repository, "commit", "--all", "--message", "add the entry point")
	gittest.WriteFile(t, repository, "main.go", "package main\n\nfunc main() { run() }\n")
	gittest.WriteFile(t, repository, "new.go", "package main\n")

	tests := []struct {
		name     string
		path     string
		expected TextVersions
	}{
		{"changed", "main.go", TextVersions{Base: "package main\n", Current: "package main\n\nfunc main() { run() }\n"}},
		{"untracked", "new.go", TextVersions{Current: "package main\n"}},
		{"missing", "gone.go", TextVersions{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			versions, err := ReadTextVersionsAgainstBase(context.Background(), repository, base, test.path, "")
			if err != nil {
				t.Fatal(err)
			}
			if versions != test.expected {
				t.Fatalf("versions = %+v, want %+v", versions, test.expected)
			}
		})
	}
}

func TestReadTextVersionsAgainstBaseFollowsARename(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "old.txt", "kept\n")
	gittest.Run(t, repository, "add", "old.txt")
	gittest.Run(t, repository, "commit", "--message", "add old")
	base := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD"))
	gittest.Run(t, repository, "mv", "old.txt", "new.txt")

	versions, err := ReadTextVersionsAgainstBase(context.Background(), repository, base, "new.txt", "old.txt")
	if err != nil {
		t.Fatal(err)
	}
	if versions.Base != "kept\n" || versions.Current != "kept\n" {
		t.Fatalf("renamed versions = %+v", versions)
	}
}

func TestReadTextVersionsAgainstBaseLeavesBinaryFilesOut(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, "README.md", "readme\n")
	gittest.Run(t, repository, "add", "README.md")
	gittest.Run(t, repository, "commit", "--message", "add readme")
	base := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "HEAD"))
	gittest.WriteFile(t, repository, "data.bin", "a\x00b")

	versions, err := ReadTextVersionsAgainstBase(context.Background(), repository, base, "data.bin", "")
	if err != nil {
		t.Fatal(err)
	}
	if versions != (TextVersions{Unreadable: true}) {
		t.Fatalf("binary versions = %+v", versions)
	}
}
