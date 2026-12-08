package terminals

import (
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

// killedProcess exits with code 1 once closed, as Windows reports a process
// it terminated.
type killedProcess struct {
	closeOnce sync.Once
	closed    chan struct{}
}

func (process *killedProcess) Read([]byte) (int, error) {
	<-process.closed
	return 0, io.EOF
}
func (process *killedProcess) Write([]byte) error            { return nil }
func (process *killedProcess) Resize(int, int) error         { return nil }
func (process *killedProcess) ForegroundArguments() []string { return nil }
func (process *killedProcess) Wait() int                     { return 1 }
func (process *killedProcess) Close() {
	process.closeOnce.Do(func() { close(process.closed) })
}

type killedProcessSpawner struct{}

func (killedProcessSpawner) Spawn(terminalhost.Specification) (terminalhost.Process, error) {
	return &killedProcess{closed: make(chan struct{})}, nil
}

type exitRecorder struct {
	codes chan int
}

func (recorder exitRecorder) ObserveOutput(string, string, []byte) {}
func (recorder exitRecorder) ObserveExit(_ string, _ string, exitCode int) {
	recorder.codes <- exitCode
}

// A terminal Overdrive closes reports a stop, whatever code the platform
// gives a killed process: on Windows, agents stopped as the application
// quit read as failed.
func TestAClosedTerminalReportsAStop(t *testing.T) {
	manager := NewManager(discardingPublisher{}, killedProcessSpawner{})
	recorder := exitRecorder{codes: make(chan int, 1)}
	manager.AddObserver(recorder)

	description, err := manager.Start(StartOptions{Command: []string{"go"}})
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if err := manager.Close(description.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case code := <-recorder.codes:
		if code != StoppedExitCode {
			t.Fatalf("exit code = %d, want %d", code, StoppedExitCode)
		}
	case <-time.After(5 * time.Second):
		t.Fatal(errors.New("the terminal did not exit"))
	}
}
