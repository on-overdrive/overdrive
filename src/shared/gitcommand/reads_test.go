package gitcommand_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// protectReads protects every folder until the end of the test.
func protectReads(t *testing.T) {
	t.Helper()
	gitcommand.ProtectReads(&gitcommand.ReadProtection{Folder: t.TempDir(), Applies: func(string) bool { return true }})
	t.Cleanup(func() { gitcommand.ProtectReads(nil) })
}

func read(t *testing.T, directory string, arguments ...string) string {
	t.Helper()
	// Merging branches that conflict fails, with its result all the same.
	output, err := gitcommand.NewRunner(directory).Run(context.Background(), arguments...)
	if err != nil && arguments[0] != "merge-tree" {
		t.Fatal(err)
	}
	return output
}

// plantedReads are the reads Overdrive makes, and a program each one runs
// without protection; none for those that only might.
var plantedReads = map[string]struct {
	arguments []string
	runs      string
}{
	"status":             {[]string{"-c", "core.quotePath=false", "status", "--porcelain=v1", "-z", "--untracked-files=all"}, "nested-filter"},
	"status of a branch": {[]string{"status", "--porcelain=v2", "--branch", "--untracked-files=no"}, "filter"},
	"diff":               {[]string{"-c", "core.quotePath=false", "diff", "--no-color", "--no-ext-diff", "--find-renames", "--unified=3"}, "text-conversion"},
	"diff with a base":   {[]string{"diff", "--no-ext-diff", "main"}, "nested-filter"},
	"staged diff":        {[]string{"diff", "--no-ext-diff", "--cached"}, "file-monitor"},
	"conflicting files":  {[]string{"diff", "--name-only", "--diff-filter=U"}, "file-monitor"},
	"show":               {[]string{"show", "--format=", "--no-ext-diff", "HEAD"}, "text-conversion"},
	"files":              {[]string{"ls-files", "-z", "--cached", "--others", "--exclude-standard"}, "file-monitor"},
	"merged tree":        {[]string{"merge-tree", "--write-tree", gittest.PlantedBranch, gittest.RivalBranch}, "merge-driver"},
	"cherry":             {[]string{"cherry", "main", gittest.PlantedBranch}, ""},
	"log":                {[]string{"log", "--decorate=full", "--branches", "--format=%H%x09%D"}, ""},
	"count":              {[]string{"rev-list", "--count", "main.." + gittest.PlantedBranch, "--not", "--remotes"}, ""},
	"merge base":         {[]string{"merge-base", "main", "HEAD"}, ""},
	"content":            {[]string{"cat-file", "blob", ":" + gittest.EditedFile}, ""},
	"revision":           {[]string{"rev-parse", "--verify", "HEAD^{commit}"}, ""},
	"references":         {[]string{"for-each-ref", "--sort=-committerdate", "--format=%(refname)%09%(HEAD)%09%(worktreepath)%09%(upstream)"}, ""},
	"reference":          {[]string{"show-ref", "--verify", "refs/heads/main"}, ""},
	"git folder":         {[]string{"rev-parse", "--path-format=absolute", "--git-common-dir"}, ""},
	"state file":         {[]string{"rev-parse", "--path-format=absolute", "--git-path", "MERGE_HEAD"}, ""},
}

func TestProtectedReadsRunNoProgramOfTheRepository(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	protectReads(t)
	for name, planting := range plantedReads {
		t.Run(name, func(t *testing.T) {
			planted.Edit(t)
			read(t, planted.Worktree, planting.arguments...)
			if ran := planted.Ran(t); len(ran) > 0 {
				t.Errorf("git ran %v", ran)
			}
		})
	}
}

// The same reads without protection: they keep running what the user set up,
// and the test above would see it.
func TestReadsWithoutProtectionRunTheProgramsOfTheRepository(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	for name, planting := range plantedReads {
		t.Run(name, func(t *testing.T) {
			planted.Edit(t)
			read(t, planted.Worktree, planting.arguments...)
			if ran := planted.Ran(t); planting.runs != "" && !slices.Contains(ran, planting.runs) {
				t.Errorf("git ran %v, not %s", ran, planting.runs)
			}
		})
	}
}

func TestProtectedReadsGiveWhatTheOthersGive(t *testing.T) {
	remote := t.TempDir()
	gittest.Run(t, remote, "init", "--bare", "--initial-branch=main")
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "remote", "add", "origin", remote)
	gittest.Run(t, repository, "push", "--set-upstream", "origin", "main")
	worktree := filepath.Join(t.TempDir(), "worktree")
	gittest.Run(t, repository, "worktree", "add", "--track", "-b", gittest.PlantedBranch, worktree, "origin/main")
	gittest.Run(t, repository, "branch", gittest.RivalBranch)
	gittest.Run(t, repository, "config", "core.autocrlf", "input")
	gittest.Run(t, repository, "config", "core.excludesFile", filepath.Join(repository, "ignored"))
	gittest.Run(t, repository, "pack-refs", "--all")
	gittest.WriteFile(t, repository, "ignored", "*.log\n")
	for _, directory := range []string{repository, worktree} {
		gittest.WriteFile(t, directory, gittest.EditedFile, "first\n")
		gittest.Run(t, directory, "add", gittest.EditedFile)
		gittest.Run(t, directory, "commit", "--message", "notes")
		gittest.WriteFile(t, directory, gittest.EditedFile, "second\r\n")
		gittest.WriteFile(t, directory, "folder/new é.txt", "new\n")
		gittest.WriteFile(t, directory, "trace.log", "ignored\n")
	}
	for _, directory := range []string{repository, worktree, filepath.Join(worktree, "folder")} {
		for name, planting := range plantedReads {
			want := read(t, directory, planting.arguments...)
			t.Run(filepath.Base(directory)+" "+name, func(t *testing.T) {
				protectReads(t)
				if got := read(t, directory, planting.arguments...); got != want {
					t.Errorf("git gave %q, want %q", got, want)
				}
			})
		}
	}
}

