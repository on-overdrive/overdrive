// Package cli is the command line agents and scripts use to drive the running
// application: projects, tasks and their worktrees, scheduled tasks and
// worktree hooks. The `overdrive` process sends its arguments over the
// loopback interface to the application, which runs the command and answers
// with JSON. It reaches other features only through the interfaces declared
// here, implemented in src/app.
package cli

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Projects lists and registers the projects.
type Projects interface {
	List() ([]domain.Project, error)
	Add(path string) (domain.Project, error)
}

// Agent is an agent a task can run.
type Agent struct {
	Identifier     string `json:"identifier"`
	DisplayName    string `json:"displayName"`
	Installed      bool   `json:"installed"`
	SupportsPrompt bool   `json:"supportsPrompt"`
}

// Agents tells which agents exist.
type Agents interface {
	List() []Agent
	// Default is the agent new tasks start with, empty when the user chose
	// none.
	Default() string
	// Sandboxed reports whether a new session of the agent runs in a sandbox of
	// Overdrive.
	Sandboxed(identifier string) bool
}

// NewTask describes a task to create. StartPointKind is "base", "revision"
// or "existingBranch".
type NewTask struct {
	ProjectID                string
	Title                    string
	ProviderIdentifier       string
	ContextProfileIdentifier string
	StartPointKind           string
	StartPointValue          string
	BranchName               string
	Notes                    string
	Prompt                   string
	WithoutAgent             bool
	// Model and Effort are those of the agent of the task; empty for those of
	// the settings.
	Model  string
	Effort string
	// LeadTaskID is the task whose agent leads the new one; empty for none.
	LeadTaskID string
	// LeadTerminalID is the terminal of that agent.
	LeadTerminalID string
	// AllowedSetup is the only setup script that may run in the worktree, which
	// the user read; nil lets any run.
	AllowedSetup *string
}

// AgentStart describes the agent to run in an existing task.
type AgentStart struct {
	TaskID             string
	ProviderIdentifier string
	Prompt             string
	Resume             bool
	// Model and Effort are those a new agent runs with; empty for those of
	// the settings. A resumed agent keeps those of its conversation.
	Model  string
	Effort string
}

// Tasks drives the tasks and their worktrees.
type Tasks interface {
	List() ([]domain.Task, error)
	Create(request NewTask) (domain.Task, error)
	StartAgent(request AgentStart) error
	// StartsSandboxed reports whether that agent would run in a sandbox of
	// Overdrive.
	StartsSandboxed(request AgentStart) bool
	// SetupScript is what runs in each new worktree of a project: the hooks and
	// the script of its overdrive.yaml; empty for nothing.
	SetupScript(projectID string) (string, error)
	// AgentRunning reports whether the first agent of the task runs.
	AgentRunning(taskID string) bool
	Stop(taskID string) error
	Rename(taskID string, title string) (domain.Task, error)
	// Delete removes a task and its worktree; without force, work that would
	// be lost makes it fail.
	Delete(taskID string, deleteBranch bool, force bool) error
	// WorktreeState tells what the worktree of a task holds that exists
	// nowhere else.
	WorktreeState(taskID string) (WorktreeState, error)
	// RestoreWorktree checks the branch of a task out again where its
	// worktree was.
	RestoreWorktree(taskID string) error
}

// WorktreeState is the work deleting a task would lose.
type WorktreeState struct {
	// Missing tells that the folder of the worktree is gone.
	Missing               bool     `json:"missing"`
	UncommittedFiles      int      `json:"uncommittedFiles"`
	FirstUncommittedFiles []string `json:"firstUncommittedFiles"`
	UnpushedCommits       int      `json:"unpushedCommits"`
	// LostCommits are neither pushed nor in the base branch.
	LostCommits int `json:"lostCommits"`
}

