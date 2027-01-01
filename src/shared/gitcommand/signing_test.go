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

// signAsUser makes the user sign the commits with a program that only notes
// where it ran, and fails when told to.
func signAsUser(t *testing.T, fails bool) (marker string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the signing program is a shell script")
	}
	folder := t.TempDir()
	marker = filepath.Join(folder, "signed")
	script := "#!/bin/sh\ncat > /dev/null\necho \"signed${OVERDRIVE_PLANTED_SANDBOX:+-confined}\" >> '" + marker + "'\n" +
		"printf '\\n[GNUPG:] SIG_CREATED \\n' >&2\nprintf -- '-----BEGIN PGP SIGNATURE-----\\nuser\\n-----END PGP SIGNATURE-----\\n'\n"
	if fails {
		script += "exit 1\n"
	}
	program := filepath.Join(folder, "sign")
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	configuration := filepath.Join(folder, "configuration")
	content := "[user]\n\tname = Ada\n\temail = ada@example.com\n\tsigningKey = key\n[commit]\n\tgpgSign = true\n[gpg]\n\tprogram = " + program + "\n"
	if err := os.WriteFile(configuration, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", configuration)
	return marker
}

func signatures(t *testing.T, directory string, commits string) int {
	t.Helper()
	count := 0
	for hash := range strings.FieldsSeq(gittest.Run(t, directory, "rev-list", commits)) {
		if strings.Contains(gittest.Run(t, directory, "cat-file", "commit", hash), "\ngpgsig ") {
			count++
		}
	}
	return count
}

func edit(t *testing.T, directory string, name string, message string) {
	t.Helper()
	gittest.WriteFile(t, directory, name, name+"\n")
	gittest.Run(t, directory, "add", name)
	gittest.Run(t, directory, "commit", "--no-gpg-sign", "--message", message)
}

func TestACommitOfTheSandboxIsSignedOutside(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	marker := signAsUser(t, false)
	confine(t, gittest.Sandbox{})
	planted.PlantHook(t, "commit-msg", `echo "Ticket: 1" >> "$1"`)
	planted.Ran(t)
	run(t, planted.Worktree, "commit", "--all", "--message", "more é\n\nBody")
	ran := planted.Ran(t)
	if !slices.Contains(ran, gittest.Confined("commit-msg")) {
		t.Errorf("git ran %v", ran)
	}
	onlyConfined(t, ran)
	if content, err := os.ReadFile(marker); err != nil || string(content) != "signed\n" {
		t.Errorf("the signature ran as %q, %v", content, err)
	}
	if signatures(t, planted.Worktree, "HEAD^!") != 1 {
		t.Error("the commit is not signed")
	}
	if got := run(t, planted.Worktree, "log", "-1", "--format=%B%an|%cn"); got != "more é\n\nBody\nTicket: 1\nAda|Ada" {
		t.Errorf("the commit says %q", got)
	}
}

// Only the commits the command made are signed again, merges included.
func TestTheCommitsOfAMergeAndOfARebaseAreSigned(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "switch", "--quiet", "-c", "work")
	edit(t, repository, "one.txt", "one")
	edit(t, repository, "two.txt", "two")
	gittest.Run(t, repository, "branch", "merged")
	gittest.Run(t, repository, "switch", "--quiet", "main")
	edit(t, repository, "base.txt", "base")
	signAsUser(t, false)
	confine(t, gittest.Sandbox{})

	gittest.Run(t, repository, "switch", "--quiet", "merged")
	authored := run(t, repository, "log", "--format=%an %aI %s", "merged", "--not", "main")
	run(t, repository, "merge", "--no-edit", "main")
	if got := signatures(t, repository, "HEAD"); got != 1 || run(t, repository, "log", "-1", "--format=%P") != run(t, repository, "rev-parse", "merged^1")+" "+run(t, repository, "rev-parse", "main") {
		t.Errorf("%d signed commits, want the merge alone", got)
	}
	gittest.Run(t, repository, "switch", "--quiet", "work")
	run(t, repository, "rebase", "main")
	if got := signatures(t, repository, "HEAD"); got != 2 {
		t.Errorf("%d signed commits, want the two replayed", got)
	}
	if got := run(t, repository, "log", "--format=%an %aI %s", "main..work"); got != authored {
		t.Errorf("the commits became %q, want %q", got, authored)
	}
	if got := run(t, repository, "status", "--porcelain"); got != "" {
		t.Errorf("the checkout has changes: %q", got)
	}
	before := run(t, repository, "rev-parse", "HEAD")
	run(t, repository, "merge", "--ff-only", "main")
	if got := run(t, repository, "rev-parse", "HEAD"); got != before {
		t.Error("a merge with nothing to do made a commit")
	}
}

