package terminals

import "github.com/overdrive-app/overdrive/src/domain"

// Service is the part of the terminals the frontend calls. Agents are started
// by the tasks feature through the Manager, never from the frontend.
type Service struct {
	manager *Manager
}

// NewService returns the frontend facade of the manager.
func NewService(manager *Manager) *Service {
	return &Service{manager: manager}
}

// OpenShellRequest asks for a shell in the worktree of a task.
type OpenShellRequest struct {
	TerminalID       string `json:"terminalId"`
	TaskID           string `json:"taskId"`
	WorkingDirectory string `json:"workingDirectory"`
	// Shell is the identifier of an installed shell; empty opens the default
	// one, as does a shell no longer installed.
	Shell   string `json:"shell"`
	Columns int    `json:"columns"`
	Rows    int    `json:"rows"`
}

// OpenShell starts the user's shell in a new terminal. Every view of a shell
// asks for it, so a terminal that exists is returned as it is.
func (service *Service) OpenShell(request OpenShellRequest) (Description, error) {
	if existing, err := service.manager.Describe(request.TerminalID); err == nil {
		return existing, nil
	}
	command, environment := shellCommand(request.Shell)
	return service.manager.Start(StartOptions{
		TerminalID:       request.TerminalID,
		TaskID:           request.TaskID,
		Role:             domain.TerminalRoleShell,
		Title:            "Shell",
		Command:          command,
		WorkingDirectory: request.WorkingDirectory,
		Environment:      environment,
		Columns:          request.Columns,
		Rows:             request.Rows,
	})
}

// Shells lists the shells installed on this computer.
func (service *Service) Shells() []Shell {
	return installedShells()
}

// SetColors tells the colors of the theme, which programs ask the terminals
// for to choose their own.
func (service *Service) SetColors(colors Colors) {
	service.manager.SetColors(colors)
}

// Write sends keyboard input to a terminal.
func (service *Service) Write(terminalID string, data string) error {
	return service.manager.Write(terminalID, data)
}

// Resize changes the size of a terminal in characters.
func (service *Service) Resize(terminalID string, columns int, rows int) error {
	return service.manager.Resize(terminalID, columns, rows)
}

// Snapshot returns the recent output of a terminal.
func (service *Service) Snapshot(terminalID string) (Snapshot, error) {
	return service.manager.show(terminalID)
}

// Describe returns the state of a terminal; a missing terminal is not an
// error, since the interface asks before starting one.
func (service *Service) Describe(terminalID string) Description {
	description, err := service.manager.Describe(terminalID)
	if err != nil {
		return Description{ID: terminalID}
	}
	return description
}

// List returns the terminals of a task.
func (service *Service) List(taskID string) []Description {
	return service.manager.List(taskID)
}

// Close stops a terminal.
func (service *Service) Close(terminalID string) error {
	return service.manager.Close(terminalID)
}
