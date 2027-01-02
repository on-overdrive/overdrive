package projectruns

import (
	"context"
	"fmt"
	"log/slog"
	"maps"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// Sandbox holds the runs an agent in one starts: the command is its own, or
// runs what it wrote.
type Sandbox struct {
	// Confinement is what the run may do. Each has a temporary folder of its own.
	Confinement confinement.Command
	// TemporaryFolders is where these folders are made: no agent in a sandbox may
	// write there.
	TemporaryFolders string
	// Allowed reports whether the user already lets the agent run a command in a
	// directory outside its sandbox.
	Allowed func(command string, directory string) (bool, error)
	// Leave returns, once the user lets the command run outside the sandbox, the
	// directory they saw. It is nil when the agent does not ask for it.
	Leave func(command string, directory string) (string, error)
}

// holding returns the sandbox of a run and where it runs. There is none for an
// agent that runs free, or once the user lets the command out.
func (sandbox *Sandbox) holding(interpreter string, script string, directory string) (*Sandbox, string, error) {
	if sandbox == nil {
		return nil, directory, nil
	}
	command := script
	if interpreter != "" {
		// What the user allowed for the shell is not allowed for another program.
		command = "# " + interpreter + "\n" + script
	}
	if sandbox.Leave != nil {
		directory, err := sandbox.Leave(command, directory)
		return nil, directory, err
	}
	allowed, err := sandbox.Allowed(command, directory)
	if err != nil {
		return nil, "", fmt.Errorf("reading what may run outside the sandbox: %w", err)
	}
	if allowed {
		return nil, directory, nil
	}
	return sandbox, directory, nil
}

// launch is what a run starts, and what its sandbox needs.
type launch struct {
	command         []string
	environment     map[string]string
	confinement     *confinement.Confinement
	temporaryFolder string
	release         func()
}

// launch prepares a run, in its sandbox when it has one: it never falls back to
// a run without it.
func (service *Service) launch(request startRequest) (launch, error) {
	environment := map[string]string{"OVERDRIVE_WORKSPACE_PATH": request.WorkspaceDirectory}
	if request.sandbox == nil {
		command, err := service.command(request.ProjectID, "", request.interpreter, request.script)
		return launch{command: command, environment: environment, release: func() {}}, err
	}
	temporary, _, err := confinement.MakeTemporaryFolder(request.sandbox.TemporaryFolders)
	if err != nil {
		return launch{}, err
	}
	remove := confinement.KeepTemporaryFolder(temporary)
	prepared, err := service.confine(request, temporary)
	if err != nil {
		remove()
		return launch{}, err
	}
	maps.Copy(environment, prepared.Environment)
	return launch{
		command: prepared.Arguments, environment: environment, confinement: prepared.Confinement, temporaryFolder: temporary,
		release: func() {
			if err := prepared.Release(); err != nil {
				slog.Warn("the sandbox of a run", "error", err)
			}
			remove()
		},
	}, nil
}

func (service *Service) confine(request startRequest, temporary string) (confinement.Program, error) {
	command, err := service.command(request.ProjectID, temporary, request.interpreter, request.script)
	if err != nil {
		return confinement.Program{}, err
	}
	confined := request.sandbox.Confinement.Serving()
	confined.TemporaryFolder = temporary
	if err := confined.Try(context.Background()); err != nil {
		return confinement.Program{}, fmt.Errorf("the agent works in a sandbox, and that of its run could not start, so nothing ran: %w", err)
	}
	program, err := confined.Program(command, request.directory)
	if err != nil {
		return confinement.Program{}, fmt.Errorf("preparing the sandbox of the run: %w", err)
	}
	return program, nil
}
