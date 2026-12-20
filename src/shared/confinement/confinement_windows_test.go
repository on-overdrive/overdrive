//go:build windows

package confinement

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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

func TestASandboxedProcessCannotRenameNorOpenWhatItMayNotWrite(t *testing.T) {
	folders := newSandboxFolders(t)
	existing := filepath.Join(folders.others, "existing.txt")
	writeText(t, existing, "untouched")

	// Renaming takes the same right as deleting.
	folders.mustFail(t, "cmd", "/c", "ren ..\\others\\existing.txt renamed.txt")
	// The user owns the file, yet the sandbox may not change its rights.
	folders.mustFail(t, "icacls", existing, "/grant", "*S-1-1-0:(M)")

	if got := textOf(t, existing); got != "untouched" {
		t.Errorf("existing.txt = %q", got)
	}
}

func TestASandboxDoesNotReachTheFolderOfAnother(t *testing.T) {
	first, second := newSandboxFolders(t), newSandboxFolders(t)
	second.mustRun(t, "cmd", "/c", "echo second> own.txt")

	first.mustFail(t, "cmd", "/c", "echo first> "+filepath.Join(second.worktree, "own.txt"))

	if got := textOf(t, filepath.Join(second.worktree, "own.txt")); got != "second" {
		t.Errorf("own.txt = %q", got)
	}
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

func TestGrantingTwiceAddsNothing(t *testing.T) {
	folders := newSandboxFolders(t)
	settings := filepath.Join(folders.worktree, "settings.json")
	writeText(t, settings, "original")
	folders.confinement.ProtectedPaths = []string{settings}
	counts := func() [2]uint16 {
		var result [2]uint16
		for index, path := range []string{folders.worktree, settings} {
			descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
			if err != nil {
				t.Fatal(err)
			}
			list, _, err := descriptor.DACL()
			if err != nil {
				t.Fatal(err)
			}
			result[index] = list.AceCount
		}
		return result
	}

	before := counts()
	if _, err := folders.confinement.grant(); err != nil {
		t.Fatal(err)
	}
	once := counts()
	if _, err := folders.confinement.grant(); err != nil {
		t.Fatal(err)
	}

	if once == before {
		t.Fatal("granting added no entry")
	}
	if twice := counts(); twice != once {
		t.Fatalf("entries = %v after a second grant, want %v", twice, once)
	}
}

func TestGitBashRunsInTheSandbox(t *testing.T) {
	folders := newSandboxFolders(t)
	bash := gitBash(t)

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
}

// The programs of Git Bash share memory for the whole session of the user:
// one started before, outside the sandbox, must not get in the way.
func TestGitBashRunsInTheSandboxBesideAnotherOne(t *testing.T) {
	folders := newSandboxFolders(t)
	bash := gitBash(t)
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

	folders.mustRun(t, bash, "-c", "echo text | cat | cat > piped.txt && test -s piped.txt")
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

func BenchmarkGrantingALargeFolder(b *testing.B) {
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
		b.StartTimer()
		if _, err := folders.confinement.grant(); err != nil {
			b.Fatal(err)
		}
	}
}
