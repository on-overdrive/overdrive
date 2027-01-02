// Package tasks orchestrates the life of a task: it prepares the worktree and
// the context, runs the setup script, starts, resumes and stops the agent, and
// tracks its status. It reaches other features only through the interfaces
// declared here, implemented in src/app.
package tasks

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// ProjectSource finds projects and their configuration.
type ProjectSource interface {
	List() ([]domain.Project, error)
	Find(projectID string) (domain.Project, error)
	LoadConfiguration(repositoryPath string) (domain.ProjectConfiguration, error)
}

// StartPoint is what a new worktree starts from; Kind is "base", "revision"
// or "existingBranch".
type StartPoint struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// WorktreeSpecification describes the worktree of a new task.
type WorktreeSpecification struct {
	RepositoryPath string
	BaseBranch     string
	Directory      string
	Title          string
	BranchName     string
	StartPoint     StartPoint
	SharedFiles    []string
	// TakenPaths belong to other tasks, even when their folder is gone.
	TakenPaths []string
}

// PreparedWorktree is a created worktree.
type PreparedWorktree struct {
	Path       string
	Branch     string
	StartPoint string
}

// WorktreeRemoval describes the worktree of a task to remove.
type WorktreeRemoval struct {
	RepositoryPath string
	WorktreePath   string
	Branch         string
	BaseBranch     string
	DeleteBranch   bool
	Force          bool
	SharedFiles    []string
}

// RemovalRisks is what deleting a task would lose: uncommitted files, and
// commits neither pushed nor in the base branch.
type RemovalRisks struct {
	UncommittedFiles      int      `json:"uncommittedFiles"`
	FirstUncommittedFiles []string `json:"firstUncommittedFiles"`
	UnpushedCommits       int      `json:"unpushedCommits"`
	LostCommits           int      `json:"lostCommits"`
}

// WorktreeManager creates and removes worktrees.
type WorktreeManager interface {
	Create(ctx context.Context, specification WorktreeSpecification) (PreparedWorktree, error)
	Remove(ctx context.Context, removal WorktreeRemoval) error
	// RemovalRisks tells what Remove would lose, without removing anything.
	RemovalRisks(ctx context.Context, removal WorktreeRemoval) RemovalRisks
	ExcludeFromGit(ctx context.Context, repositoryPath string, pattern string) error
	// Missing reports whether the worktree lost its checkout.
	Missing(worktreePath string) bool
	Restore(ctx context.Context, restoration WorktreeRestoration) error
	// CheckedOutAt returns the worktree where a local branch is checked out,
	// empty when none is.
	CheckedOutAt(ctx context.Context, repositoryPath string, branch string) (string, error)
}

// WorktreeRestoration describes a missing worktree to check out again.
type WorktreeRestoration struct {
	RepositoryPath string
	WorktreePath   string
	Branch         string
	StartPoint     string
	SharedFiles    []string
}

// ContextRendering is what the context file of a task is made of.
type ContextRendering struct {
	TaskTitle   string
	Branch      string
	BaseBranch  string
	Profile     *domain.ContextProfile
	TaskContext domain.TaskContext
	// OtherProjects are the names of the projects where the agent can start
	// linked tasks; empty to say nothing.
	OtherProjects []string
	// MainWorkspace tells that the task works in the project folder itself:
	// the tasks it starts get branches of their own.
	MainWorkspace bool
	// Lead names the task that leads this one; empty without a lead.
	Lead string
	// SSHConnections are the names of the SSH connections the agent can ask
	// to use; empty to say nothing.
	SSHConnections []string
	// RunsApplication tells the agent to run the project through Overdrive.
	RunsApplication bool
	// Workflow tells the stage of the task in the workflow of the user; nil
	// says nothing.
	Workflow *domain.WorkflowStanding
}

// WorkflowStandings tells where the tasks are in the workflows of the user.
type WorkflowStandings interface {
	// Standing returns nil without a workflow.
	Standing(taskID string) (*domain.WorkflowStanding, error)
}

// Factory holds the tasks that go through the stages of a workflow.
type Factory interface {
	// Enter puts a new task in a stage, with how its agent starts.
	Enter(taskID string, stage FactoryStage, agent AgentStartRequest) error
}

// WorktreeChecks runs the checks of the projects in the worktrees.
type WorktreeChecks interface {
	// Stop ends those of a task, and returns once nothing of them runs. The
	// result starts them again, for a task that stays after all.
	Stop(taskID string) (resume func())
}

