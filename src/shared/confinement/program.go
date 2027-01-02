package confinement

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

// temporaryFolderRenewal keeps the folder of a program that runs for days from
// passing for an abandoned one.
const temporaryFolderRenewal = time.Hour

// Program is a confined command to start in a terminal.
type Program struct {
	Arguments []string
	// Environment holds the variables the sandbox changes.
	Environment map[string]string
	// Confinement is for the terminal to apply, on Windows; nil elsewhere, where
	// the arguments start the sandbox.
	Confinement *Confinement
	// Release has to be called once the program ended, as that of Apply.
	Release func() error
}

// Serving confines a command the user watches in a terminal and may open in a
// browser, such as a development server: it may ask its terminal for input and,
// on Linux, where a sandbox without the network has no port the user can reach,
// its network is not limited. Starter is then to be set.
//
// Typing into that terminal, which TIOCSTI lets a program do, gives it nothing:
// the terminal is opened for this program alone, no shell reads it next, another
// run opens its own, and on Linux whatever is left of the program ends with it.
func (confined Command) Serving() Command {
	confined.serving = true
	return confined
}

// Program returns what to start in a terminal for the command to run confined.
func (confined Command) Program(arguments []string, directory string) (Program, error) {
	if len(arguments) == 0 {
		return Program{}, errors.New("a confined program needs a command")
	}
	if runtime.GOOS == "windows" {
		return Program{Arguments: arguments, Confinement: &confined.Confinement, Release: func() error { return nil }}, nil
	}
	path, err := executablelookup.Find(arguments[0])
	if err != nil {
		return Program{}, err
	}
	// The terminal completes the environment: only what the sandbox adds is
	// looked for here.
	command := &exec.Cmd{Path: path, Args: arguments, Dir: directory, Env: []string{}}
	release, err := confined.Apply(command)
	if err != nil {
		return Program{}, err
	}
	environment := make(map[string]string, len(command.Env))
	for _, variable := range command.Env {
		name, value, _ := strings.Cut(variable, "=")
		environment[name] = value
	}
	return Program{Arguments: command.Args, Environment: environment, Release: release}, nil
}

// KeepTemporaryFolder keeps a folder of MakeTemporaryFolder for a program that
// may run longer than any other confined command, also one an earlier
// application started. The function it returns removes the folder.
func KeepTemporaryFolder(folder string) func() {
	ended := make(chan struct{})
	go func() {
		ticker := time.NewTicker(temporaryFolderRenewal)
		defer ticker.Stop()
		for {
			select {
			case <-ended:
				return
			case now := <-ticker.C:
				_ = os.Chtimes(folder, now, now)
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(ended)
			removeFolder(folder)
		})
	}
}
