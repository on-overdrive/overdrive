package gitcommand_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// plantRemote gives a planted repository a remote that has its branches.
func plantRemote(t *testing.T, planted *gittest.Planted) string {
	t.Helper()
	remote := filepath.Join(t.TempDir(), "remote.git")
	gittest.Run(t, t.TempDir(), "init", "--bare", "--quiet", remote)
	gittest.Run(t, planted.Repository, "remote", "add", "origin", remote)
	gittest.Run(t, planted.Repository, "-c", "core.hooksPath=/dev/null", "push", "--quiet", "origin", "main", gittest.PlantedBranch)
	gittest.Run(t, planted.Repository, "config", "branch."+gittest.PlantedBranch+".remote", "origin")
	gittest.Run(t, planted.Repository, "config", "branch."+gittest.PlantedBranch+".merge", "refs/heads/"+gittest.PlantedBranch)
	planted.Ran(t)
	return remote
}

func run(t *testing.T, directory string, arguments ...string) string {
	t.Helper()
	output, err := gitcommand.NewRunner(directory).Run(context.Background(), arguments...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(output)
}

func TestReachingARemoteRunsNoProgramOfTheRepository(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	remote := plantRemote(t, planted)
	protect(t)
	commit := strings.TrimSpace(gittest.Run(t, planted.Repository, "commit-tree", "-p", gittest.PlantedBranch, "-m", "more", gittest.PlantedBranch+"^{tree}"))
	gittest.Run(t, planted.Repository, "push", "--quiet", remote, commit+":refs/heads/elsewhere")
	planted.Ran(t)

	run(t, planted.Worktree, "fetch", "--prune", "--quiet")
	if got := run(t, planted.Worktree, "rev-parse", "refs/remotes/origin/elsewhere"); got != commit {
		t.Errorf("the fetch brought %q, want %q", got, commit)
	}
	if got := run(t, planted.Worktree, "ls-remote", "--quiet", "origin", "refs/heads/elsewhere"); !strings.HasPrefix(got, commit) {
		t.Errorf("the remote has %q", got)
	}
	gittest.WriteFile(t, planted.Repository, ".git/refs/heads/"+gittest.PlantedBranch, commit+"\n")
	// What is asked when the branch follows one already.
	run(t, planted.Worktree, "push")
	if got := strings.TrimSpace(gittest.Run(t, remote, "rev-parse", gittest.PlantedBranch)); got != commit {
		t.Errorf("the push left %q, want %q", got, commit)
	}
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("git ran %v", ran)
	}
}

func TestAPushSetsTheUpstreamInTheRepository(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	plantRemote(t, planted)
	protect(t)
	run(t, planted.Repository, "push", "--set-upstream", "origin", gittest.RivalBranch)
	if got := strings.TrimSpace(gittest.Run(t, planted.Repository, "rev-parse", "--abbrev-ref", gittest.RivalBranch+"@{upstream}")); got != "origin/"+gittest.RivalBranch {
		t.Errorf("the branch follows %q", got)
	}
}

// What the repository says of the way to its remote could run a program, or
// send the password of the user elsewhere: it is refused rather than ignored.
func TestAnUntrustedWayToTheRemoteIsRefused(t *testing.T) {
	for name, value := range map[string]string{
		"core.sshCommand":           "./planted",
		"core.gitProxy":             "./planted",
		"core.askPass":              "./planted",
		"credential.helper":         "!./planted",
		"http.proxy":                "http://localhost:1",
		"http.sslVerify":            "false",
		"remote.origin.vcs":         "planted",
		"remote.origin.proxy":       "http://localhost:1",
		"remote.origin.uploadpack":  "./planted",
		"remote.origin.receivepack": "./planted",
	} {
		t.Run(name, func(t *testing.T) {
			repository := gittest.NewRepository(t)
			gittest.Run(t, repository, "remote", "add", "origin", "https://host.invalid/repository")
			gittest.Run(t, repository, "config", name, value)
			protect(t)
			for _, command := range []string{"fetch", "push"} {
				_, err := gitcommand.NewRunner(repository).Run(context.Background(), command, "origin")
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(name)) {
					t.Errorf("%s gave %v, which does not name the setting", command, err)
				}
			}
		})
	}
}

