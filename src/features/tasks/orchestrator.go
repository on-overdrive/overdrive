package tasks

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Dependencies are the collaborators of the orchestrator.
type Dependencies struct {
	Repository   *Repository
	Projects     ProjectSource
	Worktrees    WorktreeManager
	Contexts     ContextSource
	Agents       AgentLauncher
	Terminals    TerminalRunner
	Sessions     SessionStore
	Layouts      LayoutStore
	Hooks        HookEnvironment
	Interpreters HookInterpreters
	Settings     SettingsStore
	Branches     BranchReader
	// Accounts tell the Claude account a new session runs with; nil runs it
	// with the one asked for.
	Accounts AccountResolver
	// Issues briefs the agent of a task about a tracker issue; nil without a
	// tracker.
	Issues IssueBriefs
	// SSHConnections names the SSH connections in the context of the agents;
	// nil names none.
	SSHConnections SSHConnectionNames
	// Workflows tells the stage of a task in the context of its agent; nil
	// tells nothing.
	Workflows WorkflowStandings
	// Factory takes the tasks created from the factory; nil without one.
	Factory Factory
	// Checks stops the checks of a task before its worktree goes; nil until
	// UseWorktreeChecks.
	Checks WorktreeChecks
	// OverdriveTools lists the MCP tools of Overdrive; nil lists none.
	OverdriveTools OverdriveTools
	// Conversations reads the cost of resuming a conversation, for the token
	// savings; nil reads nothing and every resume is free.
	Conversations ConversationInspector
	// Extras tells what a project asks of its agents, such as the MCP servers
	// of a bot; nil asks for none.
	Extras         AgentExtrasSource
	Publisher      eventbus.Publisher
	HookExecutable string
}

// Orchestrator drives tasks. Other features reach it through the methods
// that are not part of Service, such as SetStatus.
type Orchestrator struct {
	dependencies Dependencies

	mutex sync.Mutex
	// runningAgents maps an agent terminal to its running session.
	runningAgents map[string]runningAgent
	// agentStatuses holds the status of each agent of each task; the task
	// shows the most urgent one.
	agentStatuses map[string]map[string]domain.TaskStatus
	// agentStatusSince tells when each agent took its status, by task then
	// agent, so an agent is told something only once it has been quiet.
	agentStatusSince map[string]map[string]time.Time
	// lastOutput tells when each terminal last printed, under outputMutex:
	// output is frequent, and must not wait for the main lock.
	outputMutex sync.Mutex
	lastOutput  map[string]time.Time
	// detectedAgents maps a shell to the agent the user started in it.
	detectedAgents map[string]string
	// lastCompaction tells when Overdrive last asked each agent to compact.
	lastCompaction map[string]time.Time
	taskLocks      map[string]*sync.Mutex

	// rememberMutex orders the writes of the list of running agents.
	rememberMutex sync.Mutex
	// quitting freezes that list while the application stops.
	quitting bool

	// preparing counts the tasks being prepared. closing ends their preparation
	// once closed, under mutex.
	preparing sync.WaitGroup
	closing   chan struct{}
}