// TaskAgent is an agent of a task: its first one, or one opened in a tab.
type TaskAgent struct {
	TaskID     string `json:"taskId"`
	TaskTitle  string `json:"taskTitle"`
	ProjectID  string `json:"projectId"`
	TerminalID string `json:"terminalId"`
	Agent      string `json:"agent"`
	Running    bool   `json:"running"`
	// Status is the one the interface shows.
	Status domain.TaskStatus `json:"status"`
	// AsksUser tells that the agent asks for a permission or an answer only
	// the user can give.
	AsksUser bool `json:"asksUser,omitempty"`
}

// AgentMessage is a message of the conversation of an agent.
type AgentMessage struct {
	Role string `json:"role"`
	Time string `json:"time"`
	Text string `json:"text,omitempty"`
	// Tools are the gist of the tools the agent used, one per line.
	Tools []string `json:"tools,omitempty"`
}

// Sender is who writes to an agent: the agent of a task, or nobody known.
type Sender struct {
	TaskID  string
	AgentID string
}

// TaskAgents follows and guides the agents of the tasks.
type TaskAgents interface {
	// List returns the agents of a task, the first one first.
	List(task domain.Task) ([]TaskAgent, error)
	// Messages returns the conversation of an agent, the latest last. It
	// returns false for an agent whose conversation cannot be read.
	Messages(agent TaskAgent) ([]AgentMessage, bool, error)
	// Screen returns what the terminal of an agent printed.
	Screen(agent TaskAgent) (string, error)
	// Send types a message into an agent, saying who sends it. It refuses
	// when the agent asks the user for something.
	Send(from Sender, agent TaskAgent, message string, now bool) error
	// Interrupt stops the turn of an agent at work.
	Interrupt(agent TaskAgent) error
	// Stop ends one agent.
	Stop(agent TaskAgent) error
}

// ListedWorktree is a worktree git knows in a repository.
type ListedWorktree struct {
	Path   string `json:"path"`
	Head   string `json:"head"`
	Branch string `json:"branch"`
}

// Branch is a branch a task can start from.
type Branch struct {
	Name   string `json:"name"`
	Remote bool   `json:"remote"`
}

// Worktrees inspects the worktrees and branches of a repository.
type Worktrees interface {
	List(repositoryPath string) ([]ListedWorktree, error)
	Branches(repositoryPath string) ([]Branch, error)
}

// Schedule is a task created later, once, daily or weekly.
type Schedule struct {
	ID                       string `json:"id"`
	ProjectID                string `json:"projectId"`
	Title                    string `json:"title"`
	Prompt                   string `json:"prompt"`
	ProviderIdentifier       string `json:"providerIdentifier"`
	ContextProfileIdentifier string `json:"contextProfileIdentifier"`
	// Recurrence is "once", "daily" or "weekly".
	Recurrence string     `json:"recurrence"`
	At         *time.Time `json:"at,omitempty"`
	TimeOfDay  string     `json:"timeOfDay,omitempty"`
	// Weekdays are the days of a weekly schedule, Sunday being 0.
	Weekdays   []int      `json:"weekdays,omitempty"`
	Enabled    bool       `json:"enabled"`
	NextRunAt  *time.Time `json:"nextRunAt"`
	LastRunAt  *time.Time `json:"lastRunAt"`
	LastTaskID string     `json:"lastTaskId"`
	LastError  string     `json:"lastError"`
}

// Schedules manages the scheduled tasks.
type Schedules interface {
	List() ([]Schedule, error)
	// Save creates the schedule, when it has no identifier, or replaces it.
	Save(schedule Schedule) (Schedule, error)
	SetEnabled(id string, enabled bool) error
	RunNow(id string) error
	Delete(id string) error
}

