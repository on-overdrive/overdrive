package checks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// checkInSandbox runs a command as the checks of an agent in a sandbox.
func checkInSandbox(t *testing.T, directory string, command string, sandbox *Sandbox) (Outcome, error) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	service := NewService(memorySettings{})
	if err := service.Save("project", command); err != nil {
		t.Fatal(err)
	}
	return Run(context.Background(), service, Request{ProjectID: "project", Directory: directory, Command: true, Sandbox: sandbox})
}

func sandboxOf(t *testing.T, writable string, allowed func(string) (bool, error)) *Sandbox {
	t.Helper()
	return &Sandbox{
		Confinement:      confinement.Command{Confinement: confinement.Confinement{WritableFolders: []string{writable}}},
		TemporaryFolders: filepath.Join(t.TempDir(), "temporary"), Allowed: allowed,
	}
}

func nothingAllowed(string) (bool, error) { return false, nil }

func committedRepository(t *testing.T) string {
	t.Helper()
	directory := gittest.NewRepository(t)
	gittest.WriteFile(t, directory, "README.md", "read\n")
	gittest.Run(t, directory, "add", ".")
	gittest.Run(t, directory, "commit", "--quiet", "-m", "files")
	return directory
}

func TestChecksWithoutTheirSandboxDoNotRun(t *testing.T) {
	directory := committedRepository(t)
	ran := filepath.Join(t.TempDir(), "ran")
	missing := filepath.Join(t.TempDir(), "missing")

	outcome, err := checkInSandbox(t, directory, "echo ran > '"+ran+"'", sandboxOf(t, missing, nothingAllowed))

	if err == nil || outcome.Passed || !strings.Contains(err.Error(), "could not start") || !strings.Contains(err.Error(), "missing") {
		t.Errorf("outcome = %+v, %v, want the reason", outcome, err)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("the checks ran without their sandbox")
	}
}

// An agent may write to the shared temporary folder, and replace what is made
// there.
func TestTheTemporaryFolderOfTheChecksIsNotAmongThoseOfAgents(t *testing.T) {
	directory := committedRepository(t)
	shared := t.TempDir()
	t.Setenv("TMPDIR", shared)
	sandbox := sandboxOf(t, directory, nothingAllowed)
	// Fails where no sandbox can start, once the folder is made.
	_, _ = checkInSandbox(t, directory, "true", sandbox)
	if left, err := os.ReadDir(shared); err != nil || len(left) > 0 {
		t.Errorf("the shared temporary folder holds %v, %v", left, err)
	}
	if left, err := os.ReadDir(sandbox.TemporaryFolders); err != nil || len(left) > 0 {
		t.Errorf("the folder of Overdrive holds %v, %v, want it made and empty again", left, err)
	}

	sandbox.TemporaryFolders = ""
	ran := filepath.Join(directory, "ran")
	if outcome, err := checkInSandbox(t, directory, "echo ran > '"+ran+"'", sandbox); err == nil {
		t.Errorf("outcome = %+v without a place for the temporary folder", outcome)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("the checks ran")
	}
}

func TestChecksDoNotRunWhenWhatIsAllowedCannotBeRead(t *testing.T) {
	directory := committedRepository(t)
	ran := filepath.Join(t.TempDir(), "ran")
	failure := errors.New("no database")

	_, err := checkInSandbox(t, directory, "echo ran > '"+ran+"'", sandboxOf(t, directory, func(string) (bool, error) { return false, failure }))

	if !errors.Is(err, failure) {
		t.Errorf("error = %v", err)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("the checks ran")
	}
}

func TestOnlyTheAllowedCommandRunsOutsideTheSandbox(t *testing.T) {
	directory := committedRepository(t)
	folder := t.TempDir()
	command := "echo ran > '" + filepath.Join(folder, "ran") + "'"
	allowed := func(asked string) (bool, error) { return asked == command, nil }
	// A sandbox that cannot start tells the two apart anywhere.
	sandbox := sandboxOf(t, filepath.Join(folder, "missing"), allowed)

	outcome, err := checkInSandbox(t, directory, command, sandbox)
	if err != nil || !outcome.Passed || !outcome.Unconfined {
		t.Errorf("outcome = %+v, %v, want it to run outside and say so", outcome, err)
	}
	if outcome, err := checkInSandbox(t, directory, command+" ", sandbox); err != nil || !outcome.Unconfined {
		t.Errorf("outcome = %+v, %v: the spaces around a command are not kept", outcome, err)
	}
	if outcome, err := checkInSandbox(t, directory, command+"; true", sandbox); err == nil || outcome.Unconfined {
		t.Errorf("outcome = %+v, %v: another command ran outside", outcome, err)
	}
}

func TestChecksOfAFreeAgentSayNothingOfASandbox(t *testing.T) {
	outcome, err := checkInSandbox(t, committedRepository(t), "echo broken; exit 1", nil)

	if err != nil || outcome.Passed || outcome.Unconfined || strings.Contains(outcome.Output, "sandbox") {
		t.Errorf("outcome = %+v, %v", outcome, err)
	}
}

