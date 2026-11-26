package terminals

import (
	"encoding/base64"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gouvern-ai/gouvern-ai/src/shared/eventbus"
)

func TestScrollbackBufferDropsOldestBytes(t *testing.T) {
	buffer := newScrollbackBuffer(5)

	buffer.Write([]byte("abc"))
	buffer.Write([]byte("def"))

	if snapshot := string(buffer.Snapshot()); snapshot != "bcdef" {
		t.Fatalf("Snapshot() = %q, want %q", snapshot, "bcdef")
	}

	buffer.Write([]byte("0123456789"))
	if snapshot := string(buffer.Snapshot()); snapshot != "56789" {
		t.Fatalf("Snapshot() = %q, want %q", snapshot, "56789")
	}
}

func TestOutputBatcherGroupsChunks(t *testing.T) {
	var mutex sync.Mutex
	var flushed []string
	batcher := newOutputBatcher(time.Hour, 1024, func(chunk []byte) {
		mutex.Lock()
		defer mutex.Unlock()
		flushed = append(flushed, string(chunk))
	})

	batcher.Add([]byte("hello "))
	batcher.Add([]byte("world"))
	batcher.Flush()

	if len(flushed) != 1 || flushed[0] != "hello world" {
		t.Fatalf("flushed %q, want one chunk %q", flushed, "hello world")
	}
}

func TestOutputBatcherFlushesWhenFull(t *testing.T) {
	var flushed [][]byte
	batcher := newOutputBatcher(time.Hour, 4, func(chunk []byte) {
		flushed = append(flushed, chunk)
	})

	batcher.Add([]byte("12345"))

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

	encoded, err := manager.Snapshot(description.ID)
	if err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}
	decoded, _ := base64.StdEncoding.DecodeString(encoded)
	if !strings.Contains(string(decoded), "hello from the terminal") {
		t.Fatalf("scrollback %q does not contain the output", decoded)
	}

	final, _ := manager.Describe(description.ID)
	if final.Running || final.ExitCode != 0 {
		t.Fatalf("Describe() = %+v, want an exited terminal with code 0", final)
	}
	_ = manager.Close(description.ID)
}