// WorktreeHooks are the scripts run once a new worktree exists.
type WorktreeHooks struct {
	Global   string            `json:"global"`
	Projects map[string]string `json:"projects"`
	// GlobalInterpreter and ProjectInterpreters name the interpreter of each
	// hook; empty runs it in the default shell.
	GlobalInterpreter   string            `json:"globalInterpreter"`
	ProjectInterpreters map[string]string `json:"projectInterpreters"`
	// RepositoryScripts come from the overdrive.yaml of each project.
	RepositoryScripts map[string]string `json:"repositoryScripts"`
}

// Hooks reads and changes the worktree hooks.
type Hooks interface {
	WorktreeHooks() (WorktreeHooks, error)
	// SetWorktreeHook sets the hook of a project, or of every project when the
	// project identifier is empty; an empty script removes it.
	SetWorktreeHook(projectID string, script string) error
}

// Ports are the parts of the application the commands drive.
type Ports struct {
	Callers     Callers
	Questions   Questions
	Projects    Projects
	Agents      Agents
	Tasks       Tasks
	Worktrees   Worktrees
	Schedules   Schedules
	Hooks       Hooks
	SSH         SSHConnections
	Sandbox     Sandbox
	Bots        Bots
	Application Application
	TaskAgents  TaskAgents
	Reviews     Reviews
	Teams       Teams
	Stages      Stages
	// Activity, optional, learns of the commands run.
	Activity ActivityObserver
}

// Teams lets an agent and those of the tasks it started work together.
type Teams interface {
	// Team returns the lead of a task, its other members and their signals.
	Team(taskID string) (domain.Team, error)
	Raise(taskID string, name string, message string, failed bool) (domain.TeamSignal, error)
	// Wait returns a signal already raised or, without one, has the agent of
	// the task told later. With next, only a signal raised from now on counts.
	Wait(taskID string, agentID string, name string, next bool) (domain.TeamSignalWait, error)
}

// Stages moves the tasks through the workflow of the user.
type Stages interface {
	// Standing tells where a task is.
	Standing(taskID string) (domain.WorkflowStanding, error)
	// Finish ends the work of a stage; next names the one that follows, and
	// may be empty when there is only one. The report is for who works there.
	Finish(taskID string, finished string, next string, report string) (domain.WorkflowStanding, error)
	// Move puts a task in a stage and tells its agent. An agent only follows
	// the links of the workflow.
	Move(taskID string, stage string, report string, byAgent bool) (domain.WorkflowStanding, error)
}

// Reviews reads the pull requests on the connected forges.
type Reviews interface {
	// Board returns the open pull requests the user wrote or is asked to
	// review.
	Board() (any, error)
	// Review returns the pull request and the builds of the branch of a task.
	Review(task domain.Task) (any, error)
}

// ApplicationRun is the project of a task, run in its workspace.
type ApplicationRun struct {
	Command string `json:"command"`
	Running bool   `json:"running"`
	// Configured tells that it became the run command of the project.
	Configured bool `json:"configured,omitempty"`
	// ExitCode is set once it ended.
	ExitCode *int `json:"exitCode,omitempty"`
	// Lines are the latest lines it printed. One by one, they stay readable
	// in the JSON and through tools such as grep.
	Lines []string `json:"lines,omitempty"`
	// Sandboxed tells that it runs in the sandbox of its agent, and Advice what
	// that changes.
	Sandboxed bool   `json:"sandboxed,omitempty"`
	Advice    string `json:"advice,omitempty"`
}

// ApplicationStart is how an agent runs the project of its task.
type ApplicationStart struct {
	Task   domain.Task
	Caller Caller
	// Command is empty for the one of the project; another runs in the
	// directory, and becomes the run command of the project when the user set
	// none, or with Replace.
	Command   string
	Directory string
	Replace   bool
	// Outside asks the user to let it run outside the sandbox of the agent, with
	// the reason.
	Outside bool
	Reason  string
}

// Application runs the project of a task where the user sees it. Nothing
// here waits for the project to end.
type Application interface {
	// Run starts the project in place of its previous run, in the sandbox of the
	// agent when it has one.
	Run(ctx context.Context, start ApplicationStart) (ApplicationRun, error)
	// Logs returns the state of the last run with its latest lines.
	Logs(taskID string, lineCount int) (ApplicationRun, error)
	Stop(taskID string) error
}

