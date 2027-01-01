//go:build windows

package confinement

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
	"golang.org/x/sys/windows"
)

// requireProgramsVariable makes a missing program a failure, where the tests
// must not be skipped.
const requireProgramsVariable = "OVERDRIVE_REQUIRE_SANDBOX_PROGRAMS"

// sandboxFolders are a writable folder and one beside it that is not.
type sandboxFolders struct {
	confinement      Confinement
	worktree, others string
}

func newSandboxFolders(t testing.TB) sandboxFolders {
	t.Helper()
	root := t.TempDir()
	folders := sandboxFolders{worktree: filepath.Join(root, "worktree"), others: filepath.Join(root, "others")}
	makeFolder(t, folders.worktree)
	makeFolder(t, folders.others)
	folders.confinement = Confinement{
		WritableFolders: []string{folders.worktree},
		TemporaryFolder: filepath.Join(root, "temporary"),
	}
	return folders
}

func makeFolder(t testing.TB, folder string) {
	t.Helper()
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeText(t testing.TB, path string, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func textOf(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(content))
}

func program(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		missing(t, name)
	}
	return path
}

func missing(t *testing.T, name string) {
	t.Helper()
	if os.Getenv(requireProgramsVariable) != "" {
		t.Fatalf("%s is not installed", name)
	}
	t.Skipf("%s is not installed", name)
}

func gitBash(t *testing.T) string {
	t.Helper()
	path, found := executablelookup.GitBash()
	if !found {
		missing(t, "Git Bash")
	}
	return path
}