// NewOrchestrator returns an orchestrator using the dependencies.
func NewOrchestrator(dependencies Dependencies) *Orchestrator {
	return &Orchestrator{
		dependencies:     dependencies,
		runningAgents:    map[string]runningAgent{},
		agentStatusSince: map[string]map[string]time.Time{},
		lastOutput:       map[string]time.Time{},
		agentStatuses:    map[string]map[string]domain.TaskStatus{},
		detectedAgents:   map[string]string{},
		lastCompaction:   map[string]time.Time{},
		taskLocks:        map[string]*sync.Mutex{},
		closing:          make(chan struct{}),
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
	// WithoutAgent opens the worktree with a shell instead of starting the
	// agent, for a branch the user opens to look at or to work on by hand.
	WithoutAgent bool `json:"withoutAgent"`
	// Prompt is the first instruction given to the agent, which then works
	// without waiting for the user.
	Prompt string `json:"prompt"`
	// Work is what the task is for, which can choose the model of its agent;
	// empty for the work of the user.
	Work domain.AgentWork `json:"work,omitempty"`
	// Model and Effort are those chosen for this task alone; empty to keep
	// those of the settings.
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
	// Mode is the permission mode chosen for this task; empty for that of the
	// settings.
	Mode string `json:"mode,omitempty"`
	// LeadTaskID is the task whose agent leads the new one; empty for none.
	LeadTaskID string `json:"leadTaskId,omitempty"`
	// LeadTerminalID is the terminal of that agent; empty for the first one.
	LeadTerminalID string `json:"leadTerminalId,omitempty"`
	// FactoryStage is where the task starts in the factory; nil for a task that
	// is not in it.
	FactoryStage *FactoryStage `json:"factoryStage,omitempty"`
	// AllowedSetup is the only setup script that may run, as SetupScript gives
	// it, for a task an agent in a sandbox creates: it may change the one of the
	// repository once the user read it. Nil lets any run.
	AllowedSetup *string `json:"-"`
}

// FactoryStage is a stage of a workflow of the factory.
type FactoryStage struct {
	WorkflowID string `json:"workflowId"`
	StageID    string `json:"stageId"`
}

// Create records the task and prepares it in the background: worktree,
// shared files, context, setup script, then the agent. Progress is reported
// through worktree creation progress events.
func (orchestrator *Orchestrator) Create(request CreateRequest) (domain.Task, error) {
	project, err := orchestrator.dependencies.Projects.Find(request.ProjectID)
	if err != nil {
		return domain.Task{}, err
	}
	if !project.GitRepository {
		return domain.Task{}, failures.New(failures.KindConflict, project.Name+" is not a git repository: worktrees are not available")
	}

	now := time.Now()
	task := domain.Task{
		ID:                       domain.NewIdentifier(),
		ProjectID:                project.ID,
		Kind:                     domain.TaskKindWorktree,
		Title:                    strings.TrimSpace(request.Title),
		ProviderIdentifier:       request.ProviderIdentifier,
		ContextProfileIdentifier: request.ContextProfileIdentifier,
		Status:                   domain.TaskStatusCreating,
		LeadTaskID:               request.LeadTaskID,
		LeadTerminalID:           request.LeadTerminalID,
		CreatedAt:                now,
		UpdatedAt:                now,
	}
	if err := task.Validate(); err != nil {
		return domain.Task{}, err
	}
	if err := orchestrator.dependencies.Repository.Save(task); err != nil {
		return domain.Task{}, err
	}
	if err := orchestrator.enterFactory(task, request); err != nil {
		return domain.Task{}, errors.Join(err, orchestrator.dependencies.Repository.Delete(task.ID))
	}
	orchestrator.publishTask(task)

	taskContext := domain.TaskContext{
		TaskID:           task.ID,
		Notes:            request.Notes,
		IssueDescription: request.IssueDescription,
		PinnedFiles:      request.PinnedFiles,
	}
	orchestrator.prepareInBackground(task, project, request, taskContext)
	return task, nil
}

// UseWorktreeChecks sets what stops the checks of the deleted tasks. It is
// called once at start: the checks need the tasks first.
func UseWorktreeChecks(service *Service, checks WorktreeChecks) {
	service.orchestrator.dependencies.Checks = checks
}

// enterFactory puts a task created from the factory in its stage, which its
// agent learns when it starts.
func (orchestrator *Orchestrator) enterFactory(task domain.Task, request CreateRequest) error {
	if request.FactoryStage == nil || orchestrator.dependencies.Factory == nil {
		return nil
	}
	return orchestrator.dependencies.Factory.Enter(task.ID, *request.FactoryStage, AgentStartRequest{
		ProviderIdentifier: task.ProviderIdentifier,
		Choice:             domain.ModelChoice{Model: strings.TrimSpace(request.Model), Effort: request.Effort},
		Mode:               request.Mode,
	})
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
		TakenPaths:     orchestrator.worktreePathsBesides(task.ID),
	})
	if err != nil {
		orchestrator.noteBlockedBranch(ctx, task, project, request.StartPoint, err)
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
	if orchestrator.isClosing() {
		return
	}
	orchestrator.publishTask(task)

	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepWritingContext, "Writing the task context")
	_ = orchestrator.dependencies.Worktrees.ExcludeFromGit(ctx, project.Path, orchestrator.dependencies.Contexts.ContextDirectory()+"/")
	if taskContext.IssueDescription == "" {
		taskContext.IssueDescription = orchestrator.issueBrief(task)
	}
	if orchestrator.isClosing() {
		return
	}
	if err := orchestrator.dependencies.Contexts.SaveTaskContext(taskContext); err != nil {
		fail("Could not save the task context", err)
		return
	}

	hooks := orchestrator.setupHooks(project.ID, configuration.Worktree.SetupScript)
	if request.AllowedSetup != nil && setupText(hooks) != *request.AllowedSetup {
		fail("The setup script did not run", failures.New(failures.KindConflict, "it changed since you read it"))
		return
	}
	setupScript := orchestrator.worktreeScript(task.ID, hooks)
	if request.WithoutAgent && setupScript == "" {
		if err := orchestrator.dependencies.Layouts.Save(shellLayout(task.ID)); err != nil {
			fail("Could not save the layout", err)
			return
		}
	}
	if setupScript != "" {
		orchestrator.runSetupScript(task, project, setupScript)
	}
	if orchestrator.isClosing() {
		return
	}
	if request.WithoutAgent {
		orchestrator.SetStatus(task.ID, domain.TaskStatusIdle)
		orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepReady, "Ready")
		return
	}

	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepStartingAgent, "Starting the agent")
	orchestrator.SetStatus(task.ID, domain.TaskStatusIdle)
	start := AgentStartRequest{
		TaskID: task.ID, TerminalID: domain.AgentTerminalID(task.ID), Prompt: request.Prompt, Work: request.Work,
		Choice: domain.ModelChoice{Model: strings.TrimSpace(request.Model), Effort: request.Effort},
		Mode:   request.Mode,
	}
	if err := orchestrator.StartAgent(start); err != nil {
		fail("Could not start the agent", err)
		return
	}
	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepReady, "Ready")
}

