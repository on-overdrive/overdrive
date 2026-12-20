package terminals

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

const readBufferSize = 32 * 1024

// pseudoTerminal is a process attached to a pseudo-terminal.
type pseudoTerminal struct {
	description Description
	process     terminalhost.Process
	scrollback  *scrollbackBuffer
	batcher     *outputBatcher
	// colors gives the colors programs ask for; nil leaves the questions to
	// the view.
	colors   func() Colors
	answerer colorAnswerer

	mutex    sync.Mutex
	running  bool
	exitCode int
	// closing notes that Overdrive stopped the process: whatever code a
	// killed process gets on the platform, its exit is a stop.
	closing          bool
	detectedProvider string
	shown            bool
	exited           chan struct{}
}

func startPseudoTerminal(spawner terminalhost.Spawner, options StartOptions, description Description, scrollback *scrollbackBuffer, batcher *outputBatcher) (*pseudoTerminal, error) {
	specification, err := specificationOf(options)
	if err != nil {
		return nil, err
	}
	if specification.Label, err = json.Marshal(description); err != nil {
		return nil, err
	}
	process, err := spawner.Spawn(specification)
	if err != nil {
		return nil, err
	}
	return newPseudoTerminal(description, process, scrollback, batcher), nil
}

func newPseudoTerminal(description Description, process terminalhost.Process, scrollback *scrollbackBuffer, batcher *outputBatcher) *pseudoTerminal {
	return &pseudoTerminal{
		description: description,
		process:     process,
		scrollback:  scrollback,
		batcher:     batcher,
		running:     true,
		exited:      make(chan struct{}),
	}
}

// specificationOf resolves everything about the process here, so the host
// depends on nothing of its own.
func specificationOf(options StartOptions) (terminalhost.Specification, error) {
	program, arguments, err := resolveCommand(options.Command)
	if err != nil {
		return terminalhost.Specification{}, err
	}
	directory := options.WorkingDirectory
	if directory == "" {
		if directory, err = os.Getwd(); err != nil {
			return terminalhost.Specification{}, fmt.Errorf("locating the working directory: %w", err)
		}
	}
	return terminalhost.Specification{
		Program:     program,
		Arguments:   arguments,
		Directory:   directory,
		Environment: buildEnvironment(options.Environment),
		Confinement: options.Confinement,
		Columns:     options.Columns,
		Rows:        options.Rows,
	}, nil
}

// pump copies the output to the scrollback and the batcher until the process
// ends, then reports the exit code.
func (pseudo *pseudoTerminal) pump(onExit func(exitCode int)) {
	buffer := make([]byte, readBufferSize)
	for {
		count, err := pseudo.process.Read(buffer)
		if count > 0 {
			chunk := append([]byte{}, buffer[:count]...)
			pseudo.answerColorQueries(chunk)
			offset := pseudo.scrollback.Write(chunk)
			pseudo.batcher.Add(chunk, offset)
		}
		if err != nil {
			break
		}
	}
	pseudo.batcher.Flush()

	exitCode := pseudo.process.Wait()
	pseudo.mutex.Lock()
	if pseudo.closing {
		exitCode = StoppedExitCode
	}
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

// answerColorQueries replies at once to the programs asking for the colors
// of the terminal.
func (pseudo *pseudoTerminal) answerColorQueries(chunk []byte) {
	if pseudo.colors == nil {
		return
	}
	if replies := pseudo.answerer.answers(chunk, pseudo.colors()); len(replies) > 0 {
		_ = pseudo.write(replies)
	}
}

func (pseudo *pseudoTerminal) write(data []byte) error {
	return pseudo.process.Write(data)
}

func (pseudo *pseudoTerminal) resize(columns int, rows int) error {
	return pseudo.process.Resize(columns, rows)
}

// close stops the process and releases the pseudo-terminal.
func (pseudo *pseudoTerminal) close() {
	pseudo.mutex.Lock()
	pseudo.closing = pseudo.running
	pseudo.mutex.Unlock()
	pseudo.process.Close()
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
		command = append([]string{executablelookup.DefaultShell()}, loginShellArguments()...)
	}
	program, err := executablelookup.Find(command[0])
	if err != nil {
		return "", nil, fmt.Errorf("%s: %w", command[0], err)
	}
	program, leading := executablelookup.WithoutBatchWrapper(program)
	return program, append(leading, command[1:]...), nil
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