// run runs a command in the sandbox, from the worktree.
func (folders sandboxFolders) run(t *testing.T, name string, arguments ...string) (string, error) {
	t.Helper()
	attributes, release, err := folders.confinement.Prepare()
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	defer release()
	command := exec.Command(name, arguments...)
	command.Dir = folders.worktree
	command.Env = append(folders.confinement.Environment(os.Environ()),
		// The folders of an elevated test belong to the administrators, whom
		// the sandbox leaves: git would not trust them.
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=safe.directory", "GIT_CONFIG_VALUE_0=*")
	command.SysProcAttr = attributes
	output, err := command.CombinedOutput()
	t.Logf("%s %q: %v\n%s", filepath.Base(name), arguments, err, output)
	return string(output), err
}

func (folders sandboxFolders) mustRun(t *testing.T, name string, arguments ...string) string {
	t.Helper()
	output, err := folders.run(t, name, arguments...)
	if err != nil {
		t.Fatalf("%s failed in the sandbox: %v", filepath.Base(name), err)
	}
	return output
}

func (folders sandboxFolders) mustFail(t *testing.T, name string, arguments ...string) {
	t.Helper()
	if _, err := folders.run(t, name, arguments...); err == nil {
		t.Errorf("the sandbox allowed %s %q", filepath.Base(name), arguments)
	}
}

func TestASandboxedProcessWritesOnlyToItsFolders(t *testing.T) {
	folders := newSandboxFolders(t)
	existing := filepath.Join(folders.others, "existing.txt")
	writeText(t, existing, "untouched")

	folders.mustRun(t, "cmd", "/c", "echo written> inside.txt")
	folders.mustRun(t, "cmd", "/c", "echo written> %TEMP%\\temporary.txt")
	folders.mustRun(t, "cmd", "/c", "type", existing)
	folders.mustFail(t, "cmd", "/c", "echo written> ..\\others\\new.txt")
	folders.mustFail(t, "cmd", "/c", "echo written>> ..\\others\\existing.txt")
	// A child of a confined process is confined too.
	folders.mustFail(t, "cmd", "/c", "cmd /c echo written^> ..\\others\\child.txt")

	if got := textOf(t, filepath.Join(folders.worktree, "inside.txt")); got != "written" {
		t.Errorf("inside.txt = %q", got)
	}
	if got := textOf(t, existing); got != "untouched" {
		t.Errorf("existing.txt = %q", got)
	}
	for _, name := range []string{"new.txt", "child.txt"} {
		if _, err := os.Stat(filepath.Join(folders.others, name)); err == nil {
			t.Errorf("%s was created outside the sandbox", name)
		}
	}
}

func TestASandboxedProcessCannotDeleteNorOpenWhatItMayNotWrite(t *testing.T) {
	folders := newSandboxFolders(t)
	existing := filepath.Join(folders.others, "existing.txt")
	writeText(t, existing, "untouched")

	// One file this test made; del succeeds whatever happens to it.
	_, _ = folders.run(t, "cmd", "/c", "del ..\\others\\existing.txt")
	if _, err := os.Stat(existing); err != nil {
		t.Fatalf("the sandbox deleted a file outside its folders: %v", err)
	}
	folders.mustFail(t, "cmd", "/c", "ren ..\\others\\existing.txt renamed.txt")
	// The user owns the file, yet the sandbox may not change its rights.
	folders.mustFail(t, "icacls", existing, "/grant", "*S-1-1-0:(M)")
	folders.mustFail(t, "icacls", existing, "/setintegritylevel", "L")

	if got := textOf(t, existing); got != "untouched" {
		t.Errorf("existing.txt = %q", got)
	}
}

// What a folder held before it was open, at any depth, is open too; what a
// link leads to is not.
func TestAFolderOpensWithWhatItHeldButNotWhatItLinksTo(t *testing.T) {
	folders := newSandboxFolders(t)
	nested := filepath.Join(folders.worktree, "nested", "deeper")
	makeFolder(t, nested)
	writeText(t, filepath.Join(nested, "existing.txt"), "before")
	outside := filepath.Join(folders.others, "outside.txt")
	writeText(t, outside, "untouched")
	link(t, filepath.Join(folders.worktree, "junction"), folders.others)

	folders.mustRun(t, "cmd", "/c", "echo after> nested\\deeper\\existing.txt")
	folders.mustRun(t, "cmd", "/c", "echo added> nested\\deeper\\new.txt")
	folders.mustRun(t, "cmd", "/c", "ren nested\\deeper\\existing.txt renamed.txt")
	folders.mustFail(t, "cmd", "/c", "echo changed> junction\\outside.txt")

	if got := textOf(t, filepath.Join(nested, "renamed.txt")); got != "after" {
		t.Errorf("renamed.txt = %q", got)
	}
	if got := textOf(t, outside); got != "untouched" {
		t.Errorf("outside.txt = %q", got)
	}
}

// link makes a junction, which needs no right, unlike a symbolic link.
func link(t *testing.T, name string, target string) {
	t.Helper()
	if output, err := exec.Command("cmd", "/c", "mklink", "/J", name, target).CombinedOutput(); err != nil {
		t.Fatalf("linking %s: %v\n%s", name, err, output)
	}
}

// A folder made at the root of a drive lets its owner change the files, but
// not label them.
func TestAFolderTheUserMayOnlyChangeOpensToo(t *testing.T) {
	folders := newSandboxFolders(t)
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	rights := "*" + user.User.Sid.String() + ":(OI)(CI)M"
	if output, err := exec.Command("icacls", folders.worktree, "/inheritance:r", "/grant:r", rights).CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v\n%s", err, output)
	}
	writeText(t, filepath.Join(folders.worktree, "existing.txt"), "before")

	folders.mustRun(t, "cmd", "/c", "echo after> existing.txt")
}
func TestProtectedPathsStayReadOnly(t *testing.T) {
	folders := newSandboxFolders(t)
	settings, hooks := filepath.Join(folders.worktree, "settings.json"), filepath.Join(folders.worktree, "hooks")
	writeText(t, settings, "original")
	makeFolder(t, hooks)
	folders.confinement.ProtectedPaths = []string{settings, hooks, filepath.Join(folders.worktree, "missing")}

	folders.mustRun(t, "cmd", "/c", "echo written> beside.txt")
	folders.mustRun(t, "cmd", "/c", "type settings.json")
	folders.mustFail(t, "cmd", "/c", "echo changed> settings.json")
	folders.mustFail(t, "cmd", "/c", "ren settings.json renamed.json")
	folders.mustFail(t, "cmd", "/c", "echo added> hooks\\hook.txt")
	folders.mustFail(t, "cmd", "/c", "ren hooks renamed")

	if got := textOf(t, settings); got != "original" {
		t.Errorf("settings.json = %q", got)
	}
}

