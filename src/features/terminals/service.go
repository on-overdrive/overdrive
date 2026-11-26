package terminals

import "github.com/gouvern-ai/gouvern-ai/src/domain"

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
	Columns          int    `json:"columns"`
	Rows             int    `json:"rows"`
}

// OpenShell starts the user's shell in a new terminal.
func (service *Service) OpenShell(request OpenShellRequest) (Description, error) {
	return service.manager.Start(StartOptions{
		TerminalID:       request.TerminalID,
		TaskID:           request.TaskID,
		Role:             domain.TerminalRoleShell,
		Title:            "Shell",
		WorkingDirectory: request.WorkingDirectory,
		Columns:          request.Columns,
		Rows:             request.Rows,
	})
}

// Write sends keyboard input to a terminal.
func (service *Service) Write(terminalID string, data string) error {
	return service.manager.Write(terminalID, data)
}

// Resize changes the size of a terminal in characters.
func (service *Service) Resize(terminalID string, columns int, rows int) error {
	return service.manager.Resize(terminalID, columns, rows)
}

// Snapshot returns the recent output of a terminal, encoded in base64.
func (service *Service) Snapshot(terminalID string) (string, error) {
	return service.manager.Snapshot(terminalID)
}

// Describe returns the state of a terminal.
func (service *Service) Describe(terminalID string) (Description, error) {
	return service.manager.Describe(terminalID)
}

// List returns the terminals of a task.
func (service *Service) List(taskID string) []Description {
	return service.manager.List(taskID)
}

// Close stops a terminal.
func (service *Service) Close(terminalID string) error {
	return service.manager.Close(terminalID)
}
