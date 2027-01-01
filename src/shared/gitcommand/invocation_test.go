package gitcommand

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func everywhere(string) bool { return true }

func nowhere(string) bool { return false }

// Without an agent in a sandbox, git runs exactly as it always did.
func TestUnprotectedCommandsKeepTheirArgumentsAndEnvironment(t *testing.T) {
	t.Cleanup(func() { ProtectReads(nil) })
	for name, protection := range map[string]*ReadProtection{
		"no protection":    nil,
		"another folder's": {Folder: t.TempDir(), Applies: nowhere},
	} {
		ProtectReads(protection)
		for _, arguments := range [][]string{{"status", "--porcelain"}, {"-c", "core.quotePath=false", "diff"}, {"commit", "--file", "-"}, {"rev-parse", "HEAD"}} {
			got, err := invocationOf(context.Background(), t.TempDir(), arguments)
			if err != nil || got.restore != nil || !reflect.DeepEqual(got, invocation{arguments: arguments}) {
				t.Errorf("%s: %v became %+v, %v", name, arguments, got, err)
			}
		}
	}
}

// The commands that change something keep their hooks and filters for now, and
// those that tell a path must tell that of the repository.
func TestOnlyReadsAreProtected(t *testing.T) {
	repository := gittest.NewRepository(t)
	ProtectReads(&ReadProtection{Folder: t.TempDir(), Applies: everywhere})
	t.Cleanup(func() { ProtectReads(nil) })
	for _, arguments := range [][]string{
		{"add", "--all"}, {"commit", "--file", "-"}, {"push"}, {"worktree", "list"}, {"remote"}, {"-c", "core.editor=true", "rebase", "main"},
		{"rev-parse", "--path-format=absolute", "--git-common-dir"}, {"rev-parse", "--show-toplevel"}, {"rev-parse", "--is-inside-work-tree"}, {}, {"-c"},
	} {
		got, err := invocationOf(context.Background(), repository, arguments)
		if err != nil || got.environment != nil || !slices.Equal(got.arguments, arguments) {
			t.Errorf("%v became %+v, %v", arguments, got, err)
		}
	}
	got, err := invocationOf(context.Background(), repository, []string{"-c", "core.quotePath=false", "status", "-z"})
	want := []string{"-c", "core.quotePath=false", "status", leaveNestedRepositories, "-z"}
	if err != nil || !slices.Equal(got.arguments, want) || len(got.environment) == 0 {
		t.Errorf("status became %+v, %v", got, err)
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
	got := string(harmlessConfiguration([]setting{
		{"core.filemode", "false"},
		{"core.sshCommand", "program"},
		{"filter.a.clean", "program"},
		{"diff.a.b.xfuncname", "^\"\\s\n[core]"},
		{"diff.a.b.textconv", "program"},
		{"branch.odd\"na\\me.merge", "refs/heads/main"},
		{"remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*"},
		{"remote.origin.uploadpack", "program"},
		{"extensions.objectFormat", "sha1"},
		{"extensions.partialClone", "origin"},
		{"include.path", "elsewhere"},
		{"alias.status", "!program"},
	}, false))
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
