package tasks

import "github.com/overdrive-app/overdrive/src/domain"

// Service is the part of the orchestrator the frontend calls.
type Service struct {
	orchestrator *Orchestrator
	repository   *Repository
}

// NewService returns the frontend facade of the orchestrator.
func NewService(orchestrator *Orchestrator, repository *Repository) *Service {
	return &Service{orchestrator: orchestrator, repository: repository}
}

// List returns every task, newest first.
func (service *Service) List() ([]domain.Task, error) {
	return service.repository.List()
}

// Create starts preparing a new task and returns it right away.
func (service *Service) Create(request CreateRequest) (domain.Task, error) {
	return service.orchestrator.Create(request)
}

// Start runs the agent of a task in a new session.
func (service *Service) Start(taskID string) error {
	return service.orchestrator.Start(taskID)
}

// StartAgent runs an agent in a terminal of a workspace: its first agent, or
// another one in a new tab, with the chosen provider.
func (service *Service) StartAgent(request AgentStartRequest) error {
	return service.orchestrator.StartAgent(request)
}

// AuditClaudeConfiguration runs Claude Code in the given agent terminal of the
// task to check its installation and review the user's configuration
// (CLAUDE.md, settings, hooks, skills, MCP servers), then suggest fixes.
func (service *Service) AuditClaudeConfiguration(taskID string, terminalID string) error {
	return service.orchestrator.StartAgent(AgentStartRequest{
		TaskID:             taskID,
		TerminalID:         terminalID,
		ProviderIdentifier: "claude-code",
		Prompt:             "/doctor prompt-audit",
	})
}

// Transfer hands the work of a session over to another agent.
func (service *Service) Transfer(request TransferRequest) error {
	return service.orchestrator.Transfer(request)
}

// Resume continues the last agent session of a task.
func (service *Service) Resume(taskID string) error {
	return service.orchestrator.Resume(taskID)
}

// Stop ends the agent of a task.
func (service *Service) Stop(taskID string) error {
	return service.orchestrator.Stop(taskID)
}

// Rename changes the title of a task.
func (service *Service) Rename(taskID string, title string) (domain.Task, error) {
	return service.orchestrator.Rename(taskID, title)
}

// AgentStatuses returns the status of each agent of a task, by terminal.
func (service *Service) AgentStatuses(taskID string) map[string]domain.TaskStatus {
	return service.orchestrator.AgentStatuses(taskID)
}

// WorktreeHooks returns the scripts run after a worktree is created, for
// every project and per project.
func (service *Service) WorktreeHooks() (WorktreeHooks, error) {
	return service.orchestrator.WorktreeHooks()
}

// SetWorktreeHook sets the script run after a worktree of a project is
// created, or of every project when the project identifier is empty.
func (service *Service) SetWorktreeHook(projectID string, script string) error {
	return service.orchestrator.SetWorktreeHook(projectID, script)
}

// SetWorktreeHookInterpreter chooses the interpreter of the hook of a
// project, or of every project when the project identifier is empty; empty
// runs it in the default shell.
func (service *Service) SetWorktreeHookInterpreter(projectID string, interpreter string) error {
	return service.orchestrator.SetWorktreeHookInterpreter(projectID, interpreter)
}

// AutoResume reports whether agents resume on launch.
func (service *Service) AutoResume() bool {
	return service.orchestrator.AutoResume()
}

// SetAutoResume turns the resume of agents on launch on or off.
func (service *Service) SetAutoResume(enabled bool) error {
	return service.orchestrator.SetAutoResume(enabled)
}

// TokenSavings returns the preferences that keep agents from spending tokens
// for nothing.
func (service *Service) TokenSavings() TokenSavings {
	return service.orchestrator.TokenSavings()
}

// OverdriveTools lists the MCP tools of Overdrive, which the token savings
// turn off one by one.
func (service *Service) OverdriveTools() []OverdriveTool {
	if service.orchestrator.dependencies.OverdriveTools == nil {
		return []OverdriveTool{}
	}
	return service.orchestrator.dependencies.OverdriveTools.List()
}

// SetTokenSavings stores the token savings.
func (service *Service) SetTokenSavings(savings TokenSavings) error {
	return service.orchestrator.SetTokenSavings(savings)
}

// ResumeCost tells what resuming an agent would cost, so the interface can
// warn before it resumes a costly conversation.
func (service *Service) ResumeCost(request AgentStartRequest) ResumeCost {
	return service.orchestrator.ResumeCost(request)
}

// LinkedTasks reports whether agents are told they can start linked tasks
// in the other projects.
func (service *Service) LinkedTasks() bool {
	return service.orchestrator.LinkedTasks()
}

// SetLinkedTasks turns the linked tasks on or off.
func (service *Service) SetLinkedTasks(enabled bool) error {
	return service.orchestrator.SetLinkedTasks(enabled)
}

// Delete removes a task and its worktree.
func (service *Service) Delete(request DeleteRequest) error {
	return service.orchestrator.Delete(request)
}

// DeletionRisks tells what deleting a task would lose: uncommitted files and
// commits neither pushed nor in the base branch.
func (service *Service) DeletionRisks(taskID string) (RemovalRisks, error) {
	return service.orchestrator.DeletionRisks(taskID)
}

// WorktreeMissing reports whether the worktree of a task lost its checkout.
func (service *Service) WorktreeMissing(taskID string) (bool, error) {
	return service.orchestrator.WorktreeMissing(taskID)
}

// RestoreWorktree checks the branch of a task out again where its worktree was.
func (service *Service) RestoreWorktree(taskID string) error {
	return service.orchestrator.RestoreWorktree(taskID)
}

// BlockingWorktree returns the worktree holding the branch of a task whose
// own worktree could not be created; nothing when none holds it.
func (service *Service) BlockingWorktree(taskID string) (*BlockingWorktree, error) {
	return service.orchestrator.BlockingWorktreeOf(taskID)
}

// ReopenWorktree lets a task work in the worktree holding its branch, and
// returns the task working there.
func (service *Service) ReopenWorktree(taskID string) (string, error) {
	return service.orchestrator.ReopenWorktree(taskID)
}

// RemoveBlockingWorktree removes the worktree holding the branch of a task
// and creates the worktree of the task again.
func (service *Service) RemoveBlockingWorktree(taskID string, force bool) error {
	return service.orchestrator.RemoveBlockingWorktree(taskID, force)
}

// MarkSeen clears the attention status of a task once the user looked at
// it: a completed turn or a failed agent becomes idle. A task that failed
// before any agent ran, as when its worktree could not be created, stays
// failed.
func (service *Service) MarkSeen(taskID string) error {
	task, err := service.repository.Find(taskID)
	if err != nil {
		return err
	}
	if task.Status != domain.TaskStatusCompleted && task.Status != domain.TaskStatusFailed {
		return nil
	}
	if !service.orchestrator.ClearFinished(taskID) && task.Status == domain.TaskStatusCompleted {
		service.orchestrator.SetStatus(taskID, domain.TaskStatusIdle)
	}
	return nil
}