// issueBrief reads the issue a task is about, found in its title or its
// branch, so its agent starts knowing what the issue asks. It is empty when
// there is no issue or the tracker cannot tell.
func (orchestrator *Orchestrator) issueBrief(task domain.Task) string {
	if orchestrator.dependencies.Issues == nil {
		return ""
	}
	key := issueKeyOf(task.Title, task.Branch)
	if key == "" {
		return ""
	}
	brief, err := orchestrator.dependencies.Issues.IssueBrief(key)
	if err != nil {
		return ""
	}
	return brief
}

// runSetupScript runs the setup script in a terminal shown under the agent,
// and waits for it to end, or for the application to close.
func (orchestrator *Orchestrator) runSetupScript(task domain.Task, project domain.Project, script string) {
	setupTerminalID := domain.SetupTerminalID(task.ID)
	_ = orchestrator.dependencies.Layouts.Save(setupLayout(task.ID))

	err := orchestrator.dependencies.Terminals.Start(TerminalStart{
		TerminalID:       setupTerminalID,
		TaskID:           task.ID,
		Role:             domain.TerminalRoleSetup,
		Title:            "Setup",
		Command:          setupCommand(script),
		WorkingDirectory: task.WorktreePath,
		Environment:      worktreeHookEnvironment(task, project),
	})
	if err != nil {
		orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepRunningSetup, "Could not start the setup script: "+readableError(err))
		return
	}
	// Announced once the terminal exists, so the interface finds it.
	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepRunningSetup, "Running the setup script")
	if exited, err := orchestrator.dependencies.Terminals.Exited(setupTerminalID); err == nil {
		select {
		case <-exited:
		case <-orchestrator.closing:
		}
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
	if task.IsMain() {
		return failures.New(failures.KindConflict, "the main workspace goes with its project: remove the project instead")
	}
	project, err := orchestrator.dependencies.Projects.Find(task.ProjectID)
	if err != nil {
		return err
	}

	// Stopped first: on Windows a shell working in the worktree keeps its
	// folder from being removed.
	orchestrator.dependencies.Terminals.CloseTask(task.ID)
	resumeChecks := func() {}
	if orchestrator.dependencies.Checks != nil {
		resumeChecks = orchestrator.dependencies.Checks.Stop(task.ID)
	}
	// A worktree another task uses stays: only this task goes.
	if task.WorktreePath != "" && !orchestrator.sharesWorktree(task) {
		removal := orchestrator.removalOf(task, project)
		removal.DeleteBranch, removal.Force = request.DeleteBranch, request.Force
		if err := orchestrator.dependencies.Worktrees.Remove(context.Background(), removal); err != nil {
			// It may fail once the worktree is gone, over the branch.
			if !orchestrator.dependencies.Worktrees.Missing(task.WorktreePath) {
				resumeChecks()
			}
			return err
		}
	}

	if err := orchestrator.dependencies.Repository.Delete(task.ID); err != nil {
		return err
	}
	orchestrator.forgetStatuses(task.ID)
	orchestrator.dependencies.Publisher.Publish(domain.EventTaskRemoved, domain.TaskRemovedEvent{TaskID: task.ID})
	return nil
}