// The repository lacks an object and names a remote to fetch it from: git
// would run the ssh command of the configuration to get it.
func TestProtectedReadsFetchNoMissingObject(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	marker := filepath.Join(t.TempDir(), "fetched")
	for key, value := range map[string]string{
		"core.repositoryFormatVersion": "1",
		"extensions.partialClone":      "planted",
		"remote.planted.url":           "ssh://host.invalid/repository",
		"remote.planted.promisor":      "true",
		"core.sshCommand":              "echo fetched >> '" + filepath.ToSlash(marker) + "'; false",
	} {
		gittest.Run(t, planted.Repository, "config", key, value)
	}
	gittest.WriteFile(t, planted.Repository, ".git/refs/heads/missing", strings.Repeat("1", 40)+"\n")
	t.Setenv("GIT_SSH_COMMAND", "")
	_ = os.Unsetenv("GIT_SSH_COMMAND")
	_ = os.Unsetenv("GIT_SSH")
	protectReads(t)
	for _, arguments := range [][]string{
		{"rev-parse", "--verify", "missing^{commit}"},
		{"cat-file", "-s", "missing"},
		{"for-each-ref", "--sort=-committerdate"},
		{"rev-list", "--count", "main..missing"},
	} {
		if _, err := gitcommand.NewRunner(planted.Worktree).Run(context.Background(), arguments...); err == nil {
			t.Errorf("git %v found the missing object", arguments)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("git %v fetched the missing object", arguments)
		}
	}
}

// An agent may write while git reads: what it sets up after Overdrive looked
// at the configuration must not run either.
func TestProtectedReadsIgnoreAConfigurationWrittenMeanwhile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("reads on Windows override the programs they found")
	}
	planted := gittest.PlantPrograms(t)
	protectReads(t)
	read(t, planted.Worktree, "status", "--porcelain")
	gittest.WriteFile(t, planted.Repository, ".git/info/attributes", "* filter=late\n")
	gittest.Run(t, planted.Repository, "config", "filter.late.clean", "echo late >> late-marker; cat")
	planted.Edit(t)
	read(t, planted.Worktree, "status", "--porcelain")
	if _, err := os.Stat(filepath.Join(planted.Worktree, "late-marker")); err == nil {
		t.Error("git ran the filter set up after the first read")
	}
}

func TestProtectedReadsFollowTheSettingsOfTheUser(t *testing.T) {
	repository := gittest.NewRepository(t)
	protectReads(t)
	before := read(t, repository, "status", "--porcelain", "--untracked-files=all")
	gittest.WriteFile(t, repository, "ignored", "ignored\n*.log\n")
	gittest.WriteFile(t, repository, "trace.log", "trace\n")
	gittest.Run(t, repository, "config", "core.excludesFile", filepath.Join(repository, "ignored"))
	if got := read(t, repository, "status", "--porcelain", "--untracked-files=all"); got != before {
		t.Errorf("status = %q once the files are ignored, want %q", got, before)
	}
}

func TestProtectedReadsLeaveTheIndexAlone(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	protectReads(t)
	index := strings.TrimSpace(gittest.Run(t, planted.Worktree, "rev-parse", "--absolute-git-dir"))
	before, err := os.ReadFile(filepath.Join(index, "index"))
	if err != nil {
		t.Fatal(err)
	}
	planted.Ran(t)
	read(t, planted.Worktree, "status", "--porcelain")
	after, err := os.ReadFile(filepath.Join(index, "index"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("the read wrote the index")
	}
}

func TestAProtectedFolderOutsideGitIsNoRepository(t *testing.T) {
	protectReads(t)
	if _, err := gitcommand.NewRunner(t.TempDir()).Run(context.Background(), "status"); err == nil {
		t.Error("git found a repository")
	}
}

func TestOnlyTheFoldersToProtectAre(t *testing.T) {
	protected, free := gittest.PlantPrograms(t), gittest.PlantPrograms(t)
	gitcommand.ProtectReads(&gitcommand.ReadProtection{Folder: t.TempDir(), Applies: func(directory string) bool { return directory == protected.Worktree }})
	t.Cleanup(func() { gitcommand.ProtectReads(nil) })
	if !gitcommand.ReadsProtected(protected.Worktree) || gitcommand.ReadsProtected(free.Worktree) {
		t.Error("the protection is of the wrong folder")
	}
	read(t, protected.Worktree, "status", "--porcelain")
	read(t, free.Worktree, "status", "--porcelain")
	if ran := protected.Ran(t); len(ran) > 0 {
		t.Errorf("git ran %v in the protected folder", ran)
	}
	if ran := free.Ran(t); !slices.Contains(ran, "filter") {
		t.Errorf("git ran only %v in the other folder", ran)
	}
}

// A caller that turns the hooks off gets protected reads too, and an error that
// tells only what it asked for.
func TestARunnerWithoutHooksReadsProtectedToo(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	protectReads(t)
	runner := gitcommand.NewRunner(planted.Worktree).WithoutHooks()
	if _, err := runner.Run(context.Background(), "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if ran := planted.Ran(t); len(ran) > 0 {
		t.Errorf("git ran %v", ran)
	}
	_, err := runner.Run(context.Background(), "show", "nowhere")
	var commandError *gitcommand.CommandError
	if !errors.As(err, &commandError) || !slices.Equal(commandError.Arguments, []string{"show", "nowhere"}) {
		t.Errorf("error = %v", err)
	}
}
