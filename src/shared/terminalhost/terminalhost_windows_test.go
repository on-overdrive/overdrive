//go:build windows

package terminalhost

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

const hostArgument = "act-as-terminal-host"

const testTimeout = 20 * time.Second

func TestMain(main *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == hostArgument {
		if err := Serve(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(main.Run())
}

func powershell(script string) Specification {
	return Specification{
		Program:     filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
		Arguments:   []string{"-NoLogo", "-NoProfile", "-Command", script},
		Directory:   os.TempDir(),
		Environment: os.Environ(),
		Columns:     80, Rows: 24,
	}
}

func readUntil(t *testing.T, process Process, text string) {
	t.Helper()
	found := make(chan string, 1)
	go func() {
		var output strings.Builder
		buffer := make([]byte, 256)
		for !strings.Contains(output.String(), text) {
			count, err := process.Read(buffer)
			output.Write(buffer[:count])
			if err != nil {
				break
			}
		}
		found <- output.String()
	}()
	select {
	case output := <-found:
		if !strings.Contains(output, text) {
			t.Fatalf("%q never appeared in %q", text, output)
		}
	case <-time.After(testTimeout):
		t.Fatalf("%q never appeared", text)
	}
}

func TestADetachedHostOutlivesTheApplicationOnWindows(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Next to the test binary: a link cannot cross volumes.
	directory, err := os.MkdirTemp(filepath.Dir(executable), "host-*")
	if err != nil {
		t.Fatal(err)
	}
	first := &Launcher{executable: executable, directory: directory, arguments: []string{hostArgument}}
	waiting := powershell(`Write-Output before; $line = Read-Host; Write-Output "got $line"; Start-Sleep 5`)
	waiting.Label = []byte("waiting")
	process, err := first.Spawn(waiting)
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	if first.host == nil {
		t.Fatal("the process runs in the application, not in a host")
	}
	readUntil(t, process, "before")

	if kept, err := first.Detach(); err != nil || len(kept) != 1 {
		t.Fatalf("Detach() = %d processes, %v, want 1", len(kept), err)
	}
	_ = first.host.connection.Close()

	second := &Launcher{executable: executable, directory: directory, arguments: first.arguments}
	attached, err := second.Reattach()
	if err != nil || len(attached) != 1 {
		t.Fatalf("Reattach() = %d processes, %v, want 1", len(attached), err)
	}
	t.Cleanup(func() {
		_ = second.host.connection.Close()
		// The host lets go of its link once it stops.
		time.Sleep(time.Second)
		_ = os.RemoveAll(directory)
	})
	if !strings.Contains(string(attached[0].History), "before") {
		t.Fatalf("history %q misses the output of before", attached[0].History)
	}
	if err := attached[0].Process.Write([]byte("after\r")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	readUntil(t, attached[0].Process, "got after")
}

func TestAConfinedTerminalWritesOnlyToItsFolders(t *testing.T) {
	root := t.TempDir()
	worktree, outside := filepath.Join(root, "worktree"), filepath.Join(root, "outside")
	for _, folder := range []string{worktree, outside} {
		if err := os.Mkdir(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	confined := powershell(`Set-Content inside.txt written; ` +
		`try { Set-Content -ErrorAction Stop ..\outside\refused.txt written; 'outside open' } catch { 'outside closed' }`)
	confined.Directory = worktree
	confined.Confinement = &confinement.Confinement{
		WritableFolders: []string{worktree},
		TemporaryFolder: filepath.Join(root, "temporary"),
	}

	process, err := Local{}.Spawn(confined)
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	defer process.Close()
	readUntil(t, process, "outside closed")

	if _, err := os.Stat(filepath.Join(worktree, "inside.txt")); err != nil {
		t.Errorf("the worktree is not writable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "refused.txt")); err == nil {
		t.Error("the process wrote outside its worktree")
	}
}

func TestAHostThatCannotConfineIsReplacedAndKeepsItsProcesses(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	directory, err := os.MkdirTemp(filepath.Dir(executable), "host-*")
	if err != nil {
		t.Fatal(err)
	}
	first := &Launcher{executable: executable, directory: directory, arguments: []string{hostArgument}}
	const waitForInput = `Write-Output before; $line = Read-Host; Write-Output "got $line"; Start-Sleep 5`
	process, err := first.Spawn(powershell(waitForInput))
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	readUntil(t, process, "before")
	earlier := first.host
	// As a host started by a version without the sandbox.
	earlier.confines = false

	root := t.TempDir()
	confined := powershell(waitForInput)
	confined.Directory = root
	confined.Confinement = &confinement.Confinement{WritableFolders: []string{root}, TemporaryFolder: filepath.Join(root, "temporary")}
	sandboxed, err := first.Spawn(confined)
	if err != nil {
		t.Fatalf("Spawn() of a confined process: %v", err)
	}
	if first.host == earlier || !earlier.alive() {
		t.Fatal("the confined process needs a host of its own, beside the earlier one")
	}
	readUntil(t, sandboxed, "before")

	if kept, err := first.Detach(); err != nil || len(kept) != 2 {
		t.Fatalf("Detach() = %d processes, %v, want 2", len(kept), err)
	}
	second := &Launcher{executable: executable, directory: directory, arguments: first.arguments}
	attached, err := second.Reattach()
	if err != nil || len(attached) != 2 {
		t.Fatalf("Reattach() = %d processes, %v, want 2", len(attached), err)
	}
	t.Cleanup(func() {
		_ = second.host.connection.Close()
		for _, replaced := range second.earlier {
			_ = replaced.host.connection.Close()
		}
		time.Sleep(time.Second)
		_ = os.RemoveAll(directory)
	})
	for _, found := range attached {
		if err := found.Process.Write([]byte("after\r")); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
		readUntil(t, found.Process, "got after")
	}
}