func TestOpeningTwiceAddsNothing(t *testing.T) {
	folders := newSandboxFolders(t)
	makeFolder(t, folders.confinement.TemporaryFolder)
	settings := filepath.Join(folders.worktree, "settings.json")
	writeText(t, settings, "original")
	folders.confinement.ProtectedPaths = []string{settings}
	rights := func() string {
		descriptor, err := windows.GetNamedSecurityInfo(folders.worktree, windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.LABEL_SECURITY_INFORMATION)
		if err != nil {
			t.Fatal(err)
		}
		return descriptor.String()
	}

	before := rights()
	for _, wanted := range []func(string) bool{
		func(once string) bool { return once != before },
		func(twice string) bool { return twice == before },
	} {
		if _, err := folders.confinement.open(); err != nil {
			t.Fatal(err)
		}
		after := rights()
		if !wanted(after) {
			t.Fatalf("access rights went from %s to %s", before, after)
		}
		before = after
	}
}
func TestGitBashRunsInTheSandbox(t *testing.T) {
	bash := gitBash(t)
	for _, protecting := range []bool{false, true} {
		t.Run(fmt.Sprintf("protecting a path %t", protecting), func(t *testing.T) {
			folders := newSandboxFolders(t)
			if protecting {
				settings := filepath.Join(folders.worktree, "settings.json")
				writeText(t, settings, "original")
				folders.confinement.ProtectedPaths = []string{settings}
			}

			output := folders.mustRun(t, bash, "-c", `printf 'b\na\n' | sort | tr -d '\r' > sorted.txt && cat sorted.txt | wc -l && value=$(echo nested | sed s/nested/substituted/) && echo "$value" > /dev/null && echo "$value"`)
			if !strings.Contains(output, "substituted") {
				t.Errorf("output = %q, want the one of the pipes", output)
			}
			if got := textOf(t, filepath.Join(folders.worktree, "sorted.txt")); got != "a\nb" {
				t.Errorf("sorted.txt = %q", got)
			}
			// What Claude Code does for each command: a login shell and a here document.
			folders.mustRun(t, bash, "-l", "-c", "cat > document.txt <<'END'\ntext\nEND\ntest -s document.txt")
			folders.mustFail(t, bash, "-c", "echo written > ../others/new.txt")
		})
	}
}

// The programs of Git Bash share memory for the whole session of the user,
// which one started outside the sandbox keeps from those inside: they run from
// a copy, as do the hooks of git.
func TestGitAndItsBashRunInTheSandboxBesideAnotherOne(t *testing.T) {
	bash := gitBash(t)
	folders := newSandboxFolders(t)
	// After the folders, to stop before they go: Windows deletes no link to a
	// program that runs.
	startFreeBash(t, bash)
	folders.confinement.GitCopiesFolder = filepath.Join(filepath.Dir(folders.others), "copies")
	folders.confinement.GitBashVariable = "SANDBOX_BASH"
	gittest.Run(t, folders.worktree, "init", "--quiet")
	gittest.WriteFile(t, folders.worktree, ".git/hooks/pre-commit", "#!/bin/sh\necho hook | cat > hook.txt\n")
	folders.confinement.ProtectedPaths = []string{filepath.Join(folders.worktree, ".git", "hooks")}
	started := time.Now()
	if err := folders.confinement.Open(); err != nil {
		t.Fatal(err)
	}
	t.Logf("copying Git took %s", time.Since(started))

	_, copied, _ := folders.confinement.gitCopy()
	folders.mustRun(t, filepath.Join(copied, "bin", "bash.exe"), "-c", "echo text | cat | cat > piped.txt && test -s piped.txt")
	told := "SANDBOX_BASH=" + filepath.Join(copied, "bin", "bash.exe")
	if environment := folders.confinement.Environment(os.Environ()); !slices.Contains(environment, told) {
		t.Errorf("the environment lacks %s", told)
	}
	folders.mustRun(t, filepath.Join(copied, "bin", "bash.exe"), "-l", "-c", "git --version | cat")
	folders.mustRun(t, "cmd", "/c", "git -c user.name=Test -c user.email=test@example.com commit --quiet --allow-empty --message first")
	if got := textOf(t, filepath.Join(folders.worktree, "hook.txt")); got != "hook" {
		t.Errorf("hook.txt = %q", got)
	}
	folders.mustFail(t, "cmd", "/c", "echo changed> "+filepath.Join(copied, "cmd", "new.txt"))

	started = time.Now()
	if err := folders.confinement.Open(); err != nil {
		t.Fatal(err)
	}
	if again := time.Since(started); again > time.Second {
		t.Errorf("opening again took %s, want the copy used again", again)
	}
}

