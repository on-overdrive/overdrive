package scripts

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	scriptFilesDirectoryName = "scripts"
	scriptFileMode           = 0o700
)

// Exit codes of a script the user stopped rather than one that failed:
// killed by a signal, or interrupted by Ctrl+C (128 + SIGINT).
const (
	killedExitCode      = -1
	interruptedExitCode = 130
)

// runningScript is a script whose terminal still runs.
type runningScript struct {
	scriptID string
	name     string
	taskID   string
}

// Service lets the frontend edit the scripts and run them.
type Service struct {
	repository *Repository
	terminals  TerminalStarter
	failures   FailurePublisher

	mutex   sync.Mutex
	running map[string]runningScript
	// filesDirectory holds the files the interpreters run.
	filesDirectory string
}

// NewService returns the scripts service; script files go under the runtime
// directory.
func NewService(repository *Repository, terminals TerminalStarter, failures FailurePublisher, runtimeDirectory string) *Service {
	return &Service{
		repository:     repository,
		terminals:      terminals,
		failures:       failures,
		running:        map[string]runningScript{},
		filesDirectory: filepath.Join(runtimeDirectory, scriptFilesDirectoryName),
	}
}

// List returns the scripts.
func (service *Service) List() ([]Script, error) {
	return service.repository.List()
}

// Interpreters returns the environments of this system, installed or not.
func (service *Service) Interpreters() []Interpreter {
	interpreters := []Interpreter{}
	for _, definition := range interpreterDefinitions {
		if !definition.supported() {
			continue
		}
		_, available := definition.executable()
		interpreters = append(interpreters, Interpreter{
			Identifier:  definition.identifier,
			DisplayName: definition.displayName,
			Language:    definition.language,
			Available:   available,
		})
	}
	return interpreters
}

// Save stores a script, giving a new one its identifier, and returns it.
func (service *Service) Save(script Script) (Script, error) {
	script.Name = strings.TrimSpace(script.Name)
	if script.Name == "" {
		return Script{}, failures.New(failures.KindInvalidInput, "give the script a name")
	}
	if _, known := findDefinition(script.Interpreter); !known {
		return Script{}, failures.New(failures.KindInvalidInput, "choose where the script runs")
	}
	switch script.Scope {
	case "":
		script.Scope = ScopeWorkspace
	case ScopeWorkspace, ScopeGlobal:
	default:
		return Script{}, failures.New(failures.KindInvalidInput, "a script runs in the workspace or on its own")
	}
	if script.ID == "" {
		script.ID = domain.NewIdentifier()
	} else if saved, err := service.find(script.ID); err == nil {
		// Only a run tells when the script last ran, not the editor.
		script.LastRunAt = saved.LastRunAt
	}
	script.WorkingDirectory = strings.TrimSpace(script.WorkingDirectory)
	script.UpdatedAt = time.Now()
	return script, service.repository.Save(script)
}

// Delete removes a script.
func (service *Service) Delete(id string) error {
	return service.repository.Delete(id)
}

// Run writes the script to a file and starts its interpreter on it in a new
// terminal.
func (service *Service) Run(request RunRequest) error {
	script, err := service.find(request.ScriptID)
	if err != nil {
		return err
	}
	definition, _ := findDefinition(script.Interpreter)
	executable, available := definition.executable()
	if !definition.supported() || !available {
		return failures.New(failures.KindExecutableMissing, definition.displayName+" is not installed on this computer")
	}
	workspace := request.WorkspaceDirectory
	if script.Scope == ScopeGlobal || request.TaskID == "" {
		workspace, request.TaskID = "", ""
	}
	directory, err := workingDirectory(script.WorkingDirectory, workspace)
	if err != nil {
		return err
	}
	file, err := service.writeFile(script, definition)
	if err != nil {
		return err
	}
	service.mutex.Lock()
	service.running[request.TerminalID] = runningScript{scriptID: script.ID, name: script.Name, taskID: request.TaskID}
	service.mutex.Unlock()
	err = service.terminals.StartScript(ScriptTerminal{
		TerminalID:       request.TerminalID,
		TaskID:           request.TaskID,
		Title:            script.Name,
		Command:          definition.command(executable, file),
		WorkingDirectory: directory,
	})
	if err != nil {
		service.mutex.Lock()
		delete(service.running, request.TerminalID)
		service.mutex.Unlock()
		return err
	}
	// The run started: failing to note when is not worth reporting.
	_ = service.repository.NoteRun(script.ID, time.Now())
	return nil
}

