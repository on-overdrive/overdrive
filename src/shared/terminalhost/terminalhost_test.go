//go:build !windows

package terminalhost

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// hostArgument makes the test binary act as the host the launcher starts.
const hostArgument = "act-as-terminal-host"

const testTimeout = 10 * time.Second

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

func newTestLauncher(t *testing.T) *Launcher {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Next to the test binary: a link cannot cross volumes.
	directory, err := os.MkdirTemp(filepath.Dir(executable), "host-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	launcher := &Launcher{executable: executable, directory: directory, arguments: []string{hostArgument}}
	t.Cleanup(func() {
		if launcher.host != nil {
			_ = launcher.host.connection.Close()
		}
	})
	return launcher
}

func shell(script string) Specification {
	return Specification{
		Program: "/bin/sh", Arguments: []string{"-c", script}, Directory: "/",
		Environment: []string{"PATH=/usr/bin:/bin"}, Columns: 80, Rows: 24,
	}
}

// outputOf reads a process to its end and returns its output and exit code.
func outputOf(t *testing.T, process Process) (string, int) {
	t.Helper()
	type result struct {
		output string
		code   int
	}
	finished := make(chan result, 1)
	go func() {
		var output strings.Builder
		buffer := make([]byte, 64)
		for {
			count, err := process.Read(buffer)
			output.Write(buffer[:count])
			if err != nil {
				break
			}
		}
		finished <- result{output.String(), process.Wait()}
	}()
	select {
	case done := <-finished:
		return done.output, done.code
	case <-time.After(testTimeout):
		t.Fatal("the process did not end")
		return "", 0
	}
}

func TestHostRunsAProcessWithItsInputSizeAndExitCode(t *testing.T) {
	launcher := newTestLauncher(t)

	process, err := launcher.Spawn(shell(`read line; echo "got $line"; stty size; echo "parent $PPID"; exit 3`))
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	if launcher.host == nil {
		t.Fatal("the process does not run in a host")
	}
	if err := process.Resize(100, 40); err != nil {
		t.Fatalf("Resize() error = %v", err)
	}
	if err := process.Write([]byte("hello\n")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	output, code := outputOf(t, process)
	if !strings.Contains(output, "got hello") || !strings.Contains(output, "40 100") || code != 3 {
		t.Fatalf("output %q, code %d; want the input echoed, a 40 by 100 terminal and code 3", output, code)
	}
	if strings.Contains(output, fmt.Sprintf("parent %d\r", os.Getpid())) {
		t.Fatalf("output %q shows a child of the application", output)
	}
}

func TestHostReportsACommandThatCannotStart(t *testing.T) {
	specification := shell("")
	specification.Program = filepath.Join(t.TempDir(), "missing")

	if _, err := newTestLauncher(t).Spawn(specification); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("Spawn() error = %v, want one naming the program", err)
	}
}

func TestClosingStopsAProcessOfTheHost(t *testing.T) {
	process, err := newTestLauncher(t).Spawn(shell("sleep 60"))
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	process.Close()
	outputOf(t, process)
}

func TestProcessesEndWithTheirHostAndAnotherOneStarts(t *testing.T) {
	launcher := newTestLauncher(t)
	process, err := launcher.Spawn(shell("sleep 60"))
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	first := launcher.host
	if first == nil {
		t.Fatal("the process does not run in a host")
	}

	_ = first.connection.Close()
	if _, code := outputOf(t, process); code != lostExitCode {
		t.Fatalf("exit code %d, want %d", code, lostExitCode)
	}

	next, err := launcher.Spawn(shell("echo again"))
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	if output, _ := outputOf(t, next); !strings.Contains(output, "again") || launcher.host == first {
		t.Fatalf("output %q, want a process of a new host", output)
	}
}

func TestTerminalsRunInTheApplicationWhenNoHostStarts(t *testing.T) {
	launcher := newTestLauncher(t)
	launcher.executable = "/usr/bin/false"

	process, err := launcher.Spawn(shell("echo here"))
	if err != nil {
		t.Fatalf("Spawn() error = %v", err)
	}
	if output, _ := outputOf(t, process); !strings.Contains(output, "here") || launcher.host != nil {
		t.Fatalf("output %q, want a process without a host", output)
	}
}

func TestTheHostRunsFromALinkReplacedWithEachVersion(t *testing.T) {
	directory := t.TempDir()
	executable := filepath.Join(directory, "application")
	links := filepath.Join(directory, "host")
	link := func(content string) string {
		t.Helper()
		// An update renames a new file over the application.
		if err := os.WriteFile(executable+".new", []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(executable+".new", executable); err != nil {
			t.Fatal(err)
		}
		target, err := linkExecutable(executable, links)
		if err != nil {
			t.Fatalf("linkExecutable() error = %v", err)
		}
		return target
	}

	first := link("first version")
	original, _ := os.Stat(executable)
	if linked, err := os.Stat(first); err != nil || !os.SameFile(linked, original) {
		t.Fatalf("%s is not a link to the application: %v", first, err)
	}
	second := link("second version")

	if content, err := os.ReadFile(second); err != nil || string(content) != "second version" {
		t.Fatalf("link holds %q, %v", content, err)
	}
	if entries, _ := os.ReadDir(links); len(entries) != 1 {
		t.Fatalf("%d links, want only the latest", len(entries))
	}
}