// worktreePathsBesides returns the worktree paths of the other tasks, whose
// folder may be gone for a while, as when another tool removed it.
func (orchestrator *Orchestrator) worktreePathsBesides(taskID string) []string {
	tasks, err := orchestrator.dependencies.Repository.List()
	if err != nil {
		return nil
	}
	paths := []string{}
	for _, task := range tasks {
		if task.ID != taskID && task.WorktreePath != "" {
			paths = append(paths, task.WorktreePath)
		}
	}
	return paths
}

// sharesWorktree reports whether another task uses the worktree of task.
func (orchestrator *Orchestrator) sharesWorktree(task domain.Task) bool {
	return slices.ContainsFunc(orchestrator.worktreePathsBesides(task.ID), func(path string) bool {
		return strings.EqualFold(filepath.Clean(path), filepath.Clean(task.WorktreePath))
	})
}

// DeletionRisks tells what deleting a task would lose, so the user is warned
// before anything is removed.
func (orchestrator *Orchestrator) DeletionRisks(taskID string) (RemovalRisks, error) {
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return RemovalRisks{}, err
	}
	project, err := orchestrator.dependencies.Projects.Find(task.ProjectID)
	if err != nil {
		return RemovalRisks{}, err
	}
	if task.IsMain() || task.WorktreePath == "" || orchestrator.sharesWorktree(task) {
		return RemovalRisks{FirstUncommittedFiles: []string{}}, nil
	}
	return orchestrator.dependencies.Worktrees.RemovalRisks(context.Background(), orchestrator.removalOf(task, project)), nil
}

// removalOf describes the worktree of a task, to remove it or weigh the risks.
func (orchestrator *Orchestrator) removalOf(task domain.Task, project domain.Project) WorktreeRemoval {
	configuration, _ := orchestrator.dependencies.Projects.LoadConfiguration(project.Path)
	return WorktreeRemoval{
		SharedFiles:    configuration.Worktree.SharedFiles,
		RepositoryPath: project.Path,
		WorktreePath:   task.WorktreePath,
		Branch:         task.Branch,
		BaseBranch:     project.BaseBranch,
	}
}

// WorktreeMissing reports whether the worktree of a task lost its checkout,
// as when another tool removed it.
func (orchestrator *Orchestrator) WorktreeMissing(taskID string) (bool, error) {
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return false, err
	}
	if task.IsMain() || task.WorktreePath == "" {
		return false, nil
	}
	return orchestrator.dependencies.Worktrees.Missing(task.WorktreePath), nil
}

// RestoreWorktree checks the branch of a task out again where its worktree
// was, so its terminals and agents find their folder.
func (orchestrator *Orchestrator) RestoreWorktree(taskID string) error {
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return err
	}
	if task.IsMain() || task.WorktreePath == "" || task.Branch == "" {
		return failures.New(failures.KindInvalidInput, "this task has no worktree to recreate")
	}
	project, err := orchestrator.dependencies.Projects.Find(task.ProjectID)
	if err != nil {
		return err
	}
	configuration, _ := orchestrator.dependencies.Projects.LoadConfiguration(project.Path)
	if err := orchestrator.dependencies.Worktrees.Restore(context.Background(), WorktreeRestoration{
		RepositoryPath: project.Path,
		WorktreePath:   task.WorktreePath,
		Branch:         task.Branch,
		StartPoint:     task.StartPoint,
		SharedFiles:    configuration.Worktree.SharedFiles,
	}); err != nil {
		return err
	}
	orchestrator.publishTask(task)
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

