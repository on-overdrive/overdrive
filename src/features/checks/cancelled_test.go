package checks

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// cancelledOnceStarted returns a context, and the shell command that cancels
// it: what runs it is under way by then, however slow the computer is.
func cancelledOnceStarted(t *testing.T) (context.Context, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "started")
	if output, err := exec.Command("mkfifo", path).CombinedOutput(); err != nil {
		t.Fatalf("mkfifo: %v\n%s", err, output)
	}
	// Open both ways, neither this nor the command waits for the other end.
	pipe, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	read := make(chan struct{})
	go func() {
		defer close(read)
		_, _ = pipe.Read(make([]byte, 1))
		cancel()
	}()
	t.Cleanup(func() {
		// Ends the read when the command never ran.
		_, _ = pipe.WriteString("\n")
		<-read
		_ = pipe.Close()
	})
	return ctx, "echo > '" + path + "'"
}

// The next checks of a task wait for the end of those that were cancelled.
func TestCancelledChecksDoNotWaitForWhatTheyStarted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	for name, plant := range map[string]func(t *testing.T, directory string, script string) (command string){
		"the command": func(_ *testing.T, _ string, script string) string { return script },
		"a fetch": func(t *testing.T, directory string, script string) string {
			gittest.Run(t, directory, "config", "remote.origin.uploadpack", script+"; git-upload-pack")
			return ":"
		},
		"a hook of the push": func(t *testing.T, directory string, script string) string {
			plantPushHook(t, directory, script)
			return ":"
		},
		"a hook whose process leaves the others": func(t *testing.T, directory string, script string) string {
			plantPushHook(t, directory, "set -m; "+script)
			return ":"
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			directory := newForked(t).directory
			ctx, started := cancelledOnceStarted(t)
			ended := filepath.Join(t.TempDir(), "ended")
			// The process is there before the cancellation, to be stopped by it.
			command := plant(t, directory, "(sleep 30; echo > '"+ended+"') & "+started+"; wait")
			if _, err := runOnBase(ctx, t, directory, command); !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want it cancelled", err)
			}
			if _, err := os.Stat(ended); err == nil {
				t.Fatal("the cancelled checks waited for the end of what they started")
			}
		})
	}
}

func TestAHookThatLeavesAProcessBehindLetsTheMergeBePushed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hook is that of a Unix shell")
	}
	t.Parallel()
	directory := newForked(t).directory
	ended := filepath.Join(t.TempDir(), "ended")
	plantPushHook(t, directory, "(sleep 30; echo > '"+ended+"') &")
	outcome, err := runOnBase(context.Background(), t, directory, ":")
	if err != nil || told(outcome.Base) != "merged and pushed" {
		t.Fatalf("outcome = %+v, %v", outcome, err)
	}
	if _, err := os.Stat(ended); err == nil {
		t.Fatal("the checks waited for the process the hook left")
	}
}

func plantPushHook(t *testing.T, directory string, script string) {
	t.Helper()
	gittest.WriteFile(t, directory, ".git/hooks/pre-push", "#!/bin/sh\n"+script+"\n")
	if err := os.Chmod(filepath.Join(directory, ".git", "hooks", "pre-push"), 0o700); err != nil {
		t.Fatal(err)
	}
}

func runOnBase(ctx context.Context, t *testing.T, directory string, command string) (Outcome, error) {
	t.Helper()
	service := NewService(memorySettings{})
	if err := service.Save("project", command); err != nil {
		t.Fatal(err)
	}
	return Run(ctx, service, Request{
		ProjectID: "project", Directory: directory, Command: true, LatestBase: true,
		Bases: func() (Candidates, error) { return Candidates{Branches: []string{"main"}}, nil },
	})
}
