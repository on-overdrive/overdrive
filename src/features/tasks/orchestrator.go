package tasks

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Dependencies are the collaborators of the orchestrator.
type Dependencies struct {
	Repository     *Repository
	Projects       ProjectSource
	Worktrees      WorktreeManager
	Contexts       ContextSource
	Agents         AgentLauncher
	Terminals      TerminalRunner
	Sessions       SessionStore
	Layouts        LayoutStore
	Hooks          HookEnvironment
	Publisher      eventbus.Publisher
	HookExecutable string
}

// Orchestrator drives tasks. Other features reach it through the methods
// that are not part of Service, such as SetStatus.
type Orchestrator struct {
	dependencies Dependencies

	mutex sync.Mutex
	// runningSessions maps a task to the identifier of its running session.
	runningSessions map[string]string
	taskLocks       map[string]*sync.Mutex
}

// NewOrchestrator returns an orchestrator using the dependencies.
func NewOrchestrator(dependencies Dependencies) *Orchestrator {
	return &Orchestrator{
		dependencies:    dependencies,
		runningSessions: map[string]string{},
		taskLocks:       map[string]*sync.Mutex{},
	}
}

// CreateRequest describes a new task.
type CreateRequest struct {
	ProjectID                string     `json:"projectId"`
	Title                    string     `json:"title"`
	ProviderIdentifier       string     `json:"providerIdentifier"`
	ContextProfileIdentifier string     `json:"contextProfileIdentifier"`
	StartPoint               StartPoint `json:"startPoint"`
	BranchName               string     `json:"branchName"`
	Notes                    string     `json:"notes"`
	IssueDescription         string     `json:"issueDescription"`
	PinnedFiles              []string   `json:"pinnedFiles"`
}

// Create records the task and prepares it in the background: worktree,
// shared files, context, setup script, then the agent. Progress is reported
// through worktree creation progress events.
func (orchestrator *Orchestrator) Create(request CreateRequest) (domain.Task, error) {
	project, err := orchestrator.dependencies.Projects.Find(request.ProjectID)
	if err != nil {
		return domain.Task{}, err
	}

	now := time.Now()
	task := domain.Task{
		ID:                       domain.NewIdentifier(),
		ProjectID:                project.ID,
		Title:                    strings.TrimSpace(request.Title),
		ProviderIdentifier:       request.ProviderIdentifier,
		ContextProfileIdentifier: request.ContextProfileIdentifier,
		Status:                   domain.TaskStatusCreating,
		CreatedAt:                now,
		UpdatedAt:                now,
	}
	if err := task.Validate(); err != nil {
		return domain.Task{}, err
	}
	if err := orchestrator.dependencies.Repository.Save(task); err != nil {
		return domain.Task{}, err
	}
	orchestrator.publishTask(task)

	taskContext := domain.TaskContext{
		TaskID:           task.ID,
		Notes:            request.Notes,
		IssueDescription: request.IssueDescription,
		PinnedFiles:      request.PinnedFiles,
	}
	go orchestrator.prepare(task, project, request, taskContext)
	return task, nil
}

func (orchestrator *Orchestrator) prepare(task domain.Task, project domain.Project, request CreateRequest, taskContext domain.TaskContext) {
	ctx := context.Background()
	fail := func(message string, err error) {
		orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepFailed, message+": "+readableError(err))
		orchestrator.SetStatus(task.ID, domain.TaskStatusFailed)
	}

	configuration, err := orchestrator.dependencies.Projects.LoadConfiguration(project.Path)
	if err != nil {
		fail("Could not read "+domain.ProjectConfigurationFileName, err)
		return
	}

	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepCreatingWorktree, "Creating the worktree")
	worktree, err := orchestrator.dependencies.Worktrees.Create(ctx, WorktreeSpecification{
		RepositoryPath: project.Path,
		BaseBranch:     project.BaseBranch,
		Directory:      configuration.Worktree.Directory,
		Title:          task.Title,
		BranchName:     request.BranchName,
		StartPoint:     request.StartPoint,
		SharedFiles:    configuration.Worktree.SharedFiles,
	})
	if err != nil {
		fail("Could not create the worktree", err)
		return
	}
	task.Branch = worktree.Branch
	task.WorktreePath = worktree.Path
	task.StartPoint = worktree.StartPoint
	task.UpdatedAt = time.Now()
	if err := orchestrator.dependencies.Repository.Save(task); err != nil {
		fail("Could not save the task", err)
		return
	}
	orchestrator.publishTask(task)

	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepWritingContext, "Writing the task context")
	_ = orchestrator.dependencies.Worktrees.ExcludeFromGit(ctx, project.Path, orchestrator.dependencies.Contexts.ContextDirectory()+"/")
	if err := orchestrator.dependencies.Contexts.SaveTaskContext(taskContext); err != nil {
		fail("Could not save the task context", err)
		return
	}

	if script := strings.TrimSpace(configuration.Worktree.SetupScript); script != "" {
		orchestrator.runSetupScript(task, script)
	}

	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepStartingAgent, "Starting the agent")
	orchestrator.SetStatus(task.ID, domain.TaskStatusIdle)
	if err := orchestrator.Start(task.ID); err != nil {
		fail("Could not start the agent", err)
		return
	}
	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepReady, "Ready")
}

