package checks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

func TestRunTellsWhatTheChecksGave(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	cases := map[string]struct {
		command         string
		passed, changed bool
		output          string
	}{
		"success":             {"echo fine", true, false, "fine"},
		"failure":             {"echo first; echo broken >&2; exit 3", false, false, "broken"},
		"a changed file":      {"echo more >> README.md", true, true, ""},
		"a new file":          {"echo new > new.txt", true, true, ""},
		"a commit":            {"git commit --quiet --allow-empty -m next", true, true, ""},
		"an ignored file":     {"echo log > output.log", true, false, ""},
		"the same new file":   {"cat draft.txt > /dev/null", true, false, ""},
		"another new content": {"echo other > draft.txt", true, true, ""},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			directory := gittest.NewRepository(t)
			gittest.WriteFile(t, directory, ".gitignore", "*.log\n")
			gittest.WriteFile(t, directory, "README.md", "read\n")
			gittest.Run(t, directory, "add", ".")
			gittest.Run(t, directory, "commit", "--quiet", "-m", "files")
			gittest.WriteFile(t, directory, "draft.txt", "draft\n")
			service := NewService(memorySettings{})
			if err := service.Save("project", " "+testCase.command+" "); err != nil {
				t.Fatal(err)
			}
			outcome, err := Run(context.Background(), service, Request{ProjectID: "project", Directory: directory, Command: true})
			if err != nil {
				t.Fatal(err)
			}
			if outcome.Passed != testCase.passed || outcome.Changed != testCase.changed || !strings.Contains(outcome.Output, testCase.output) {
				t.Errorf("outcome = %+v", outcome)
			}
		})
	}
}

func TestRunNeedsACommand(t *testing.T) {
	if _, err := Run(context.Background(), NewService(memorySettings{}), Request{ProjectID: "project", Command: true}); err == nil {
		t.Fatal("ran without a command")
	}
}

func TestStoppedChecksStopWhatTheyStarted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	directory := t.TempDir()
	script := "(sleep 1; echo late > late.txt) & wait"
	outcome, err := execute(context.Background(), script, directory, 100*time.Millisecond, nil)
	if err != nil || outcome.Passed || !strings.Contains(outcome.Output, "Stopped after") {
		t.Fatalf("outcome = %+v, %v", outcome, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := execute(ctx, script, directory, time.Minute, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want it cancelled", err)
	}
	time.Sleep(1500 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(directory, "late.txt")); err == nil {
		t.Fatal("a process the checks started went on")
	}
}

func TestTheOutputTellsEveryFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	script := "for number in $(seq 1 60); do echo \"test $number failed for a reason of its own\"; done; exit 1"
	outcome, err := execute(context.Background(), script, t.TempDir(), time.Minute, nil)
	if err != nil || outcome.Passed || !strings.Contains(outcome.Output, "test 1 failed") || !strings.Contains(outcome.Output, "test 60 failed") {
		t.Fatalf("outcome = %+v, %v", outcome, err)
	}
}

func TestChecksThatLeaveAProcessBehindPass(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	outcome, err := execute(context.Background(), "sleep 7 & echo fine", t.TempDir(), time.Minute, nil)
	if err != nil || !outcome.Passed || !strings.Contains(outcome.Output, "fine") {
		t.Fatalf("outcome = %+v, %v", outcome, err)
	}
}

func TestTheEndOfALongOutputIsKept(t *testing.T) {
	output := &endOfOutput{limit: 4}
	for _, part := range []string{"abc", "defgh", "i"} {
		if written, err := output.Write([]byte(part)); err != nil || written != len(part) {
			t.Fatalf("written = %d, %v", written, err)
		}
	}
	if string(output.content) != "fghi" {
		t.Fatalf("content = %q", output.content)
	}
}
