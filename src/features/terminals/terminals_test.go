package terminals

import (
	"encoding/base64"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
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
	manager := NewManager(discardingPublisher{}, terminalhost.Local{})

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

func TestOnlyTheFirstViewAnswersTheOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix command")
	}
	manager := NewManager(discardingPublisher{}, terminalhost.Local{})
	defer manager.Shutdown()
	service := NewService(manager)
	description, err := manager.Start(StartOptions{Command: []string{"/bin/sleep", "30"}})
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	// Reading the output is not showing it.
	if _, err := manager.Snapshot(description.ID); err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}
	for view, want := range []bool{false, true, true} {
		snapshot, err := service.Snapshot(description.ID)
		if err != nil || snapshot.AlreadyShown != want {
			t.Fatalf("view %d: AlreadyShown = %v, %v, want %v", view, snapshot.AlreadyShown, err, want)
		}
	}
}

func TestOpeningAShellThatExistsReturnsIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix shell")
	}
	t.Setenv("SHELL", "/bin/sh")
	manager := NewManager(discardingPublisher{}, terminalhost.Local{})
	defer manager.Shutdown()
	service := NewService(manager)
	request := OpenShellRequest{TerminalID: "pane", WorkingDirectory: t.TempDir()}

	for view := range 2 {
		description, err := service.OpenShell(request)
		if err != nil || !description.Running || description.ID != request.TerminalID {
			t.Fatalf("view %d: OpenShell() = %+v, %v, want the running shell", view, description, err)
		}
	}
	if opened := manager.List(""); len(opened) != 1 {
		t.Fatalf("%d terminals, want one", len(opened))
	}
}

func TestTheDefaultShellStartsInAnyDirectory(t *testing.T) {
	manager := NewManager(discardingPublisher{}, terminalhost.Local{})
	defer manager.Shutdown()

	description, err := NewService(manager).OpenShell(OpenShellRequest{TerminalID: "pane", WorkingDirectory: t.TempDir()})
	if err != nil || !description.Running {
		t.Fatalf("OpenShell() = %+v, %v, want a running shell", description, err)
	}
}

func TestEveryInstalledShellStartsInAnyDirectory(t *testing.T) {
	manager := NewManager(discardingPublisher{}, terminalhost.Local{})
	defer manager.Shutdown()
	service := NewService(manager)

	for _, shell := range service.Shells() {
		request := OpenShellRequest{TerminalID: shell.Identifier, Shell: shell.Identifier, WorkingDirectory: t.TempDir()}
		description, err := service.OpenShell(request)
		if err != nil || !description.Running {
			t.Errorf("OpenShell(%s) = %+v, %v, want a running shell", shell.Identifier, description, err)
		}
	}
}

func TestAShellNoLongerInstalledOpensTheDefaultOne(t *testing.T) {
	if command, environment := shellCommand("missing"); command != nil || environment != nil {
		t.Fatalf("shellCommand(missing) = %v, %v, want the default shell", command, environment)
	}
}

func TestTerminalsOfTheApplicationDoNotSurviveARestart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix command")
	}
	manager := NewManager(discardingPublisher{}, terminalhost.Local{})
	defer manager.Shutdown()
	if !manager.SurvivesRestart() {
		t.Fatal("nothing running prevents a restart")
	}

	if _, err := manager.Start(StartOptions{Command: []string{"/bin/sleep", "30"}}); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	if manager.SurvivesRestart() {
		t.Fatal("SurvivesRestart() = true for a process that stops with the application")
	}
}

type sleepIdentifier struct{}

func (sleepIdentifier) IdentifyAgent(arguments []string) string {
	for _, argument := range arguments {
		if strings.HasSuffix(argument, "sleep") {
			return "sleeper"
		}
	}
	return ""
}

type recordingPublisher struct {
	mutex  sync.Mutex
	events []any
}

func (publisher *recordingPublisher) Publish(_ string, payload any) {
	publisher.mutex.Lock()
	defer publisher.mutex.Unlock()
	publisher.events = append(publisher.events, payload)
}

func (publisher *recordingPublisher) programChanges() []string {
	publisher.mutex.Lock()
	defer publisher.mutex.Unlock()
	providers := []string{}
	for _, event := range publisher.events {
		if change, ok := event.(domain.TerminalProgramChangedEvent); ok {
			providers = append(providers, change.ProviderIdentifier)
		}
	}
	return providers
}

func TestProgramWatchDetectsTheForegroundCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("foreground process groups are a Unix notion")
	}
	publisher := &recordingPublisher{}
	manager := NewManager(publisher, terminalhost.Local{})
	defer manager.Shutdown()

	description, err := manager.Start(StartOptions{Command: []string{"/bin/sleep", "30"}})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	manager.checkPrograms(sleepIdentifier{})

	if changes := publisher.programChanges(); len(changes) != 1 || changes[0] != "sleeper" {
		t.Fatalf("program changes = %v, want sleeper", changes)
	}
	if current, _ := manager.Describe(description.ID); current.DetectedProvider != "sleeper" {
		t.Fatalf("Describe() = %+v", current)
	}
	manager.checkPrograms(sleepIdentifier{})
	if changes := publisher.programChanges(); len(changes) != 1 {
		t.Fatalf("an unchanged program was announced again: %v", changes)
	}
}