// runSetupScript runs the setup script in a terminal shown under the agent,
// and waits for it to end.
func (orchestrator *Orchestrator) runSetupScript(task domain.Task, script string) {
	setupTerminalID := domain.SetupTerminalID(task.ID)
	_ = orchestrator.dependencies.Layouts.Save(setupLayout(task.ID))

	err := orchestrator.dependencies.Terminals.Start(TerminalStart{
		TerminalID:       setupTerminalID,
		TaskID:           task.ID,
		Role:             domain.TerminalRoleSetup,
		Title:            "Setup",
		Command:          setupCommand(script),
		WorkingDirectory: task.WorktreePath,
	})
	if err != nil {
		orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepRunningSetup, "Could not start the setup script: "+readableError(err))
		return
	}
	// Announced once the terminal exists, so the interface finds it.
	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepRunningSetup, "Running the setup script")
	if exited, err := orchestrator.dependencies.Terminals.Exited(setupTerminalID); err == nil {
		<-exited
	}
}

// DeleteRequest describes how to delete a task.
type DeleteRequest struct {
	TaskID       string `json:"taskId"`
	DeleteBranch bool   `json:"deleteBranch"`
	Force        bool   `json:"force"`
}

// Delete stops the terminals of the task, removes its worktree and forgets
// it. Without force, uncommitted changes and unmerged commits are kept and a
// failure is returned.
func (orchestrator *Orchestrator) Delete(request DeleteRequest) error {
	task, err := orchestrator.dependencies.Repository.Find(request.TaskID)
	if err != nil {
		return err
	}
	project, err := orchestrator.dependencies.Projects.Find(task.ProjectID)
	if err != nil {
		return err
	}

	if task.WorktreePath != "" {
		configuration, _ := orchestrator.dependencies.Projects.LoadConfiguration(project.Path)
		err := orchestrator.dependencies.Worktrees.Remove(context.Background(), WorktreeRemoval{
			SharedFiles:    configuration.Worktree.SharedFiles,
			RepositoryPath: project.Path,
			WorktreePath:   task.WorktreePath,
			Branch:         task.Branch,
			BaseBranch:     project.BaseBranch,
			DeleteBranch:   request.DeleteBranch,
			Force:          request.Force,
		})
		if err != nil {
			return err
		}
	}

	orchestrator.dependencies.Terminals.CloseTask(task.ID)
	if err := orchestrator.dependencies.Repository.Delete(task.ID); err != nil {
		return err
	}
	orchestrator.dependencies.Publisher.Publish(domain.EventTaskRemoved, domain.TaskRemovedEvent{TaskID: task.ID})
	return nil
}

// Rename changes the title of a task. The branch keeps its name.
func (orchestrator *Orchestrator) Rename(taskID string, title string) (domain.Task, error) {
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return domain.Task{}, err
	}
	task.Title = strings.TrimSpace(title)
	if err := task.Validate(); err != nil {
		return domain.Task{}, err
	}
	task.UpdatedAt = time.Now()
	if err := orchestrator.dependencies.Repository.Save(task); err != nil {
		return domain.Task{}, err
	}
	orchestrator.publishTask(task)
	return task, nil
}

// SetStatus records the status of a task and announces the change. Hooks,
// the activity detector and agent exits report statuses through it.
func (orchestrator *Orchestrator) SetStatus(taskID string, status domain.TaskStatus) {
	if !status.Valid() {
		return
	}
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil || task.Status == status {
		return
	}
	previous := task.Status
	task.Status = status
	task.UpdatedAt = time.Now()
	if err := orchestrator.dependencies.Repository.Save(task); err != nil {
		return
	}
	orchestrator.dependencies.Publisher.Publish(domain.EventTaskStatusChanged, domain.TaskStatusChangedEvent{
		TaskID:   taskID,
		Status:   status,
		Previous: previous,
		Title:    task.Title,
	})
	orchestrator.publishTask(task)
}

// RecoverAfterRestart marks the tasks whose agent ran when the application
// stopped: their agent is gone and can be resumed.
func (orchestrator *Orchestrator) RecoverAfterRestart() error {
	tasks, err := orchestrator.dependencies.Repository.List()
	if err != nil {
		return err
	}
	for _, task := range tasks {
		switch task.Status {
		case domain.TaskStatusCreating:
			orchestrator.SetStatus(task.ID, domain.TaskStatusFailed)
		case domain.TaskStatusRunning, domain.TaskStatusWaitingForInput:
			orchestrator.SetStatus(task.ID, domain.TaskStatusIdle)
		}
	}
	return nil
}

// TaskUsesHooks reports whether the agent of the task reports its state
// through hooks, so the activity detector can stay quiet.
func (orchestrator *Orchestrator) TaskUsesHooks(taskID string) bool {
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return false
	}
	return orchestrator.dependencies.Agents.SupportsHooks(task.ProviderIdentifier)
}

func (orchestrator *Orchestrator) lockTask(taskID string) func() {
	orchestrator.mutex.Lock()
	lock, exists := orchestrator.taskLocks[taskID]
	if !exists {
		lock = &sync.Mutex{}
		orchestrator.taskLocks[taskID] = lock
	}
	orchestrator.mutex.Unlock()
	lock.Lock()
	return lock.Unlock
}

func (orchestrator *Orchestrator) publishTask(task domain.Task) {
	orchestrator.dependencies.Publisher.Publish(domain.EventTaskChanged, task)
}

func (orchestrator *Orchestrator) reportProgress(taskID string, step domain.WorktreeCreationStep, message string) {
	orchestrator.dependencies.Publisher.Publish(domain.EventWorktreeCreationProgress, domain.WorktreeCreationProgressEvent{
		TaskID:  taskID,
		Step:    step,
		Message: message,
	})
}

func readableError(err error) string {
	var failure *failures.Failure
	if ok := asFailure(err, &failure); ok {
		return failure.Message
	}
	return err.Error()
}