// startFreeBash keeps a Git Bash running outside the sandbox.
func startFreeBash(t *testing.T, bash string) {
	t.Helper()
	free := exec.Command(bash, "-c", "echo ready; read line")
	input, err := free.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := free.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := free.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = input.Close()
		_ = free.Wait()
	})
	if _, err := output.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
}
func TestGitCommitsInALinkedWorktree(t *testing.T) {
	folders := newSandboxFolders(t)
	git := program(t, "git")
	repository := filepath.Join(folders.others, "repository")
	makeFolder(t, repository)
	gittest.Run(t, repository, "init", "--quiet")
	gittest.Run(t, repository, "config", "user.name", "Test")
	gittest.Run(t, repository, "config", "user.email", "test@example.com")
	gittest.Run(t, repository, "commit", "--quiet", "--allow-empty", "--message", "first")
	linked := filepath.Join(filepath.Dir(folders.others), "linked")
	gittest.Run(t, repository, "worktree", "add", "--quiet", "-b", "feature", linked)
	gitDirectory := filepath.Join(repository, ".git")
	folders.worktree = linked
	folders.confinement.WritableFolders = []string{linked, gitDirectory}
	folders.confinement.ProtectedPaths = []string{filepath.Join(gitDirectory, "hooks"), filepath.Join(gitDirectory, "config")}
	writeText(t, filepath.Join(linked, "file.txt"), "text")

	folders.mustRun(t, git, "add", "file.txt")
	folders.mustRun(t, git, "commit", "--quiet", "--message", "second")
	if subject := folders.mustRun(t, git, "log", "-1", "--format=%s"); !strings.Contains(subject, "second") {
		t.Errorf("last commit = %q", subject)
	}
	folders.mustFail(t, git, "config", "core.hooksPath", "elsewhere")
}

func TestNodeRunsInTheSandbox(t *testing.T) {
	folders := newSandboxFolders(t)
	output := folders.mustRun(t, program(t, "node"), "-e", `
const { writeFileSync } = require('fs');
const { execFileSync } = require('child_process');
const { createServer, connect } = require('net');
writeFileSync('node.txt', 'written');
console.log(execFileSync(process.execPath, ['-p', '"child runs"']).toString());
const server = createServer((socket) => socket.end('served')).listen(0, '127.0.0.1', () => {
  connect(server.address().port, '127.0.0.1').on('data', (data) => console.log(data.toString())).on('close', () => server.close());
});`)
	for _, expected := range []string{"child runs", "served"} {
		if !strings.Contains(output, expected) {
			t.Errorf("output = %q, want %q", output, expected)
		}
	}
}

// Claude Code keeps its state in a file of the home folder. It writes another
// one then renames it, which the sandbox refuses there, or else writes in place.
func TestAWritableFileIsWrittenInPlaceOnly(t *testing.T) {
	folders := newSandboxFolders(t)
	state := filepath.Join(folders.others, "state.json")
	writeText(t, state, "before")
	folders.confinement.WritableFiles = []string{state, filepath.Join(folders.others, "missing.json")}

	folders.mustFail(t, "cmd", "/c", "echo after> ..\\others\\state.json.new")
	folders.mustRun(t, "cmd", "/c", "echo after> ..\\others\\state.json")

	if got := textOf(t, state); got != "after" {
		t.Errorf("state.json = %q", got)
	}
}

func TestClaudeCodeStartsInTheSandbox(t *testing.T) {
	folders := newSandboxFolders(t)
	if output := folders.mustRun(t, program(t, "claude"), "--version"); !strings.Contains(output, "Claude Code") {
		t.Errorf("output = %q", output)
	}
}

func BenchmarkOpeningALargeFolder(b *testing.B) {
	const folderCount, filesPerFolder = 500, 100
	for b.Loop() {
		b.StopTimer()
		folders := newSandboxFolders(b)
		for folder := range folderCount {
			directory := filepath.Join(folders.worktree, fmt.Sprintf("folder-%d", folder))
			makeFolder(b, directory)
			for file := range filesPerFolder {
				writeText(b, filepath.Join(directory, fmt.Sprintf("file-%d", file)), "")
			}
		}
		makeFolder(b, folders.confinement.TemporaryFolder)
		b.StartTimer()
		if _, err := folders.confinement.open(); err != nil {
			b.Fatal(err)
		}
	}
}

