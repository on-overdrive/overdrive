package diffs

import (
	"context"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

const sampleDiff = `diff --git a/src/app.ts b/src/app.ts
index 1111111..2222222 100644
--- a/src/app.ts
+++ b/src/app.ts
@@ -1,3 +1,4 @@ export class App {
 first
-second
+second changed
+added
 third
@@ -10 +11 @@
-old last
\ No newline at end of file
+new last
diff --git a/docs/new file.md b/docs/new file.md
new file mode 100644
index 0000000..3333333
--- /dev/null
+++ b/docs/new file.md
@@ -0,0 +1 @@
+hello
diff --git a/old.txt b/renamed.txt
similarity index 100%
rename from old.txt
rename to renamed.txt
diff --git a/logo.png b/logo.png
index 4444444..5555555 100644
Binary files a/logo.png and b/logo.png differ
`

func TestParseUnifiedDiff(t *testing.T) {
	changes := ParseUnifiedDiff(sampleDiff)
	if len(changes) != 4 {
		t.Fatalf("parsed %d files, want 4", len(changes))
	}

	modified := changes[0]
	if modified.Path != "src/app.ts" || modified.Status != domain.FileChangeStatusModified || len(modified.Hunks) != 2 {
		t.Fatalf("modified file = %+v", modified)
	}
	if modified.Additions != 3 || modified.Deletions != 2 {
		t.Fatalf("counted +%d -%d, want +3 -2", modified.Additions, modified.Deletions)
	}
	firstHunk := modified.Hunks[0]
	if firstHunk.OldStart != 1 || firstHunk.OldLines != 3 || firstHunk.NewStart != 1 || firstHunk.NewLines != 4 {
		t.Fatalf("first hunk range = %+v", firstHunk)
	}
	if line := firstHunk.Lines[4]; line.Kind != domain.DiffLineKindContext || line.OldNumber != 3 || line.NewNumber != 4 {
		t.Fatalf("context line = %+v", line)
	}
	if secondHunk := modified.Hunks[1]; secondHunk.OldLines != 1 || !secondHunk.Lines[0].NoNewlineAtEndOld {
		t.Fatalf("second hunk = %+v", secondHunk)
	}

	if added := changes[1]; added.Path != "docs/new file.md" || added.Status != domain.FileChangeStatusAdded {
		t.Fatalf("added file = %+v", added)
	}
	if renamed := changes[2]; renamed.Path != "renamed.txt" || renamed.PreviousPath != "old.txt" || renamed.Status != domain.FileChangeStatusRenamed {
		t.Fatalf("renamed file = %+v", renamed)
	}
	if binary := changes[3]; !binary.Binary || binary.Path != "logo.png" {
		t.Fatalf("binary file = %+v", binary)
	}
}

func TestPatchRoundTripsThroughTheParser(t *testing.T) {
	hunk := ParseUnifiedDiff(sampleDiff)[0].Hunks[1]
	reparsed := ParseUnifiedDiff(hunk.Patch("src/app.ts"))
	if len(reparsed) != 1 || len(reparsed[0].Hunks) != 1 || !reparsed[0].Hunks[0].Lines[0].NoNewlineAtEndOld {
		t.Fatalf("reparsed = %+v", reparsed)
	}
}

func TestAgainstBaseIncludesCommitsChangesAndUntrackedFiles(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "checkout", "-b", "feature")
	gittest.WriteFile(t, repository, "committed.txt", "one\n")
	gittest.Run(t, repository, "add", "committed.txt")
	gittest.Run(t, repository, "commit", "--message", "add committed")
	gittest.WriteFile(t, repository, "README.md", "# changed\n")
	gittest.WriteFile(t, repository, "untracked.txt", "new\nfile")

	changes, err := AgainstBase(context.Background(), repository, "main")
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]domain.FileChangeStatus{}
	for _, change := range changes {
		paths[change.Path] = change.Status
	}
	expected := map[string]domain.FileChangeStatus{
		"README.md":     domain.FileChangeStatusModified,
		"committed.txt": domain.FileChangeStatusAdded,
		"untracked.txt": domain.FileChangeStatusUntracked,
	}
	for path, status := range expected {
		if paths[path] != status {
			t.Fatalf("changes = %v, want %s as %s", paths, path, status)
		}
	}
}
