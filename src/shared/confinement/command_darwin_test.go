package confinement

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// An agent still runs while the command starts: a link put once the sandbox is
// set opens nothing either.
func TestALinkPutAfterTheSandboxIsSetOpensNothing(t *testing.T) {
	place := newSandboxed(t)
	outside := filepath.Join(place.root, "elsewhere")
	makeFolders(t, outside)
	command := exec.Command("/bin/sh", "-c", `echo made > "$TMPDIR/made"`)
	command.Dir = place.work
	release, err := place.command.Apply(command)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = release() }()
	replaceByLink(t, place.command.TemporaryFolder, outside)
	if output, err := command.CombinedOutput(); err == nil {
		t.Errorf("it wrote through the link: %s", output)
	}
	if _, err := os.Stat(filepath.Join(outside, "made")); err == nil {
		t.Error("it made a file where the link leads")
	}
}

func TestOnlyTheWayToAFolderInAHiddenOneShows(t *testing.T) {
	root := resolvedFolder(t)
	work, data := filepath.Join(root, "work"), filepath.Join(root, "data")
	temporary := filepath.Join(data, "temporary", "1")
	makeFolders(t, work, temporary)
	profile, err := Command{
		Confinement: Confinement{WritableFolders: []string{work}, TemporaryFolder: temporary}, HiddenPaths: []string{data},
	}.profile()
	if err != nil {
		t.Fatal(err)
	}
	for folder, want := range map[string]bool{data: true, filepath.Dir(temporary): true, root: false, temporary: false, work: false} {
		if got := strings.Contains(profile, "(allow file-read-metadata (literal "+quoted(folder)+"))"); got != want {
			t.Errorf("%s shows by itself: %t, want %t in\n%s", folder, got, want, profile)
		}
	}
}

// folderInSight is a folder the sandbox shows as it is.
func folderInSight(t *testing.T) string {
	t.Helper()
	return resolvedFolder(t)
}
