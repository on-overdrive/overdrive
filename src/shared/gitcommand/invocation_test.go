package gitcommand

import (
	"context"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// Commands that tell a path must tell that of the repository.
func TestTheQuestionsAboutPathsAreNoReads(t *testing.T) {
	for _, arguments := range [][]string{
		{"rev-parse", "--path-format=absolute", "--git-common-dir"}, {"rev-parse", "--show-toplevel"}, {"rev-parse", "--is-inside-work-tree"}, {},
	} {
		if reads(arguments) {
			t.Errorf("%v is a read", arguments)
		}
	}
	if !reads([]string{"rev-parse", "HEAD"}) {
		t.Error("rev-parse HEAD is no read")
	}
}

// Where files cannot be linked, the programs are turned off by name.
func TestOverriddenProgramsDoNotRun(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	gittest.Run(t, planted.Repository, "config", "filter.with=sign.clean", "false")
	for _, arguments := range [][]string{
		{"status", leaveNestedRepositories, "--porcelain"},
		{"diff", leaveNestedRepositories},
		{"diff", leaveNestedRepositories, "main"},
		{"show", "HEAD"},
		{"log", "--patch"},
		{"ls-files", "--others"},
		{"merge-tree", "--write-tree", gittest.PlantedBranch, gittest.RivalBranch},
	} {
		planted.Edit(t)
		invocation, err := overridePrograms(context.Background(), planted.Worktree, arguments, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := execute(context.Background(), planted.Worktree, nil, invocation); err != nil && arguments[0] != "merge-tree" {
			t.Errorf("git %v: %v", arguments, err)
		}
		if ran := planted.Ran(t); len(ran) > 0 {
			t.Errorf("git %v ran %v", arguments, ran)
		}
	}
}

func TestHarmlessConfigurationKeepsNoProgram(t *testing.T) {
	got := string(writeConfiguration([]setting{
		{name: "core.filemode", value: "false"},
		{name: "core.sshCommand", value: "program"},
		{name: "filter.a.clean", value: "program"},
		{name: "diff.a.b.xfuncname", value: "^\"\\s\n[core]"},
		{name: "diff.a.b.textconv", value: "program"},
		{name: "branch.odd\"na\\me.merge", value: "refs/heads/main"},
		{name: "remote.origin.fetch", value: "+refs/heads/*:refs/remotes/origin/*"},
		{name: "remote.origin.uploadpack", value: "program"},
		{name: "extensions.objectFormat", value: "sha1"},
		{name: "extensions.partialClone", value: "origin"},
		{name: "include.path", value: "elsewhere"},
		{name: "alias.status", value: "!program"},
	}, isHarmless, false))
	want := `[core]
	filemode = "false"
[diff "a.b"]
	xfuncname = "^\"\\s\n[core]"
[branch "odd\"na\\me"]
	merge = "refs/heads/main"
[remote "origin"]
	fetch = "+refs/heads/*:refs/remotes/origin/*"
[extensions]
	objectFormat = "sha1"
[core]
	repositoryformatversion = 1
	bare = false
	hooksPath = /dev/null
	fsmonitor = false
`
	if got != want {
		t.Errorf("configuration = %s, want %s", got, want)
	}
}
