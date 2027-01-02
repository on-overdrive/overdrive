package projectruns

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

// The functions below let an agent run the project in the Run tab of its
// workspace, where the user sees it too, and read what it prints without
// holding it. They are package functions so they do not cross the Wails
// bridge.

const (
	// endTimeout is how long a run may take to end once asked to.
	endTimeout = 5 * time.Second
	// maximumLogLength bounds the output given to an agent, in bytes.
	maximumLogLength = 64 * 1024
)

// AgentRunRequest is what an agent asks to run in its workspace.
type AgentRunRequest struct {
	ProjectID string
	TaskID    string
	// WorkspaceDirectory is the worktree of the task.
	WorkspaceDirectory string
	// Command runs in place of the run command of the project; empty runs
	// the saved one, or else the one guessed from the files.
	Command string
	// CommandDirectory is where Command runs; empty for the worktree.
	CommandDirectory string
	// Replace makes Command the run command of the project even when the user
	// set another.
	Replace bool
	// Sandbox is that of the agent, which holds the run too; nil when the agent
	// runs free.
	Sandbox *Sandbox
}

// RunState is a run as an agent sees it.
type RunState struct {
	Command string
	Running bool
	// Configured tells that the run command of the project is now this one.
	Configured bool
	// Sandboxed tells that it runs in the sandbox of its agent.
	Sandboxed bool
	// ExitCode is meaningful once the run ended.
	ExitCode int
	// Lines are the latest lines it printed, as plain text.
	Lines []string
}

// RunForAgent starts the project in place of the previous run of the
// workspace, makes its command the run command of the project when the user
// set none, and returns at once.
func RunForAgent(service *Service, request AgentRunRequest) (RunState, error) {
	if request.WorkspaceDirectory == "" {
		return RunState{}, failures.New(failures.KindConflict, "the worktree of the task is not ready")
	}
	script, directory := strings.TrimSpace(request.Command), request.CommandDirectory
	interpreter, alreadySaved := "", false
	if script == "" {
		directory, request.CommandDirectory = "", ""
		script = service.setting(commandKey(request.ProjectID))
		interpreter = service.setting(commandKey(request.ProjectID) + interpreterSuffix)
		alreadySaved = script != ""
	}
	if alreadySaved && request.Sandbox == nil {
		if unchecked, err := service.unchecked(request.ProjectID); err != nil {
			return RunState{}, err
		} else if unchecked {
			return RunState{}, failures.New(failures.KindConflict,
				"an agent in a sandbox wrote the run command of the project, and the user did not check it yet: give a command after --")
		}
	}
	if script == "" {
		script = Detect(request.WorkspaceDirectory).Command
		interpreter = ""
	}
	if script == "" {
		return RunState{}, failures.New(failures.KindInvalidInput, "this project has no run command: give one after --")
	}
	if directory == "" {
		directory = request.WorkspaceDirectory
	}
	sandbox, directory, err := request.Sandbox.holding(interpreter, script, directory)
	if err != nil {
		return RunState{}, err
	}

	service.mutex.Lock()
	terminalID := service.latest[request.TaskID].terminalID
	service.mutex.Unlock()
	if terminalID == "" {
		terminalID = domain.NewIdentifier()
	}
	err = service.start(startRequest{
		RunRequest: RunRequest{
			ProjectID:          request.ProjectID,
			TaskID:             request.TaskID,
			TerminalID:         terminalID,
			WorkspaceDirectory: request.WorkspaceDirectory,
		},
		directory:   directory,
		script:      script,
		interpreter: interpreter,
		sandbox:     sandbox,
	})
	if err != nil {
		return RunState{}, err
	}
	service.publisher.PublishRunChange(domain.ProjectRunChangedEvent{TaskID: request.TaskID, TerminalID: terminalID})
	state := RunState{Command: script, Running: true, Sandboxed: sandbox != nil}
	if !alreadySaved {
		if state.Configured, err = service.configureFromAgent(request, script); err != nil {
			return state, fmt.Errorf("the application runs, but its run command could not be saved: %w", err)
		}
	}
	return state, nil
}

