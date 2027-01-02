package projectruns

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Setting keys of the run command of a project.
const (
	commandKeyPrefix = "projects.run.command."
	// The interpreter is kept under the key of the command with this suffix.
	interpreterSuffix = ".interpreter"
	// Who chose the command, one of the choices below or empty for the user.
	choiceSuffix = ".chosenBy"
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
	// ended is closed once its process ended.
	ended chan struct{}
	// addresses finds where it answers in its output.
	addresses *addressScanner
	// temporaryFolder is that of its sandbox; empty without one.
	temporaryFolder string
	// release gives back what its sandbox took.
	release func()
}

// latestRun is the last run of a workspace, which may have ended.
type latestRun struct {
	terminalID string
	command    string
	// sandboxed tells that it runs in the sandbox of its agent.
	sandboxed bool
}

// Service lets the frontend set the run command of a project and run it.
type Service struct {
	settings     Settings
	projects     Projects
	interpreters Interpreters
	terminals    Terminals
	publisher    Publisher

	mutex sync.Mutex
	// active holds the runs whose process has not ended, by terminal.
	active map[string]activeRun
	// latest holds the last run of each workspace, by task.
	latest map[string]latestRun
}

// NewService returns the service of the run commands.
func NewService(settings Settings, projects Projects, interpreters Interpreters, terminals Terminals, publisher Publisher) *Service {
	return &Service{
		settings:     settings,
		projects:     projects,
		interpreters: interpreters,
		terminals:    terminals,
		publisher:    publisher,
		active:       map[string]activeRun{},
		latest:       map[string]latestRun{},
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
	unchecked, err := service.unchecked(projectID)
	if err != nil {
		return Configuration{}, err
	}
	return Configuration{
		ProjectID:   projectID,
		Command:     service.setting(commandKey(projectID)),
		Interpreter: service.setting(commandKey(projectID) + interpreterSuffix),
		Suggestion:  Detect(directory),
		Unchecked:   unchecked,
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
	// From now on, the agents leave it alone.
	if err := service.settings.Set(key+choiceSuffix, ""); err != nil {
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
	if unchecked, err := service.unchecked(request.ProjectID); err != nil {
		return err
	} else if unchecked {
		return failures.New(failures.KindConflict, "an agent in a sandbox wrote how the project runs: read the command and save it first")
	}
	if information, err := os.Stat(request.WorkspaceDirectory); err != nil || !information.IsDir() {
		return failures.New(failures.KindNotFound, "the folder "+request.WorkspaceDirectory+" does not exist")
	}
	return service.start(startRequest{
		RunRequest:  request,
		directory:   request.WorkspaceDirectory,
		script:      script,
		interpreter: service.setting(commandKey(request.ProjectID) + interpreterSuffix),
	})
}

// startRequest is a run with its command resolved.
type startRequest struct {
	RunRequest
	// directory is where the script runs, in the workspace or a folder of it.
	directory   string
	script      string
	interpreter string
	// sandbox holds the run; nil leaves it free.
	sandbox *Sandbox
}

// start runs the script in the terminal of the request, in place of the run
// it may hold.
func (service *Service) start(request startRequest) error {
	launch, err := service.launch(request)
	if err != nil {
		return err
	}
	if err := service.end(request.TerminalID); err != nil {
		launch.release()
		return err
	}
	service.mutex.Lock()
	service.active[request.TerminalID] = activeRun{
		taskID: request.TaskID, ended: make(chan struct{}), addresses: &addressScanner{},
		temporaryFolder: launch.temporaryFolder, release: launch.release,
	}
	service.mutex.Unlock()
	service.publisher.PublishRunAddresses(domain.ProjectRunAddressesEvent{TerminalID: request.TerminalID, Addresses: []string{}})
	err = service.terminals.StartRun(Terminal{
		TerminalID:       request.TerminalID,
		TaskID:           request.TaskID,
		Title:            runTerminalTitle,
		Command:          launch.command,
		WorkingDirectory: request.directory,
		Environment:      launch.environment,
		Confinement:      launch.confinement,
	})
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if err != nil {
		delete(service.active, request.TerminalID)
		launch.release()
		return err
	}
	service.latest[request.TaskID] = latestRun{terminalID: request.TerminalID, command: request.script, sandboxed: request.sandbox != nil}
	return nil
}

// end closes the terminal of a run and waits for its process, whose late end
// would otherwise pass for the end of the next run of the same terminal.
func (service *Service) end(terminalID string) error {
	service.mutex.Lock()
	run, running := service.active[terminalID]
	service.mutex.Unlock()
	if err := service.terminals.Close(terminalID); err != nil {
		return err
	}
	if running && !waitForEnd(run) {
		return failures.New(failures.KindConflict, "the previous run does not stop")
	}
	return nil
}

// waitForEnd reports whether the run ended in time.
func waitForEnd(run activeRun) bool {
	select {
	case <-run.ended:
		return true
	case <-time.After(endTimeout):
		return false
	}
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

// ObserveOutput looks for the addresses a run answers at.
func (service *Service) ObserveOutput(terminalID string, _ string, chunk []byte) {
	service.mutex.Lock()
	run, isRun := service.active[terminalID]
	if !isRun || !run.addresses.scan(chunk) {
		service.mutex.Unlock()
		return
	}
	addresses := slices.Clone(run.addresses.found)
	service.mutex.Unlock()
	service.publisher.PublishRunAddresses(domain.ProjectRunAddressesEvent{TerminalID: terminalID, Addresses: addresses})
}

// ObserveExit reports a run that ended with an error, unless the user or the
// application stopped it.
func (service *Service) ObserveExit(terminalID string, _ string, exitCode int) {
	service.mutex.Lock()
	run, isRun := service.active[terminalID]
	delete(service.active, terminalID)
	service.mutex.Unlock()
	if isRun {
		run.release()
		close(run.ended)
	}
	if !isRun || run.stopped || exitCode == 0 || exitCode == killedExitCode || exitCode == interruptedExitCode {
		return
	}
	service.publisher.PublishScriptFailure(domain.ScriptFailedEvent{
		TerminalID: terminalID,
		TaskID:     run.taskID,
		Name:       runTerminalTitle,
		ExitCode:   exitCode,
	})
}

// command runs the script with its interpreter, from a file of the directory,
// else in the default shell, a login shell so the tools the user installed are
// found.
func (service *Service) command(projectID string, directory string, interpreter string, script string) ([]string, error) {
	if interpreter != "" {
		return service.interpreters.Command(directory, interpreter, "run-"+projectID, script)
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
