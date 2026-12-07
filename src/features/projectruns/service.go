package projectruns

import (
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Setting keys of the run command of a project.
const (
	commandKeyPrefix = "projects.run.command."
	// The interpreter is kept under the key of the command with this suffix.
	interpreterSuffix = ".interpreter"
)

// runTerminalTitle is the title of the terminal and the tab of a run.
const runTerminalTitle = "Run"

// Exit codes of a run that did not fail: closed by the application, or
// interrupted with Ctrl+C.
const (
	killedExitCode      = -1
	interruptedExitCode = 130
)

// interrupt is the character Ctrl+C sends to a terminal.
const interrupt = "\x03"

// activeRun is a run whose process has not ended yet.
type activeRun struct {
	taskID string
	// stopped tells that the user stopped it: whatever its exit code, it did
	// not fail.
	stopped bool
}

// Service lets the frontend set the run command of a project and run it.
type Service struct {
	settings     Settings
	projects     Projects
	interpreters Interpreters
	terminals    Terminals
	failures     Failures

	mutex  sync.Mutex
	active map[string]activeRun
}

// NewService returns the service of the run commands.
func NewService(settings Settings, projects Projects, interpreters Interpreters, terminals Terminals, failures Failures) *Service {
	return &Service{
		settings:     settings,
		projects:     projects,
		interpreters: interpreters,
		terminals:    terminals,
		failures:     failures,
		active:       map[string]activeRun{},
	}
}

// Configuration returns how the project runs, with a command guessed from
// the files of the workspace, or of the repository without one.
func (service *Service) Configuration(projectID string, workspaceDirectory string) (Configuration, error) {
	if projectID == "" {
		return Configuration{}, failures.New(failures.KindInvalidInput, "choose a project")
	}
	directory := workspaceDirectory
	if directory == "" {
		repository, err := service.projects.Directory(projectID)
		if err != nil {
			return Configuration{}, err
		}
		directory = repository
	}
	return Configuration{
		ProjectID:   projectID,
		Command:     service.setting(commandKey(projectID)),
		Interpreter: service.setting(commandKey(projectID) + interpreterSuffix),
		Suggestion:  Detect(directory),
	}, nil
}

// Save sets the run command of a project and its interpreter; an empty
// command removes it.
func (service *Service) Save(configuration Configuration) error {
	if configuration.ProjectID == "" {
		return failures.New(failures.KindInvalidInput, "choose a project")
	}
	key := commandKey(configuration.ProjectID)
	if err := service.settings.Set(key, strings.TrimSpace(configuration.Command)); err != nil {
		return err
	}
	return service.settings.Set(key+interpreterSuffix, strings.TrimSpace(configuration.Interpreter))
}

// Run starts the run command of the project in a new terminal of the
// workspace.
func (service *Service) Run(request RunRequest) error {
	script := service.setting(commandKey(request.ProjectID))
	if script == "" {
		return failures.New(failures.KindInvalidInput, "set how the project runs first")
	}
	if information, err := os.Stat(request.WorkspaceDirectory); err != nil || !information.IsDir() {
		return failures.New(failures.KindNotFound, "the folder "+request.WorkspaceDirectory+" does not exist")
	}
	command, err := service.command(request.ProjectID, script)
	if err != nil {
		return err
	}
	service.mutex.Lock()
	service.active[request.TerminalID] = activeRun{taskID: request.TaskID}
	service.mutex.Unlock()
	err = service.terminals.StartRun(Terminal{
		TerminalID:       request.TerminalID,
		TaskID:           request.TaskID,
		Title:            runTerminalTitle,
		Command:          command,
		WorkingDirectory: request.WorkspaceDirectory,
		Environment:      map[string]string{"OVERDRIVE_WORKSPACE_PATH": request.WorkspaceDirectory},
	})
	if err != nil {
		service.mutex.Lock()
		delete(service.active, request.TerminalID)
		service.mutex.Unlock()
	}
	return err
}

// Stop interrupts a run as Ctrl+C would, keeping its output on screen; the
// run then ends without failing.
func (service *Service) Stop(terminalID string) error {
	service.mutex.Lock()
	if run, found := service.active[terminalID]; found {
		run.stopped = true
		service.active[terminalID] = run
	}
	service.mutex.Unlock()
	return service.terminals.Write(terminalID, interrupt)
}

// ObserveOutput ignores the output of terminals.
func (service *Service) ObserveOutput(string, string, []byte) {}

// ObserveExit reports a run that ended with an error, unless the user or the
// application stopped it.
func (service *Service) ObserveExit(terminalID string, _ string, exitCode int) {
	service.mutex.Lock()
	run, isRun := service.active[terminalID]
	delete(service.active, terminalID)
	service.mutex.Unlock()
	if !isRun || run.stopped || exitCode == 0 || exitCode == killedExitCode || exitCode == interruptedExitCode {
		return
	}
	service.failures.PublishScriptFailure(domain.ScriptFailedEvent{
		TerminalID: terminalID,
		TaskID:     run.taskID,
		Name:       runTerminalTitle,
		ExitCode:   exitCode,
	})
}

// command runs the script with its interpreter, else in the default shell,
// a login shell so the tools the user installed are found.
func (service *Service) command(projectID string, script string) ([]string, error) {
	interpreter := service.setting(commandKey(projectID) + interpreterSuffix)
	if interpreter != "" {
		return service.interpreters.Command(interpreter, "run-"+projectID, script)
	}
	if runtime.GOOS == "windows" {
		return []string{executablelookup.DefaultShell(), "-NoLogo", "-Command", script}, nil
	}
	return []string{executablelookup.DefaultShell(), "-l", "-c", script}, nil
}

func (service *Service) setting(key string) string {
	value, found, err := service.settings.Get(key)
	if err != nil || !found {
		return ""
	}
	return strings.TrimSpace(value)
}

func commandKey(projectID string) string {
	return commandKeyPrefix + projectID
}