// OverdriveTool is an MCP tool of Overdrive the user can turn off.
type OverdriveTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// OverdriveTools lists the MCP tools of Overdrive.
type OverdriveTools interface {
	List() []OverdriveTool
}

// SSHConnectionNames names the SSH connections the user saved.
type SSHConnectionNames interface {
	Names() []string
}

// HandoffRendering is what the handoff file of a task is made of.
type HandoffRendering struct {
	TaskTitle     string
	PreviousAgent string
	// Transcript is the record of the previous conversation, empty when the
	// agent keeps none that can be found.
	Transcript string
	Notes      string
	// Digest is the end of the previous conversation, empty for none.
	Digest string
	// PreviousWorktree and PreviousBranch tell where the previous agent
	// worked, when it was in another worktree; empty otherwise.
	PreviousWorktree string
	PreviousBranch   string
	// Continuation tells that the same agent goes on in a new session,
	// rather than another agent taking over.
	Continuation bool
}

// ContextSource reads profiles and task contexts and writes the context file.
type ContextSource interface {
	Profile(identifier string) (*domain.ContextProfile, error)
	TaskContext(taskID string) (domain.TaskContext, error)
	SaveTaskContext(taskContext domain.TaskContext) error
	// WriteContext writes the context into the worktree and returns its path,
	// or an empty path when there is no context.
	WriteContext(worktreePath string, rendering ContextRendering) (string, error)
	// WriteHandoff writes what an agent needs to take over from another into
	// the worktree and returns the path of the file.
	WriteHandoff(worktreePath string, rendering HandoffRendering) (string, error)
	// ContextDirectory is the directory of the worktree holding generated
	// files, excluded from git.
	ContextDirectory() string
}

// AgentSpecification gives an agent provider what it needs.
type AgentSpecification struct {
	TaskID           string
	WorkingDirectory string
	ContextFile      string
	HookExecutable   string
	// HookEnvironment identifies the agent to the hook command; agents that
	// run their hooks outside the terminal process need it spelled out.
	HookEnvironment map[string]string
	// Proof is the token that tells Overdrive which agent runs a command. It
	// must stay out of the arguments and of the files.
	Proof string
	// Prompt is the first instruction of a new session, empty to let the
	// agent wait for the user.
	Prompt string
	// AutoCompactPercentage is the share of the context at which the agent
	// compacts its conversation; zero keeps the agent's default.
	AutoCompactPercentage int
	// LeaveOutOverdriveTools keeps the MCP servers of Overdrive out.
	LeaveOutOverdriveTools bool
	// LeftOutOverdriveTools are the MCP tools of Overdrive the server hides.
	LeftOutOverdriveTools []string
	// MCPServers are MCP servers to give the agent besides that of Overdrive.
	MCPServers []MCPServerSpecification
	// Work is what starts the agent, which can choose its model.
	Work domain.AgentWork
	// Choice is the model chosen for this agent, over the one of its work.
	Choice domain.ModelChoice
	// Account is the Claude account the agent runs with; empty for the
	// default one. Other agents than Claude Code ignore it.
	Account string
	// Sandbox is whether this agent runs in a sandbox, over the options of
	// its agent.
	Sandbox domain.SandboxChoice
	// Mode is the permission mode chosen for this agent, over the options of
	// its agent; empty follows them.
	Mode string
}

// MCPServerSpecification is an MCP server to give an agent besides that of
// Overdrive: a command, or with a URL a server reached over HTTP.
type MCPServerSpecification struct {
	Name        string
	Command     string
	Arguments   []string
	Environment map[string]string
	URL         string
	Headers     map[string]string
	// LeftOutTools are the tools of the server the agent does not get.
	LeftOutTools []string
}

// AgentExtras are what a project asks of the agents started in it, besides
// the choices of the user: those of a bot.
type AgentExtras struct {
	// Choice is the model and the effort; empty keeps those of the options.
	Choice domain.ModelChoice
	// ContextProfile is the profile of the context instead of that of the
	// task; empty keeps it.
	ContextProfile string
	MCPServers     []MCPServerSpecification
	// LeftOutOverdriveTools are tools of the MCP server of Overdrive to leave
	// out, besides those turned off in Token savings.
	LeftOutOverdriveTools []string
}

// AgentExtrasSource tells what a project asks of its agents.
type AgentExtrasSource interface {
	// ExtrasOf returns the extras of the agents of a project, false for a
	// project that asks for none.
	ExtrasOf(projectID string) (AgentExtras, bool)
}