func TestTheCachesOpenWithoutHoldingUpTheAgent(t *testing.T) {
	folders := newSandboxFolders(t)
	cache := filepath.Join(filepath.Dir(folders.worktree), "cache")
	makeFolder(t, filepath.Join(cache, "nested"))
	writeText(t, filepath.Join(cache, "nested", "existing.txt"), "before")
	folders.confinement.CacheFolders = []string{cache, filepath.Join(cache, "missing")}

	openingCaches.Lock()
	err := folders.confinement.Open()
	if err == nil {
		folders.mustFail(t, "cmd", "/c", "echo early> ..\\cache\\new.txt")
	}
	openingCaches.Unlock()
	if err != nil {
		t.Fatal(err)
	}

	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		opened, err := hasLabel(cache, openFolderLabel)
		if err != nil {
			t.Fatal(err)
		}
		if opened {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the cache stays closed")
		}
	}
	folders.mustRun(t, "cmd", "/c", "echo after> ..\\cache\\nested\\existing.txt")
}

func TestATreeIsLinkedWithoutOpeningItToTheSandbox(t *testing.T) {
	folders := newSandboxFolders(t)
	original := filepath.Join(folders.others, "bin", "program.txt")
	makeFolder(t, filepath.Dir(original))
	writeText(t, original, "untouched")
	linked := filepath.Join(filepath.Dir(folders.others), "linked")

	if err := linkTree(folders.others, linked); err != nil {
		t.Fatal(err)
	}

	first, _ := os.Stat(original)
	second, err := os.Stat(filepath.Join(linked, "bin", "program.txt"))
	if err != nil || !os.SameFile(first, second) {
		t.Fatalf("the file is not a link: %v", err)
	}
	folders.mustFail(t, "cmd", "/c", "echo changed> ..\\linked\\bin\\program.txt")
	copied := filepath.Join(linked, "copy.txt")
	if err := copyFile(original, copied); err != nil || textOf(t, copied) != "untouched" {
		t.Fatalf("copyFile() error = %v", err)
	}
}