// ObserveOutput ignores the output of terminals.
func (service *Service) ObserveOutput(string, string, []byte) {}

// ObserveExit reports a script that ended with an error; a script the user
// stopped did not fail.
func (service *Service) ObserveExit(terminalID string, _ string, exitCode int) {
	service.mutex.Lock()
	script, isScript := service.running[terminalID]
	delete(service.running, terminalID)
	service.mutex.Unlock()
	if !isScript || exitCode == 0 || exitCode == killedExitCode || exitCode == interruptedExitCode {
		return
	}
	service.failures.PublishScriptFailure(domain.ScriptFailedEvent{
		TerminalID: terminalID,
		TaskID:     script.taskID,
		ScriptID:   script.scriptID,
		Name:       script.name,
		ExitCode:   exitCode,
	})
}

func (service *Service) find(id string) (Script, error) {
	scripts, err := service.repository.List()
	if err != nil {
		return Script{}, err
	}
	for _, script := range scripts {
		if script.ID == id {
			return script, nil
		}
	}
	return Script{}, failures.New(failures.KindNotFound, "the script no longer exists")
}

// FileCommand writes code that is not a saved script, such as a worktree
// hook, to a file of the runtime directory and returns the command running
// it with the interpreter.
func FileCommand(runtimeDirectory string, interpreter string, name string, content string) ([]string, error) {
	definition, known := findDefinition(interpreter)
	if !known || !definition.supported() {
		return nil, failures.New(failures.KindInvalidInput, "“"+interpreter+"” is not an interpreter of this system")
	}
	executable, available := definition.executable()
	if !available {
		return nil, failures.New(failures.KindExecutableMissing, definition.displayName+" is not installed on this computer")
	}
	file, err := writeScriptFile(filepath.Join(runtimeDirectory, scriptFilesDirectoryName), name, content, definition)
	if err != nil {
		return nil, err
	}
	return definition.command(executable, file), nil
}

func (service *Service) writeFile(script Script, definition interpreterDefinition) (string, error) {
	return writeScriptFile(service.filesDirectory, script.ID, script.Content, definition)
}

// writeScriptFile saves the content where the interpreter reads it; Windows
// command scripts need their lines ended the Windows way.
func writeScriptFile(directory string, name string, content string, definition interpreterDefinition) (string, error) {
	if err := os.MkdirAll(directory, scriptFileMode); err != nil {
		return "", fmt.Errorf("creating the scripts directory: %w", err)
	}
	if definition.identifier == "cmd" {
		content = strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\n", "\r\n")
	}
	path := filepath.Join(directory, name+definition.extension)
	if err := os.WriteFile(path, []byte(content), scriptFileMode); err != nil {
		return "", fmt.Errorf("writing the script file: %w", err)
	}
	return path, nil
}

// workingDirectory is the script's own directory, else the workspace, else
// the home directory.
func workingDirectory(own string, workspace string) (string, error) {
	home, _ := os.UserHomeDir()
	directory := own
	if directory == "~" || strings.HasPrefix(directory, "~/") || strings.HasPrefix(directory, `~\`) {
		directory = filepath.Join(home, directory[1:])
	}
	if directory == "" {
		directory = workspace
	}
	if directory == "" {
		directory = home
	}
	if information, err := os.Stat(directory); err != nil || !information.IsDir() {
		return "", failures.New(failures.KindNotFound, "the folder "+directory+" does not exist")
	}
	return directory, nil
}