// RecoverAfterRestart gives every project its main workspace and marks the
// tasks whose agent ran or failed when the application stopped: their agent
// is gone and can be resumed. Agents taken over keep their session and status.
func (orchestrator *Orchestrator) RecoverAfterRestart() error {
	if err := orchestrator.EnsureMainWorkspaces(); err != nil {
		return err
	}
	// Apart from those taken over, no agent runs before the application
	// starts one: a session still open was cut short when it last quit.
	running, followed := orchestrator.takenOver()
	if err := orchestrator.dependencies.Sessions.InterruptOpen(running); err != nil {
		return err
	}
	tasks, err := orchestrator.dependencies.Repository.List()
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if summary, found := followed[task.ID]; found {
			orchestrator.SetStatus(task.ID, summary)
			continue
		}
		switch task.Status {
		case domain.TaskStatusCreating:
			orchestrator.SetStatus(task.ID, domain.TaskStatusFailed)
		case domain.TaskStatusRunning, domain.TaskStatusWaitingForInput:
			orchestrator.SetStatus(task.ID, domain.TaskStatusIdle)
		case domain.TaskStatusFailed:
			// The agent that failed is gone: the task starts again idle. A
			// worktree whose creation failed stays failed.
			if task.WorktreePath != "" {
				orchestrator.SetStatus(task.ID, domain.TaskStatusIdle)
			}
		}
	}
	return nil
}

// takenOver returns the sessions still running and the status of the tasks
// whose agents are followed.
func (orchestrator *Orchestrator) takenOver() ([]string, map[string]domain.TaskStatus) {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	sessionIDs := []string{}
	for _, agent := range orchestrator.runningAgents {
		sessionIDs = append(sessionIDs, agent.sessionID)
	}
	statuses := map[string]domain.TaskStatus{}
	for taskID, agents := range orchestrator.agentStatuses {
		statuses[taskID] = domain.MostUrgent(valuesOf(agents))
	}
	return sessionIDs, statuses
}

// AgentUsesHooks reports whether an agent reports its state through hooks,
// so the activity detector can stay quiet.
func (orchestrator *Orchestrator) AgentUsesHooks(taskID string, agentID string) bool {
	orchestrator.mutex.Lock()
	agent, running := orchestrator.runningAgents[agentID]
	_, detected := orchestrator.detectedAgents[agentID]
	orchestrator.mutex.Unlock()
	// An agent typed in a shell was started without the hooks.
	if detected {
		return false
	}
	if running {
		return orchestrator.dependencies.Agents.SupportsHooks(agent.providerIdentifier)
	}
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	return err == nil && orchestrator.dependencies.Agents.SupportsHooks(task.ProviderIdentifier)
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

// mainWorkspaceTitle names the main workspace when the folder has no branch.
const mainWorkspaceTitle = "main"

// EnsureMainWorkspaces gives every project its main workspace.
func (orchestrator *Orchestrator) EnsureMainWorkspaces() error {
	projects, err := orchestrator.dependencies.Projects.List()
	if err != nil {
		return err
	}
	for _, project := range projects {
		if err := orchestrator.EnsureMainWorkspace(project.ID); err != nil {
			return err
		}
	}
	return nil
}

// EnsureMainWorkspace creates the workspace of the project folder itself,
// showing a shell, unless it exists.
func (orchestrator *Orchestrator) EnsureMainWorkspace(projectID string) error {
	if _, found, err := orchestrator.dependencies.Repository.MainOf(projectID); err != nil || found {
		return err
	}
	project, err := orchestrator.dependencies.Projects.Find(projectID)
	if err != nil {
		return err
	}
	title := project.BaseBranch
	if title == "" {
		title = mainWorkspaceTitle
	}
	now := time.Now()
	task := domain.Task{
		ID:           domain.NewIdentifier(),
		ProjectID:    project.ID,
		Kind:         domain.TaskKindMain,
		Title:        title,
		Branch:       project.BaseBranch,
		WorktreePath: project.Path,
		StartPoint:   project.BaseBranch,
		Status:       domain.TaskStatusIdle,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := orchestrator.dependencies.Repository.Save(task); err != nil {
		return err
	}
	if err := orchestrator.dependencies.Layouts.Save(shellLayout(task.ID)); err != nil {
		return err
	}
	orchestrator.publishTask(task)
	return nil
}

// CloseProjectTerminals stops the processes of the tasks of a project about
// to be removed.
func (orchestrator *Orchestrator) CloseProjectTerminals(projectID string) {
	tasks, err := orchestrator.dependencies.Repository.List()
	if err != nil {
		return
	}
	for _, task := range tasks {
		if task.ProjectID == projectID {
			orchestrator.dependencies.Terminals.CloseTask(task.ID)
		}
	}
}
