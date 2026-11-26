package terminals

import (
	"encoding/base64"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

func TestScrollbackBufferDropsOldestBytes(t *testing.T) {
	buffer := newScrollbackBuffer(5)

	buffer.Write([]byte("abc"))
	if offset := buffer.Write([]byte("def")); offset != 3 {
		t.Fatalf("Write() offset = %d, want 3", offset)
	}

	if snapshot, end := buffer.Snapshot(); string(snapshot) != "bcdef" || end != 6 {
		t.Fatalf("Snapshot() = %q, %d, want %q, 6", snapshot, end, "bcdef")
	}

	buffer.Write([]byte("0123456789"))
	if snapshot, end := buffer.Snapshot(); string(snapshot) != "56789" || end != 16 {
		t.Fatalf("Snapshot() = %q, %d, want %q, 16", snapshot, end, "56789")
	}
}

func TestOutputBatcherGroupsChunks(t *testing.T) {
	var mutex sync.Mutex
	var flushed []string
	var flushedOffset int64
	batcher := newOutputBatcher(time.Hour, 1024, func(chunk []byte, offset int64) {
		mutex.Lock()
		defer mutex.Unlock()
		flushed = append(flushed, string(chunk))
		flushedOffset = offset
	})

	batcher.Add([]byte("hello "), 10)
	batcher.Add([]byte("world"), 16)
	batcher.Flush()

	if len(flushed) != 1 || flushed[0] != "hello world" || flushedOffset != 10 {
		t.Fatalf("flushed %q at %d, want one chunk %q at 10", flushed, flushedOffset, "hello world")
	}
}

func TestOutputBatcherFlushesWhenFull(t *testing.T) {
	var flushed [][]byte
	batcher := newOutputBatcher(time.Hour, 4, func(chunk []byte, offset int64) {
		flushed = append(flushed, chunk)
	})

	batcher.Add([]byte("12345"), 0)

	if len(flushed) != 1 {
		t.Fatalf("flushed %d chunks, want 1", len(flushed))
	}
}

type discardingPublisher struct{}

func (discardingPublisher) Publish(string, any) {}

var _ eventbus.Publisher = discardingPublisher{}

func TestManagerRunsCommandAndKeepsScrollback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix command")
	}
	manager := NewManager(discardingPublisher{})

	description, err := manager.Start(StartOptions{Command: []string{"/bin/echo", "hello from the terminal"}})
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	exited, _ := manager.Exited(description.ID)
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("the command did not exit")
	}

	snapshot, err := manager.Snapshot(description.ID)
	if err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}
	decoded, _ := base64.StdEncoding.DecodeString(snapshot.Data)
	if !strings.Contains(string(decoded), "hello from the terminal") {
		t.Fatalf("scrollback %q does not contain the output", decoded)
	}

	final, _ := manager.Describe(description.ID)
	if final.Running || final.ExitCode != 0 {
		t.Fatalf("Describe() = %+v, want an exited terminal with code 0", final)
	}
	_ = manager.Close(description.ID)
}

func TestEnvironmentDropsTheIdentityOfTheParentTerminal(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	t.Setenv("TERM_SESSION_ID", "701942B1-D37F-47F0-B3A7-545A06E2D518")
	t.Setenv("VSCODE_INJECTION", "1")
	t.Setenv("HOME_KEPT", "yes")

	environment := strings.Join(buildEnvironment(map[string]string{"OVERDRIVE_TASK_ID": "task"}), "\n")

	for _, unexpected := range []string{"TERM_SESSION_ID=", "VSCODE_INJECTION=", "TERM_PROGRAM=Apple_Terminal"} {
		if strings.Contains(environment, unexpected) {
			t.Errorf("environment keeps %s", unexpected)
		}
	}
	for _, expected := range []string{"TERM_PROGRAM=Overdrive", "HOME_KEPT=yes", "OVERDRIVE_TASK_ID=task", "TERM=xterm-256color"} {
		if !strings.Contains(environment, expected) {
			t.Errorf("environment misses %s", expected)
		}
	}
}
