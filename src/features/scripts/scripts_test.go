package scripts

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type recordingTerminals struct {
	started []ScriptTerminal
}

func (terminals *recordingTerminals) StartScript(terminal ScriptTerminal) error {
	terminals.started = append(terminals.started, terminal)
	return nil
}

type recordingFailures struct {
	failures []domain.ScriptFailedEvent
}

func (recorder *recordingFailures) PublishScriptFailure(failure domain.ScriptFailedEvent) {
	recorder.failures = append(recorder.failures, failure)
}

func newTestService(t *testing.T) (*Service, *recordingTerminals, string) {
	t.Helper()
	service, terminals, _, directory := newObservedService(t)
	return service, terminals, directory
}

func newObservedService(t *testing.T) (*Service, *recordingTerminals, *recordingFailures, string) {
	t.Helper()
	directory := t.TempDir()
	terminals := &recordingTerminals{}
	failures := &recordingFailures{}
	service := NewService(NewRepository(filepath.Join(directory, "scripts.json")), terminals, failures, filepath.Join(directory, "runtime"))
	return service, terminals, failures, directory
}

func TestSavesListsAndDeletesScripts(t *testing.T) {
	service, _, _ := newTestService(t)
	saved, err := service.Save(Script{Name: "  Start the API ", Interpreter: "sh", Content: "echo hi"})
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" || saved.Name != "Start the API" {
		t.Fatalf("saved = %+v", saved)
	}
	saved.Content = "echo bye"
	if _, err := service.Save(saved); err != nil {
		t.Fatal(err)
	}
	scripts, _ := service.List()
	if len(scripts) != 1 || scripts[0].Content != "echo bye" {
		t.Fatalf("scripts = %+v", scripts)
	}
	if _, err := service.Save(Script{Name: "", Interpreter: "sh"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("without a name: %v", err)
	}
	if _, err := service.Save(Script{Name: "x", Interpreter: "cobol"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("unknown interpreter: %v", err)
	}
	if err := service.Delete(saved.ID); err != nil {
		t.Fatal(err)
	}
	if scripts, _ := service.List(); len(scripts) != 0 {
		t.Fatalf("scripts after deleting = %+v", scripts)
	}
}

func TestRunsAScriptFileWithItsInterpreter(t *testing.T) {
	if runtime.GOOS == windows {
		t.Skip("sh is not on Windows")
	}
	service, terminals, directory := newTestService(t)
	script, _ := service.Save(Script{Name: "Hello", Interpreter: "sh", Content: "echo hello"})

	if err := service.Run(RunRequest{ScriptID: script.ID, TerminalID: "terminal", TaskID: "task", WorkspaceDirectory: directory}); err != nil {
		t.Fatal(err)
	}
	if len(terminals.started) != 1 {
		t.Fatalf("started = %+v", terminals.started)
	}
	started := terminals.started[0]
	file := started.Command[len(started.Command)-1]
	content, err := os.ReadFile(file)
	if err != nil || string(content) != "echo hello" {
		t.Fatalf("script file %s = %q, %v", file, content, err)
	}
	if started.WorkingDirectory != directory || started.Title != "Hello" || started.TerminalID != "terminal" {
		t.Fatalf("terminal = %+v", started)
	}

	script.WorkingDirectory = filepath.Join(directory, "missing")
	_, _ = service.Save(script)
	if err := service.Run(RunRequest{ScriptID: script.ID, TerminalID: "other"}); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("missing folder: %v", err)
	}
}

func TestOffersTheInterpretersOfThisSystem(t *testing.T) {
	service, _, _ := newTestService(t)
	identifiers := map[string]bool{}
	for _, interpreter := range service.Interpreters() {
		identifiers[interpreter.Identifier] = true
	}
	if identifiers["git-bash"] != (runtime.GOOS == windows) || identifiers["cmd"] != (runtime.GOOS == windows) {
		t.Fatalf("interpreters = %v", identifiers)
	}
	if !identifiers["bash"] || !identifiers["pwsh"] {
		t.Fatalf("interpreters = %v", identifiers)
	}
}

func TestAGlobalScriptRunsOnItsOwn(t *testing.T) {
	if runtime.GOOS == windows {
		t.Skip("sh is not on Windows")
	}
	service, terminals, directory := newTestService(t)
	script, err := service.Save(Script{Name: "Everywhere", Interpreter: "sh", Scope: ScopeGlobal, WorkingDirectory: directory})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Run(RunRequest{ScriptID: script.ID, TerminalID: "terminal", TaskID: "task", WorkspaceDirectory: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if started := terminals.started[0]; started.TaskID != "" || started.WorkingDirectory != directory {
		t.Fatalf("global run = %+v", started)
	}
	if saved, _ := service.Save(Script{Name: "Default", Interpreter: "sh"}); saved.Scope != ScopeWorkspace {
		t.Fatalf("default scope = %q", saved.Scope)
	}
	if _, err := service.Save(Script{Name: "Odd", Interpreter: "sh", Scope: "elsewhere"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("unknown scope: %v", err)
	}
}

func TestReportsAFailedScriptButNotAStoppedOne(t *testing.T) {
	if runtime.GOOS == windows {
		t.Skip("sh is not on Windows")
	}
	service, _, recorder, directory := newObservedService(t)
	script, _ := service.Save(Script{Name: "Build", Interpreter: "sh", WorkingDirectory: directory})
	for _, terminalID := range []string{"failed", "interrupted", "fine"} {
		if err := service.Run(RunRequest{ScriptID: script.ID, TerminalID: terminalID, TaskID: "task"}); err != nil {
			t.Fatal(err)
		}
	}
	service.ObserveExit("failed", "task", 2)
	service.ObserveExit("interrupted", "task", interruptedExitCode)
	service.ObserveExit("fine", "task", 0)
	service.ObserveExit("not-a-script", "task", 1)
	service.ObserveExit("failed", "task", 2)

	want := domain.ScriptFailedEvent{TerminalID: "failed", TaskID: "task", ScriptID: script.ID, Name: "Build", ExitCode: 2}
	if len(recorder.failures) != 1 || recorder.failures[0] != want {
		t.Fatalf("failures = %+v", recorder.failures)
	}
}

func TestRemembersWhenAScriptLastRan(t *testing.T) {
	service, _, directory := newTestService(t)
	interpreter := ""
	for _, candidate := range service.Interpreters() {
		if candidate.Available {
			interpreter = candidate.Identifier
			break
		}
	}
	if interpreter == "" {
		t.Skip("no interpreter is installed")
	}
	script, _ := service.Save(Script{Name: "Hello", Interpreter: interpreter, Content: "echo hello"})
	if script.LastRunAt != nil {
		t.Fatalf("a new script ran at %v", script.LastRunAt)
	}
	if err := service.Run(RunRequest{ScriptID: script.ID, TerminalID: "terminal", TaskID: "task", WorkspaceDirectory: directory}); err != nil {
		t.Fatal(err)
	}
	scripts, _ := service.List()
	if scripts[0].LastRunAt == nil {
		t.Fatal("the run was not noted")
	}

	// The editor saves what it shows, without the run.
	script.Content = "echo bye"
	if _, err := service.Save(script); err != nil {
		t.Fatal(err)
	}
	if scripts, _ := service.List(); scripts[0].LastRunAt == nil || scripts[0].Content != "echo bye" {
		t.Fatalf("after an edit = %+v", scripts[0])
	}
}
