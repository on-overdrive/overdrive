// Package terminalhost runs processes in pseudo-terminals, either in this
// process or in a separate host process that will be able to outlive the
// application while it restarts.
package terminalhost

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"

	"github.com/aymanbagabas/go-pty"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// Specification describes a process to run in a pseudo-terminal, with nothing
// left to resolve: the host runs it as it is.
type Specification struct {
	Program     string   `json:"program"`
	Arguments   []string `json:"arguments"`
	Directory   string   `json:"directory"`
	Environment []string `json:"environment"`
	Columns     int      `json:"columns"`
	Rows        int      `json:"rows"`
	// Confinement limits where the process may write; nil leaves it free.
	Confinement *confinement.Confinement `json:"confinement,omitempty"`
	// Label is what the application needs to recognise the process when it
	// reattaches to it; the host only keeps it.
	Label []byte `json:"label,omitempty"`
}

// Process is a process attached to a pseudo-terminal.
type Process interface {
	// Read returns the output, and an error once there is no more.
	Read(buffer []byte) (int, error)
	Write(data []byte) error
	Resize(columns int, rows int) error
	// ForegroundArguments is the command line running in the foreground of
	// the terminal, nil when unknown.
	ForegroundArguments() []string
	// Wait returns the exit code; it is called once Read failed.
	Wait() int
	// Close stops the process and releases the pseudo-terminal.
	Close()
}

// Spawner starts processes in pseudo-terminals.
type Spawner interface {
	Spawn(specification Specification) (Process, error)
}

// Attached is a process an application left running, found again.
type Attached struct {
	Process Process
	Label   []byte
	// History is the latest output, up to the moment of reattaching; Read
	// returns what follows.
	History []byte
}

// Keeper is a Spawner whose processes can outlive the application.
type Keeper interface {
	Spawner
	// Detach leaves the processes running for the next application and
	// returns those it keeps. It is the last call before quitting.
	Detach() ([]Process, error)
	// Reattach returns the processes the previous application left.
	Reattach() ([]Attached, error)
}

// Local spawns the processes as children of this process.
type Local struct{}

// Spawn implements Spawner.
func (Local) Spawn(specification Specification) (Process, error) {
	terminal, err := pty.New()
	if err != nil {
		return nil, fmt.Errorf("creating a pseudo-terminal: %w", err)
	}
	if err := terminal.Resize(specification.Columns, specification.Rows); err != nil {
		terminal.Close()
		return nil, fmt.Errorf("sizing the pseudo-terminal: %w", err)
	}
	command := terminal.Command(specification.Program, specification.Arguments...)
	command.Dir = specification.Directory
	command.Env = specification.Environment
	if specification.Confinement != nil {
		attributes, release, err := specification.Confinement.Prepare()
		if err != nil {
			terminal.Close()
			return nil, fmt.Errorf("preparing the sandbox: %w", err)
		}
		defer release()
		command.SysProcAttr = attributes
		command.Env = specification.Confinement.Environment(specification.Environment)
	}
	if err := command.Start(); err != nil {
		terminal.Close()
		return nil, fmt.Errorf("starting %s: %w", specification.Program, err)
	}
	process := &localProcess{terminal: terminal, command: command, waited: make(chan struct{})}
	go process.await()
	return process, nil
}

type localProcess struct {
	terminal pty.Pty
	command  *pty.Cmd
	// waited closes once the process exited, with its code set.
	waited   chan struct{}
	exitCode int

	mutex  sync.Mutex
	exited bool
	// A pseudo console must be closed only once.
	closing sync.Once
}

func (process *localProcess) await() {
	process.exitCode = exitCodeOf(process.command.Wait())
	process.mutex.Lock()
	process.exited = true
	process.mutex.Unlock()
	close(process.waited)
	if closesOnExit {
		process.closeTerminal()
	}
}

func (process *localProcess) Read(buffer []byte) (int, error) {
	return process.terminal.Read(buffer)
}

func (process *localProcess) Write(data []byte) error {
	_, err := process.terminal.Write(data)
	return err
}

func (process *localProcess) Resize(columns int, rows int) error {
	return process.terminal.Resize(columns, rows)
}

func (process *localProcess) ForegroundArguments() []string {
	return foregroundArguments(process.terminal)
}

func (process *localProcess) Wait() int {
	<-process.waited
	return process.exitCode
}

func (process *localProcess) Close() {
	process.mutex.Lock()
	exited := process.exited
	process.mutex.Unlock()
	if !exited && process.command.Process != nil {
		_ = process.command.Process.Kill()
	}
	process.closeTerminal()
}

func (process *localProcess) closeTerminal() {
	process.closing.Do(func() { _ = process.terminal.Close() })
}

func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode()
	}
	if errors.Is(err, io.EOF) {
		return 0
	}
	return -1
}