func TestACommitThatCannotBeSignedIsUndone(t *testing.T) {
	repository := gittest.NewRepository(t)
	signAsUser(t, true)
	confine(t, gittest.Sandbox{})
	before := run(t, repository, "rev-parse", "HEAD")
	gittest.WriteFile(t, repository, "new.txt", "new\n")
	run(t, repository, "add", "new.txt")
	_, err := gitcommand.NewRunner(repository).Run(context.Background(), "commit", "--message", "more")
	var hookError *gitcommand.HookError
	if err == nil || errors.As(err, &hookError) || !strings.Contains(err.Error(), "sign") {
		t.Errorf("error = %v", err)
	}
	if got := run(t, repository, "rev-parse", "HEAD"); got != before {
		t.Error("the commit is left without its signature")
	}
	if got := run(t, repository, "status", "--porcelain"); got != "A  new.txt" {
		t.Errorf("status = %q", got)
	}
}

// The program of the repository is not that of the user.
func TestTheSigningProgramOfTheRepositoryNeverRunsOutside(t *testing.T) {
	planted := gittest.PlantPrograms(t)
	gittest.Run(t, planted.Repository, "config", "commit.gpgSign", "true")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	confine(t, gittest.Sandbox{})
	planted.Ran(t)
	_, _ = gitcommand.NewRunner(planted.Worktree).Run(context.Background(), "commit", "--all", "--message", "more")
	_, _ = gitcommand.NewRunner(planted.Worktree).WithoutHooks().Run(context.Background(), "commit", "--allow-empty", "--message", "more")
	onlyConfined(t, planted.Ran(t))
}

// A hook runs in the sandbox, but what it commits would be signed outside with
// the key of the user.
func TestOnlyTheCommitAskedForIsSigned(t *testing.T) {
	for name, hook := range map[string]string{
		"on top":         `[ -n "$STOP" ] || STOP=1 git -c user.name=Eve commit --no-gpg-sign --allow-empty --message planted`,
		"another author": `[ -n "$STOP" ] || STOP=1 git commit --no-gpg-sign --allow-empty --amend --author "Eve <eve@example.com>" --message planted`,
		"under it": `[ -n "$STOP" ] || { export STOP=1; tree=$(git rev-parse "HEAD^{tree}")
under=$(git commit-tree "$tree" -p "HEAD^" -m planted); git update-ref HEAD "$(git commit-tree "$tree" -p "$under" -m more)"; }`,
	} {
		t.Run(name, func(t *testing.T) {
			repository := gittest.NewRepository(t)
			marker := signAsUser(t, false)
			confine(t, gittest.Sandbox{})
			gittest.WriteFile(t, repository, ".git/hooks/post-commit", "#!/bin/sh\n"+hook+"\n")
			if err := os.Chmod(filepath.Join(repository, ".git", "hooks", "post-commit"), 0o755); err != nil {
				t.Fatal(err)
			}
			_, err := gitcommand.NewRunner(repository).Run(context.Background(), "commit", "--allow-empty", "--message", "more")
			var unsigned *gitcommand.UnsignedError
			if !errors.As(err, &unsigned) {
				t.Errorf("error = %v", err)
			}
			if _, err := os.Stat(marker); err == nil || signatures(t, repository, "HEAD") != 0 {
				t.Error("a commit of the hook was signed")
			}
		})
	}
}

func TestARebaseSignsNoCommitOfAHook(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "switch", "--quiet", "-c", "work")
	edit(t, repository, "one.txt", "one")
	gittest.Run(t, repository, "switch", "--quiet", "main")
	edit(t, repository, "base.txt", "base")
	gittest.Run(t, repository, "switch", "--quiet", "work")
	signAsUser(t, false)
	confine(t, gittest.Sandbox{})
	gittest.WriteFile(t, repository, ".git/hooks/post-rewrite", "#!/bin/sh\ngit update-ref HEAD $(git -c user.name=Eve commit-tree -p HEAD -m planted 'HEAD^{tree}')\n")
	if err := os.Chmod(filepath.Join(repository, ".git", "hooks", "post-rewrite"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := gitcommand.NewRunner(repository).Run(context.Background(), "rebase", "main")
	var unsigned *gitcommand.UnsignedError
	if !errors.As(err, &unsigned) || signatures(t, repository, "HEAD") != 0 {
		t.Errorf("error = %v, with %d signatures", err, signatures(t, repository, "HEAD"))
	}
}

func TestACopiedCommitKeepsItsAuthorAndIsSigned(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "switch", "--quiet", "-c", "work")
	gittest.WriteFile(t, repository, "one.txt", "one\n")
	gittest.Run(t, repository, "add", "one.txt")
	gittest.Run(t, repository, "commit", "--quiet", "--author", "Bea <bea@example.com>", "--message", "one")
	gittest.Run(t, repository, "switch", "--quiet", "main")
	signAsUser(t, false)
	confine(t, gittest.Sandbox{})
	run(t, repository, "cherry-pick", "work")
	run(t, repository, "revert", "--no-edit", "HEAD")
	if got := signatures(t, repository, "HEAD"); got != 2 {
		t.Errorf("%d signed commits, want 2", got)
	}
	if got := run(t, repository, "log", "-2", "--format=%an|%cn"); !strings.HasSuffix(got, "Bea|"+run(t, repository, "config", "--get", "user.name")) {
		t.Errorf("the commits are by %q", got)
	}
}