// Two applications, the installed one and one in development, may copy Git at
// the same time: the second finds the copy of the first.
func TestACopyOfGitFinishedTwiceKeepsTheFirst(t *testing.T) {
	folder := t.TempDir()
	copied := filepath.Join(folder, "git-copy")
	for _, copy := range []string{copied, filepath.Join(folder, "partial-1")} {
		if err := os.MkdirAll(filepath.Join(copy, "cmd"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(copy, "cmd", "git.exe"), []byte(copy), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := settleCopy(filepath.Join(folder, "partial-1"), copied); err != nil {
		t.Fatalf("settleCopy() = %v", err)
	}
	if content, _ := os.ReadFile(filepath.Join(copied, "cmd", "git.exe")); string(content) != copied {
		t.Fatalf("the copy holds %q", content)
	}
	if _, err := os.Stat(filepath.Join(folder, "partial-1")); !os.IsNotExist(err) {
		t.Fatalf("the second copy stays: %v", err)
	}
	if err := settleCopy(filepath.Join(folder, "partial-2"), filepath.Join(folder, "git-other")); err == nil {
		t.Fatal("settleCopy() of a missing copy succeeded")
	}
}

// A program of an open folder, such as the Go toolchain in the cache of
// modules, keeps running at the level of whoever starts it: medium for a
// user, high for an administrator.
func TestAProgramOfAnOpenFolderRunsAtTheLevelOfTheUser(t *testing.T) {
	folder := t.TempDir()
	original := filepath.Join(os.Getenv("SystemRoot"), "System32", "whoami.exe")
	program := filepath.Join(folder, "whoami.exe")
	if err := copyFile(original, program); err != nil {
		t.Fatal(err)
	}
	writeText(t, filepath.Join(folder, "data.txt"), "data")
	if err := openFolder(folder, nil); err != nil {
		t.Fatalf("openFolder() = %v", err)
	}
	if labelled, err := hasLabel(filepath.Join(folder, "data.txt"), openFileLabel); err != nil || !labelled {
		t.Fatalf("data.txt is not open: %v", err)
	}
	if expected, level := integrityLevelOf(t, original), integrityLevelOf(t, program); level != expected {
		t.Fatalf("the program runs at %s, not at %s", level, expected)
	}
}

// integrityLevelOf runs a copy of whoami and returns the level it runs at.
func integrityLevelOf(t *testing.T, whoami string) string {
	t.Helper()
	output, err := exec.Command(whoami, "/groups", "/fo", "csv", "/nh").CombinedOutput()
	if err != nil {
		t.Fatalf("running %s: %v\n%s", whoami, err, output)
	}
	const levelPrefix = "S-1-16-"
	for line := range strings.Lines(string(output)) {
		for field := range strings.SplitSeq(line, ",") {
			if level := strings.Trim(strings.TrimSpace(field), "\""); strings.HasPrefix(level, levelPrefix) {
				return level
			}
		}
	}
	t.Fatalf("%s tells no level:\n%s", whoami, output)
	return ""
}

// As TestAJunctionInPlaceOfAFolderOpensNothing, for an agent: Overdrive starts
// it from the confinement alone.
func TestAnAgentDoesNotStartWithAJunctionInPlaceOfAFolder(t *testing.T) {
	for _, replaced := range []string{"temporary", "worktree", "configuration"} {
		t.Run(replaced, func(t *testing.T) {
			folders := newSandboxFolders(t)
			root := filepath.Dir(folders.worktree)
			folders.confinement.WritableFolders = append(folders.confinement.WritableFolders, filepath.Join(root, "configuration"))
			junction := filepath.Join(root, replaced)
			if err := os.RemoveAll(junction); err != nil {
				t.Fatal(err)
			}
			link(t, junction, folders.others)

			if _, release, err := folders.confinement.Prepare(); err == nil {
				release()
				t.Error("the agent would start")
			} else if !strings.Contains(err.Error(), junction) {
				t.Errorf("error = %v, want %s named", err, junction)
			}
			if labelled, err := hasLabel(folders.others, openFolderLabel); err != nil || labelled {
				t.Errorf("what the junction leads to is open: %t, %v", labelled, err)
			}
		})
	}
}

// A cache may be missing, so the agent starts without one that is a junction.
func TestACacheReplacedByAJunctionStaysClosed(t *testing.T) {
	folders := newSandboxFolders(t)
	root := filepath.Dir(folders.worktree)
	junction, cache := filepath.Join(root, "junction"), filepath.Join(root, "cache")
	link(t, junction, folders.others)
	makeFolder(t, cache)
	folders.confinement.CacheFolders = []string{junction, cache}

	folders.confinement.openCaches()

	if labelled, err := hasLabel(folders.others, openFolderLabel); err != nil || labelled {
		t.Errorf("what the junction leads to is open: %t, %v", labelled, err)
	}
	if labelled, err := hasLabel(cache, openFolderLabel); err != nil || !labelled {
		t.Errorf("the other cache is open: %t, %v", labelled, err)
	}
	folders.mustFail(t, "cmd", "/c", "echo written> ..\\others\\new.txt")
}

// Without the right to make symbolic links, a file cannot become one.
func TestAWritableFileThatIsALinkKeepsTheAgentFromStarting(t *testing.T) {
	folders := newSandboxFolders(t)
	outside, state := filepath.Join(folders.others, "outside.txt"), filepath.Join(folders.others, "state.json")
	writeText(t, outside, "untouched")
	if err := os.Symlink(outside, state); err != nil {
		t.Skip("no links here:", err)
	}
	folders.confinement.WritableFiles = []string{state}

	if _, release, err := folders.confinement.Prepare(); err == nil {
		release()
		t.Error("the agent would start")
	}
	if labelled, err := hasLabel(outside, openFileLabel); err != nil || labelled {
		t.Errorf("what the link leads to is open: %t, %v", labelled, err)
	}
}

// A program of the low level may turn an empty folder it writes to into a
// junction.
func TestAJunctionInPlaceOfAFolderOpensNothing(t *testing.T) {
	for _, replaced := range []string{"temporary", "worktree"} {
		t.Run(replaced, func(t *testing.T) {
			folders := newSandboxFolders(t)
			junction := filepath.Join(filepath.Dir(folders.worktree), replaced)
			if err := os.RemoveAll(junction); err != nil {
				t.Fatal(err)
			}
			if output, err := exec.Command("cmd", "/c", "mklink", "/J", junction, folders.others).CombinedOutput(); err != nil {
				t.Fatalf("%s, %v", output, err)
			}
			if release, err := (Command{Confinement: folders.confinement}).Apply(exec.Command("cmd", "/c", "exit 0")); err == nil {
				_ = release()
				t.Error("the command would start")
			}
			if labelled, err := hasLabel(folders.others, openFolderLabel); err != nil || labelled {
				t.Errorf("what the junction leads to is open: %t, %v", labelled, err)
			}
		})
	}
}