// The receiving side runs the hooks of its own repository.
func TestARemoteAnAgentMayWriteIsRefused(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	remote := plantRemote(t, planted)
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Exposed: func(path string) bool { return path == remote },
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	for _, address := range []string{remote, "file://" + filepath.ToSlash(remote)} {
		gittest.Run(t, planted.Repository, "config", "remote.origin.url", address)
		for _, command := range []string{"fetch", "push"} {
			if _, err := gitcommand.NewRunner(planted.Worktree).Run(context.Background(), command, "origin"); err == nil {
				t.Errorf("%s reached %s", command, address)
			}
		}
	}
}

func TestReferencesChangeWithoutTheProgramsOfTheRepository(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	plantRemote(t, planted)
	protect(t)
	branchOf := func(directory string) string {
		return strings.TrimSpace(gittest.Run(t, directory, "symbolic-ref", "--short", "HEAD"))
	}
	setting := func(name string) string {
		return strings.TrimSpace(gittest.Run(t, planted.Repository, "config", "--default", "", "--get", name))
	}
	run(t, planted.Worktree, "branch", "--move", gittest.PlantedBranch, "renamed")
	if got := branchOf(planted.Worktree); got != "renamed" {
		t.Errorf("the worktree is on %q", got)
	}
	if setting("branch.renamed.merge") != "refs/heads/"+gittest.PlantedBranch || setting("branch."+gittest.PlantedBranch+".merge") != "" {
		t.Error("the upstream did not follow the new name")
	}
	run(t, planted.Repository, "branch", "--move", "main", "trunk")
	if got := branchOf(planted.Repository); got != "trunk" {
		t.Errorf("the main checkout is on %q", got)
	}
	run(t, planted.Worktree, "branch", "--unset-upstream", "renamed")
	if got := setting("branch.renamed.merge"); got != "" {
		t.Errorf("the branch still follows %q", got)
	}
	run(t, planted.Worktree, "branch", "--set-upstream-to=origin/main", "renamed")
	if got := setting("branch.renamed.merge"); got != "refs/heads/main" {
		t.Errorf("the branch follows %q", got)
	}
	run(t, planted.Worktree, "branch", "new", "HEAD")
	run(t, planted.Worktree, "branch", "-D", "new")
	run(t, planted.Worktree, "tag", "mark", "HEAD")
	run(t, planted.Worktree, "tag", "--delete", "mark")
	run(t, planted.Worktree, "update-ref", "refs/worktree/note", "HEAD")
	if got := run(t, planted.Worktree, "rev-parse", "refs/worktree/note"); got != run(t, planted.Worktree, "rev-parse", "HEAD") {
		t.Errorf("the note is %q", got)
	}
	if got := setting("filter.planted.clean"); got == "" {
		t.Error("the settings of the repository are gone")
	}
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("git ran %v", ran)
	}
	entries, err := os.ReadDir(filepath.Join(planted.Repository, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".lock") {
			t.Errorf("%s is left", entry.Name())
		}
	}
}

func TestASimpleSSHCommandIsKept(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "remote", "add", "origin", "ssh://host.invalid/repository")
	gittest.Run(t, repository, "config", "core.sshCommand", "ssh -i ~/.ssh/work -o IdentitiesOnly=yes")
	gittest.Run(t, repository, "config", "credential.helper", "osxkeychain")
	protect(t)
	_, err := gitcommand.NewRunner(repository).Run(context.Background(), "fetch", "origin")
	if err == nil || strings.Contains(err.Error(), "sshcommand") || strings.Contains(err.Error(), "helper") {
		t.Errorf("the fetch gave %v", err)
	}
}