// ActivityObserver learns of every command run, such as to keep what each
// bot did.
type ActivityObserver interface {
	Observe(invocation Invocation, result any, failure error)
}

// Bot is a bot an agent can write to.
type Bot struct {
	Name  string `json:"name"`
	Agent string `json:"agent"`
}

// BotConversation is the conversation a message opened with a bot.
type BotConversation struct {
	Bot        string `json:"bot"`
	TerminalID string `json:"terminalId"`
}

// Bots lists the bots and opens conversations with them.
type Bots interface {
	List() ([]Bot, error)
	// IsBot reports whether the task is the folder of a bot.
	IsBot(taskID string) bool
	// ProjectOf returns the project of the folder of a bot, which a schedule
	// targets to wake the bot.
	ProjectOf(name string) (string, error)
	// Send opens a conversation with a bot, starting from the message, sent
	// from the agent of a task, empty outside one.
	Send(fromTaskID string, name string, message string) (BotConversation, error)
	// React makes a bot, the one of the task when name is empty, react to an
	// event with the prompt, or no longer react to it when the prompt is
	// empty. It returns the reactions of the bot.
	React(fromTaskID string, name string, event string, prompt string) (any, error)
	// Tell shows the user a message from the bot of the task, sent from the
	// conversation of the agent.
	Tell(fromTaskID string, agentID string, message string) error
}

// SandboxExit is a command an agent asks to run outside its sandbox.
type SandboxExit struct {
	TaskID     string
	TerminalID string
	Command    string
	// Directory is where the agent runs the command from.
	Directory string
	Reason    string
	// Timeout is zero for the default one.
	Timeout time.Duration
}

// SandboxResult is the outcome of a command run outside the sandbox.
type SandboxResult struct {
	Output    string `json:"output"`
	Errors    string `json:"errors"`
	ExitCode  int    `json:"exitCode"`
	Truncated bool   `json:"truncated"`
	TimedOut  bool   `json:"timedOut"`
}

// Sandbox runs, once the user allowed it, a command outside the sandbox of an
// agent. It waits while the user decides.
type Sandbox interface {
	Run(ctx context.Context, exit SandboxExit) (SandboxResult, error)
}

// SSHConnection is a connection an agent can ask to use.
type SSHConnection struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// SSHCommandResult is the outcome of a command or a copy on a host.
type SSHCommandResult struct {
	Output    string `json:"output"`
	Errors    string `json:"errors"`
	ExitCode  int    `json:"exitCode"`
	Truncated bool   `json:"truncated"`
	TimedOut  bool   `json:"timedOut"`
}

// SSHTunnel is a remote port forwarded to a local one.
type SSHTunnel struct {
	ID         string `json:"id"`
	Connection string `json:"connection"`
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
}

// SSHRequest is what the agent of a task asks of a connection, with why.
type SSHRequest struct {
	TaskID     string
	Connection string
	Reason     string
}

// SSHConnections carries out, once the user allowed them, what the agent of
// a task asks of the SSH connections. Each action waits while the user
// decides.
type SSHConnections interface {
	List() ([]SSHConnection, error)
	Run(ctx context.Context, request SSHRequest, command string, timeout time.Duration) (SSHCommandResult, error)
	// Upload and Download take an absolute local path.
	Upload(ctx context.Context, request SSHRequest, localPath string, remotePath string) (SSHCommandResult, error)
	Download(ctx context.Context, request SSHRequest, remotePath string, localPath string) (SSHCommandResult, error)
	Forward(ctx context.Context, request SSHRequest, remoteHost string, remotePort int) (SSHTunnel, error)
	Tunnels(taskID string) []SSHTunnel
	CloseTunnel(taskID string, tunnelID string) error
}
