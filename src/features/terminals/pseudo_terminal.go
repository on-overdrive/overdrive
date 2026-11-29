package terminals

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/aymanbagabas/go-pty"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

const readBufferSize = 32 * 1024

// pseudoTerminal is a process attached to a pseudo-terminal.
type pseudoTerminal struct {
	description Description
	terminal    pty.Pty
	command     *pty.Cmd
	scrollback  *scrollbackBuffer
	batcher     *outputBatcher

	mutex            sync.Mutex
	running          bool
	exitCode         int
	detectedProvider string
	shown            bool
	exited           chan struct{}
}

func startPseudoTerminal(options StartOptions, description Description, scrollback *scrollbackBuffer, batcher *outputBatcher) (*pseudoTerminal, error) {
	program, arguments, err := resolveCommand(options.Command)
	if err != nil {
		return nil, err
	}

	terminal, err := pty.New()
	if err != nil {
		return nil, fmt.Errorf("creating a pseudo-terminal: %w", err)
	}
	if err := terminal.Resize(options.Columns, options.Rows); err != nil {
		terminal.Close()
		return nil, fmt.Errorf("sizing the pseudo-terminal: %w", err)
	}

	command := terminal.Command(program, arguments...)
	command.Dir = options.WorkingDirectory
	command.Env = buildEnvironment(options.Environment)
	if err := command.Start(); err != nil {
		terminal.Close()
		return nil, fmt.Errorf("starting %s: %w", program, err)
	}

	pseudo := &pseudoTerminal{
		description: description,
		terminal:    terminal,
		command:     command,
		scrollback:  scrollback,
		batcher:     batcher,
		running:     true,
		exited:      make(chan struct{}),
	}
	return pseudo, nil
}

// pump copies the output to the scrollback and the batcher until the process
// ends, then reports the exit code.
func (pseudo *pseudoTerminal) pump(onExit func(exitCode int)) {
	buffer := make([]byte, readBufferSize)
	for {
		count, err := pseudo.terminal.Read(buffer)
		if count > 0 {
			chunk := append([]byte{}, buffer[:count]...)
			offset := pseudo.scrollback.Write(chunk)
			pseudo.batcher.Add(chunk, offset)
		}
		if err != nil {
			break
		}
	}
	pseudo.batcher.Flush()

	exitCode := exitCodeOf(pseudo.command.Wait())
	pseudo.mutex.Lock()
	pseudo.running = false
	pseudo.exitCode = exitCode
	pseudo.mutex.Unlock()
	close(pseudo.exited)
	onExit(exitCode)
}

// markShown notes that a view draws the terminal and reports whether one did
// before.
func (pseudo *pseudoTerminal) markShown() bool {
	pseudo.mutex.Lock()
	defer pseudo.mutex.Unlock()
	shown := pseudo.shown
	pseudo.shown = true
	return shown
}

// updateDetectedProvider records the agent running in the foreground and
// reports whether it changed.
func (pseudo *pseudoTerminal) updateDetectedProvider(provider string) bool {
	pseudo.mutex.Lock()
	defer pseudo.mutex.Unlock()
	if !pseudo.running || pseudo.detectedProvider == provider {
		return false
	}
	pseudo.detectedProvider = provider
	return true
}

func (pseudo *pseudoTerminal) write(data []byte) error {
	_, err := pseudo.terminal.Write(data)
	return err
}

func (pseudo *pseudoTerminal) resize(columns int, rows int) error {
	return pseudo.terminal.Resize(columns, rows)
}

// close stops the process and releases the pseudo-terminal.
func (pseudo *pseudoTerminal) close() {
	pseudo.mutex.Lock()
	running := pseudo.running
	pseudo.mutex.Unlock()
	if running && pseudo.command.Process != nil {
		_ = pseudo.command.Process.Kill()
	}
	_ = pseudo.terminal.Close()
}

func (pseudo *pseudoTerminal) snapshotDescription() Description {
	pseudo.mutex.Lock()
	defer pseudo.mutex.Unlock()
	description := pseudo.description
	description.Exists = true
	description.Running = pseudo.running
	description.ExitCode = pseudo.exitCode
	description.DetectedProvider = pseudo.detectedProvider
	return description
}

func resolveCommand(command []string) (string, []string, error) {
	if len(command) == 0 {
		return executablelookup.DefaultShell(), loginShellArguments(), nil
	}
	program, err := executablelookup.Find(command[0])
	if err != nil {
		return "", nil, fmt.Errorf("%s: %w", command[0], err)
	}
	return program, command[1:], nil
}

func buildEnvironment(extra map[string]string) []string {
	variables := map[string]string{}
	for _, entry := range os.Environ() {
		for index := 0; index < len(entry); index++ {
			if entry[index] == '=' {
				variables[entry[:index]] = entry[index+1:]
				break
			}
		}
	}
	for name := range variables {
		if inheritedFromAnotherTerminal(name) {
			delete(variables, name)
		}
	}
	variables["PATH"] = executablelookup.SearchPath()
	variables["TERM"] = "xterm-256color"
	variables["TERM_PROGRAM"] = terminalProgramName
	variables["COLORTERM"] = "truecolor"
	// A graphical application often starts without a locale, which makes
	// terminal programs fall back to ASCII.
	if variables["LANG"] == "" {
		variables["LANG"] = "en_US.UTF-8"
	}
	for name, value := range extra {
		variables[name] = value
	}

	environment := make([]string, 0, len(variables))
	for name, value := range variables {
		environment = append(environment, name+"="+value)
	}
	return environment
}

// terminalProgramName is how the terminals of Overdrive introduce themselves
// to the programs they run.
const terminalProgramName = "Overdrive"

// terminalIdentityVariables describe the terminal Overdrive itself was
// started from. Kept, they mislead shells: the zsh configuration macOS ships
// for Terminal.app restores and deletes the session of that window.
var terminalIdentityVariables = []string{
	"TERM_PROGRAM", "TERM_PROGRAM_VERSION", "TERM_SESSION_ID",
	"SHELL_SESSION_ID", "ITERM_SESSION_ID", "ITERM_PROFILE",
	"KITTY_WINDOW_ID", "KITTY_PID", "ALACRITTY_WINDOW_ID", "ALACRITTY_SOCKET",
	"WEZTERM_PANE", "WEZTERM_UNIX_SOCKET", "GHOSTTY_RESOURCES_DIR",
	"TMUX", "TMUX_PANE", "STY", "WINDOWID",
}

// terminalIdentityPrefixes cover terminals and editors setting families of
// variables, such as the integrated terminal of Visual Studio Code.
var terminalIdentityPrefixes = []string{"VSCODE_", "LC_TERMINAL", "GHOSTTY_"}

func inheritedFromAnotherTerminal(name string) bool {
	for _, identity := range terminalIdentityVariables {
		if name == identity {
			return true
		}
	}
	for _, prefix := range terminalIdentityPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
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