// AccountResolver tells the Claude account a new session runs with.
type AccountResolver interface {
	// Resolve returns the account asked for, or the default one in place of
	// none, or of one that no longer exists.
	Resolve(account string) string
}

// GeneratedFile is a file a provider needs before the agent starts.
type GeneratedFile struct {
	Path    string
	Content string
}

// AgentCommand is the command that starts or resumes an agent.
type AgentCommand struct {
	Arguments         []string
	SessionIdentifier string
	Files             []GeneratedFile
	// Environment is added to the environment of the agent.
	Environment map[string]string
	// Confinement limits where the process may write; nil leaves it free.
	Confinement *confinement.Confinement
	// Sandboxed tells that the agent runs in a sandbox.
	Sandboxed bool
	// Mode is the mode the agent starts in, empty for one without modes.
	Mode string
}

// AgentLauncher builds agent commands through the provider registry.
type AgentLauncher interface {
	Launch(providerIdentifier string, specification AgentSpecification) (AgentCommand, error)
	Resume(providerIdentifier string, specification AgentSpecification, sessionIdentifier string) (AgentCommand, error)
	DiscoverSession(ctx context.Context, providerIdentifier string, workingDirectory string, startedAfter time.Time) (string, error)
	SupportsHooks(providerIdentifier string) bool
	SupportsResume(providerIdentifier string) bool
	// SupportsPrompt tells whether a first instruction can be given at launch.
	SupportsPrompt(providerIdentifier string) bool
	// Transcript is the file recording a session, empty when there is none.
	Transcript(providerIdentifier string, sessionIdentifier string) string
	// ReportedMode turns the mode an agent reports into the one to start it
	// with, empty when unknown.
	ReportedMode(providerIdentifier string, reported string) string
}

// TerminalStart describes a process to run in a terminal of the task.
type TerminalStart struct {
	TerminalID       string
	TaskID           string
	Role             domain.TerminalRole
	Title            string
	Command          []string
	WorkingDirectory string
	Environment      map[string]string
	// Confinement limits where the process may write; nil leaves it free.
	Confinement *confinement.Confinement
}

// TerminalRunner runs the agent and setup processes.
type TerminalRunner interface {
	Start(start TerminalStart) error
	Close(terminalID string) error
	CloseTask(taskID string)
	IsRunning(terminalID string) bool
	Exited(terminalID string) (<-chan struct{}, error)
	// Write types into a terminal, as the user would.
	Write(terminalID string, data string) error
}

// SessionStore records agent sessions; the sessions repository implements it.
type SessionStore interface {
	Start(session domain.AgentSession) error
	// Reopen runs a resumed session again, as it now starts.
	Reopen(session domain.AgentSession) error
	// SetProof keeps what recognises the token of the agent, before it starts.
	SetProof(sessionID string, proof string) error
	// SetMode notes the mode the agent of a session went on in.
	SetMode(sessionID string, mode string) error
	SetProviderSessionIdentifier(sessionID string, identifier string) error
	End(sessionID string, endedAt time.Time, exitCode int) error
	Interrupt(sessionID string, endedAt time.Time) error
	// InterruptOpen ends the sessions left open, except those still running.
	InterruptOpen(running []string) error
	LatestForAgent(taskID string, terminalID string) (domain.AgentSession, error)
	Find(sessionID string) (domain.AgentSession, error)
	// List returns the sessions of a task, newest first.
	List(taskID string) ([]domain.AgentSession, error)
}

// BranchReader tells which branch a worktree has checked out.
type BranchReader interface {
	CurrentBranch(worktreePath string) (string, error)
}

// LayoutStore saves terminal layouts; the layouts repository implements it.
type LayoutStore interface {
	Save(layout domain.TerminalLayout) error
}

// SettingsStore keeps the preferences of the tasks, such as resuming agents
// on launch.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// HookEnvironment gives the variables that let an agent's hooks report to
// Overdrive, naming its task and its agent terminal.
type HookEnvironment interface {
	Environment(taskID string, agentID string) map[string]string
}

// HookInterpreters run a worktree hook with the interpreter chosen for it,
// such as Bash or PowerShell, instead of the default shell.
type HookInterpreters interface {
	// Command writes the hook to a file named after name and returns the
	// command running it, or why the interpreter cannot run it.
	Command(interpreter string, name string, content string) ([]string, error)
}

// IssueBriefs reads a tracker issue, such as a Jira one, written for the
// agent. It fails when the tracker is not connected or the issue is unknown.
type IssueBriefs interface {
	IssueBrief(key string) (string, error)
}