// Logs returns the state of the last run of a workspace, whoever started it,
// with the latest lines it printed. It never waits for the run.
func Logs(service *Service, taskID string, lineCount int) (RunState, error) {
	service.mutex.Lock()
	run, found := service.latest[taskID]
	service.mutex.Unlock()
	if !found {
		return RunState{}, notRunning()
	}
	output, err := service.terminals.Output(run.terminalID)
	if failures.Is(err, failures.KindNotFound) {
		// The user closed its tab.
		return RunState{}, notRunning()
	}
	if err != nil {
		return RunState{}, err
	}
	lines := []string{}
	if text := terminaltext.LastLines(output.Text, lineCount, maximumLogLength); text != "" {
		lines = strings.Split(text, "\n")
	}
	return RunState{Command: run.command, Running: output.Running, Sandboxed: run.sandboxed, ExitCode: output.ExitCode, Lines: lines}, nil
}

// StopForAgent interrupts the run of a workspace and waits for its end,
// closing it when it does not react.
func StopForAgent(service *Service, taskID string) error {
	service.mutex.Lock()
	run, found := service.latest[taskID]
	active, running := service.active[run.terminalID]
	service.mutex.Unlock()
	if !found || !running {
		return notRunning()
	}
	// Told first, so the interface does not take the end for a failure.
	service.publisher.PublishRunChange(domain.ProjectRunChangedEvent{TaskID: taskID, TerminalID: run.terminalID, Stopped: true})
	if err := service.Stop(run.terminalID); err != nil {
		return err
	}
	if waitForEnd(active) {
		return nil
	}
	return service.end(run.terminalID)
}

func notRunning() error {
	return failures.New(failures.KindNotFound, "the application was not started in this workspace")
}

// Runs returns the last run of each workspace, for an interface that just
// started.
func (service *Service) Runs() []domain.ProjectRunChangedEvent {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	runs := make([]domain.ProjectRunChangedEvent, 0, len(service.latest))
	for taskID, run := range service.latest {
		active, running := service.active[run.terminalID]
		change := domain.ProjectRunChangedEvent{
			TaskID: taskID, TerminalID: run.terminalID, Stopped: !running || active.stopped,
		}
		if running {
			change.Addresses = slices.Clone(active.addresses.found)
		}
		runs = append(runs, change)
	}
	slices.SortFunc(runs, func(first, second domain.ProjectRunChangedEvent) int {
		return strings.Compare(first.TaskID, second.TaskID)
	})
	return runs
}

// RunningProject is a run left running while the application restarts.
type RunningProject struct {
	TerminalID string `json:"terminalId"`
	Command    string `json:"command"`
	// Addresses are where it answers: it does not print them again.
	Addresses []string `json:"addresses"`
	// Sandboxed tells that it runs in a sandbox, whose temporary folder goes
	// with it.
	Sandboxed       bool   `json:"sandboxed,omitempty"`
	TemporaryFolder string `json:"temporaryFolder,omitempty"`
}

// HandOver returns the runs still running, by task.
func HandOver(service *Service) map[string]RunningProject {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	running := map[string]RunningProject{}
	for taskID, run := range service.latest {
		if active, found := service.active[run.terminalID]; found {
			running[taskID] = RunningProject{
				TerminalID: run.terminalID, Command: run.command, Addresses: slices.Clone(active.addresses.found),
				Sandboxed: run.sandboxed, TemporaryFolder: active.temporaryFolder,
			}
		}
	}
	return running
}

// TakeOver follows the runs of the terminals found again.
func TakeOver(service *Service, running map[string]RunningProject, terminals map[string]bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	for taskID, run := range running {
		if terminals[run.TerminalID] {
			service.latest[taskID] = latestRun{terminalID: run.TerminalID, command: run.Command, sandboxed: run.Sandboxed}
			release := func() {}
			if run.TemporaryFolder != "" {
				release = confinement.KeepTemporaryFolder(run.TemporaryFolder)
			}
			service.active[run.TerminalID] = activeRun{
				taskID: taskID, ended: make(chan struct{}), addresses: &addressScanner{found: run.Addresses},
				temporaryFolder: run.TemporaryFolder, release: release,
			}
		}
	}
}
