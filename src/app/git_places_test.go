package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// prepared has the sandbox of a workplace made ready, as before git starts.
func prepared(t *testing.T, exposed string, workplace gitcommand.Workplace) (string, error) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS tells what it opens without starting")
	}
	command := exec.Command("git", "status")
	release, err := confinedFor(t, exposed, workplace).Apply(command)
	if err == nil {
		err = release()
	}
	return strings.Join(command.Args, " "), err
}

// The temporary folders of macOS are behind a link of the system, /var or /tmp,
// and the paths given here keep it.
func TestTheUsualPlacesAreOpened(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	repository := filepath.Join(t.TempDir(), "behind")
	if err := os.Symlink(filepath.Dir(planted.Repository), repository); err != nil {
		t.Skip("no links here:", err)
	}
	repository = filepath.Join(repository, filepath.Base(planted.Repository))
	target := filepath.Join(t.TempDir(), "places", "fresh")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		workplace gitcommand.Workplace
		opened    string
	}{
		"a worktree":            {gitcommand.Workplace{Directory: planted.Worktree}, planted.Worktree},
		"its git folder":        {gitcommand.Workplace{Directory: planted.Worktree}, filepath.Join(planted.Repository, ".git")},
		"a checkout":            {gitcommand.Workplace{Directory: repository}, planted.Repository},
		"a new worktree":        {gitcommand.Workplace{Directory: repository, Target: target}, target},
		"the git folder it has": {gitcommand.Workplace{Directory: repository, Target: target}, filepath.Join(planted.Repository, ".git")},
		"the git folder alone":  {gitcommand.Workplace{Directory: planted.Worktree, Administers: true}, filepath.Join(planted.Repository, ".git")},
	} {
		profile, err := prepared(t, "", test.workplace)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if opened := "(allow file-read* file-write* (subpath \"" + followLinks(test.opened) + "\"))"; !strings.Contains(profile, opened) {
			t.Errorf("%s is closed: no %s", name, opened)
		}
	}
}

// A user may move a project and leave a link in its place. An agent that cannot
// write the folder of that link did not put it there.
func TestOnlyALinkOfTheUserIsFollowed(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	folder := t.TempDir()
	link := filepath.Join(folder, "project")
	if err := os.Symlink(planted.Repository, link); err != nil {
		t.Skip("no links here:", err)
	}
	for name, workplace := range map[string]gitcommand.Workplace{
		"the checkout":      {Directory: link},
		"its git folder":    {Directory: link, Administers: true},
		"a worktree inside": {Directory: link, Target: filepath.Join(link, "places", "fresh")},
	} {
		exposed := ""
		if workplace.Target != "" {
			exposed = link
		}
		if _, err := prepared(t, exposed, workplace); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	_, err := prepared(t, folder, gitcommand.Workplace{Directory: link})
	if err == nil || !strings.Contains(err.Error(), link+" is a link") {
		t.Errorf("error = %v, want the link named", err)
	}
	// The link of the user leads to one an agent may have left.
	further := filepath.Join(t.TempDir(), "project")
	if err := os.Symlink(link, further); err != nil {
		t.Fatal(err)
	}
	if _, err := prepared(t, folder, gitcommand.Workplace{Directory: further}); err == nil {
		t.Error("it follows the link of an agent behind that of the user")
	}
}

func TestTheSandboxesOfGitUseAFolderOfOverdrive(t *testing.T) {
	paths := applicationpaths.Paths{Root: t.TempDir()}
	if protection := gitProtection(paths, sandboxedRepositories{}); protection.TemporaryFolders != paths.SandboxTemporaryDirectory() {
		t.Errorf("the temporary folders are in %q", protection.TemporaryFolders)
	}
}