func TestChecksInTheSandbox(t *testing.T) {
	directory := committedRepository(t)
	gittest.WriteFile(t, directory, ".gitignore", "made\n")
	gittest.Run(t, directory, "add", ".")
	gittest.Run(t, directory, "commit", "--quiet", "-m", "ignore")
	outside := filepath.Join(t.TempDir(), "outside")
	sandbox := sandboxOf(t, directory, nothingAllowed)
	outcome, err := checkInSandbox(t, directory, `echo made > made && echo more > "$TMPDIR/more" && cat made`, sandbox)
	if err != nil && os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") == "" {
		t.Skip("no sandbox can start here, as in another one:", err)
	}
	if err != nil || !outcome.Passed || outcome.Unconfined || outcome.Changed || strings.TrimSpace(outcome.Output) != "made" {
		t.Errorf("outcome = %+v, %v", outcome, err)
	}

	if outcome, err = checkInSandbox(t, directory, `echo "$TMPDIR"`, sandbox); err != nil || !strings.Contains(outcome.Output, filepath.Base(filepath.Dir(sandbox.TemporaryFolders))) {
		t.Errorf("outcome = %+v, %v, want a folder in %s", outcome, err, sandbox.TemporaryFolders)
	}

	command := "echo changed > '" + outside + "'"
	outcome, err = checkInSandbox(t, directory, command, sandbox)
	if err != nil || outcome.Passed {
		t.Errorf("outcome = %+v, %v", outcome, err)
	}
	for _, expected := range []string{"local ports only", "Docker", "sandbox_run", "Always for this project", command} {
		if !strings.Contains(outcome.Output, expected) {
			t.Errorf("the output lacks %q:\n%s", expected, outcome.Output)
		}
	}
	if _, err := os.Stat(outside); err == nil {
		t.Error("the checks wrote outside")
	}
}

func TestTheAdviceNamesNoWayOutThatWindowsLacks(t *testing.T) {
	if advice := sandboxAdvice("windows", "npm test"); strings.Contains(advice, "sandbox_run") || strings.Contains(advice, "Docker") {
		t.Errorf("advice = %s", advice)
	}
}

// The hooks of a worktree are written by the agent, and git runs them with the
// rights of Overdrive.
func TestTheChecksOfASandboxedAgentRunNoHook(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hooks are scripts of a Unix shell")
	}
	for name, sandboxed := range map[string]bool{"sandboxed": true, "free": false} {
		t.Run(name, func(t *testing.T) {
			repository := newForked(t)
			started := filepath.Join(t.TempDir(), "started")
			for _, hook := range []string{"pre-merge-commit", "commit-msg", "post-merge", "pre-push", "reference-transaction", "post-index-change"} {
				gittest.WriteFile(t, repository.directory, "hooks/"+hook, "#!/bin/sh\necho "+hook+" >> '"+started+"'\n")
				if err := os.Chmod(filepath.Join(repository.directory, "hooks", hook), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			gittest.Run(t, repository.directory, "config", "core.hooksPath", "hooks")
			_ = os.Remove(started)
			request := Request{
				ProjectID: "project", Directory: repository.directory, Command: true, LatestBase: true,
				Bases: func() (Candidates, error) { return Candidates{Branches: []string{"main"}}, nil },
			}
			if sandboxed {
				request.Sandbox = sandboxOf(t, repository.directory, func(string) (bool, error) { return true, nil })
			}
			service := NewService(memorySettings{})
			if err := service.Save("project", ":"); err != nil {
				t.Fatal(err)
			}
			outcome, err := Run(context.Background(), service, request)
			if err != nil || told(outcome.Base) != "merged and pushed" {
				t.Fatalf("outcome = %+v, %v", outcome, err)
			}
			content, _ := os.ReadFile(started)
			if ran := string(content); sandboxed && ran != "" {
				t.Errorf("hooks ran:\n%s", ran)
			} else if !sandboxed && (!strings.Contains(ran, "post-merge") || !strings.Contains(ran, "pre-push")) {
				t.Errorf("the hooks of a free agent ran: %q, want them as before", ran)
			}
		})
	}
}

func TestChangingTheCommandEndsWhatTheUserAllowedForThePreviousOne(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	directory := committedRepository(t)
	sandbox := sandboxOf(t, filepath.Join(t.TempDir(), "missing"), func(command string) (bool, error) { return command == "echo allowed", nil })
	service := NewService(memorySettings{})
	run := func(command string) (Outcome, error) {
		if err := service.Save("project", command); err != nil {
			t.Fatal(err)
		}
		return Run(context.Background(), service, Request{ProjectID: "project", Directory: directory, Command: true, Sandbox: sandbox})
	}
	// The spaces a field may leave around it make no other command.
	if outcome, err := run(" echo allowed "); err != nil || !outcome.Unconfined {
		t.Errorf("allowed: %+v, %v", outcome, err)
	}
	// Its sandbox cannot start here: it would run only if it were still allowed.
	if outcome, err := run("echo allowed && echo more"); err == nil || outcome.Unconfined {
		t.Errorf("changed: %+v, %v", outcome, err)
	}
	if outcome, err := run("echo allowed"); err != nil || !outcome.Unconfined {
		t.Errorf("as before: %+v, %v", outcome, err)
	}
}
