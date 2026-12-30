package domain

import "time"

// Names of the events features publish on the event bus. The application
// forwards each of them to the frontend under the same name.
const (
	EventTerminalOutput            = "terminal:output"
	EventTerminalExited            = "terminal:exited"
	EventTerminalProgramChanged    = "terminal:program-changed"
	EventTaskChanged               = "task:changed"
	EventTaskStatusChanged         = "task:status-changed"
	EventAgentStatusChanged        = "agent:status-changed"
	EventAgentsIntroduced          = "agents:introduced"
	EventTaskRemoved               = "task:removed"
	EventWorktreeCreationProgress  = "worktree:creation-progress"
	EventDiffChanged               = "diff:changed"
	EventAgentSessionChanged       = "session:changed"
	EventThemesChanged             = "themes:changed"
	EventNotificationOpened        = "notification:opened"
	EventTerminalFilesDropped      = "terminal:files-dropped"
	EventChatFilesDropped          = "chat:files-dropped"
	EventNotificationSound         = "notification:sound"
	EventUsageChanged              = "usage:changed"
	EventProjectAdded              = "project:added"
	EventProjectChanged            = "project:changed"
	EventProjectRemoving           = "project:removing"
	EventPluginsChanged            = "plugins:changed"
	EventPluginPermissionRequested = "plugins:permission-requested"
	EventPluginPermissionDecided   = "plugins:permission-decided"
	EventPluginSettingsChanged     = "plugins:settings-changed"
	EventScriptFailed              = "script:failed"
	EventPullRequestBoardRead      = "pullrequests:board-read"
	EventPullRequestChanged        = "pullrequests:changed"
	EventSchedulesChanged          = "schedules:changed"
	EventBabysitterChanged         = "babysitter:changed"
	EventSSHAccessRequested        = "ssh:access-requested"
	EventSSHAccessDecided          = "ssh:access-decided"
	EventSSHTunnelsChanged         = "ssh:tunnels-changed"
	EventSandboxExitsChanged       = "sandbox:exits-changed"
	EventStayAwakeChanged          = "stayawake:changed"
	EventBuildFinished             = "build:finished"
	EventSubagentsChanged          = "subagents:changed"
	EventBackgroundShellsChanged   = "background-shells:changed"
	EventProjectRunChanged         = "project-run:changed"
	EventProjectRunAddresses       = "project-run:addresses"
	EventRemoteControlChanged      = "remote-control:changed"
	EventBotActivity               = "bots:activity"
	EventBotMessage                = "bots:message"
	EventNotificationsChanged      = "notifications:changed"
	EventAutomergeChanged          = "automerge:changed"
	EventUsageAlert                = "usage:alert"
	EventWorkflowTaskMoved         = "workflows:task-moved"
	EventWorkflowChecksChanged     = "workflows:checks-changed"
	EventWorkflowHoldChanged       = "workflows:hold-changed"
	EventWorkflowTestsChanged      = "workflows:tests-changed"
	EventBudgetReached             = "usage:budget-reached"
	EventMenuCommandChosen         = "menu:command-chosen"
)

// MenuCommandChosenEvent tells that the user picked a command in the menu bar.
type MenuCommandChosenEvent struct {
	Command string `json:"command"`
}

// TerminalOutputEvent carries a chunk of terminal output encoded in base64,
// since terminal output is not always valid UTF-8. Offset is the position of
// the first byte of the chunk in the whole output of the terminal.
type TerminalOutputEvent struct {
	TerminalID string `json:"terminalId"`
	Data       string `json:"data"`
	Offset     int64  `json:"offset"`
}

// TerminalExitedEvent tells that the process of a terminal ended.
type TerminalExitedEvent struct {
	TerminalID string `json:"terminalId"`
	ExitCode   int    `json:"exitCode"`
}

// TaskStatusChangedEvent tells that the agent of a task changed state.
type TaskStatusChangedEvent struct {
	TaskID   string     `json:"taskId"`
	Title    string     `json:"title"`
	Status   TaskStatus `json:"status"`
	Previous TaskStatus `json:"previous"`
}

// TaskRemovedEvent tells that a task was deleted.
type TaskRemovedEvent struct {
	TaskID string `json:"taskId"`
}

// WorktreeCreationStep is a step of preparing the worktree of a new task.
type WorktreeCreationStep string

// Worktree creation steps, in order.
const (
	WorktreeCreationStepCreatingWorktree   WorktreeCreationStep = "creatingWorktree"
	WorktreeCreationStepCopyingSharedFiles WorktreeCreationStep = "copyingSharedFiles"
	WorktreeCreationStepWritingContext     WorktreeCreationStep = "writingContext"
	WorktreeCreationStepRunningSetup       WorktreeCreationStep = "runningSetup"
	WorktreeCreationStepStartingAgent      WorktreeCreationStep = "startingAgent"
	WorktreeCreationStepReady              WorktreeCreationStep = "ready"
	WorktreeCreationStepFailed             WorktreeCreationStep = "failed"
)

// WorktreeCreationProgressEvent reports the progress of preparing a task.
type WorktreeCreationProgressEvent struct {
	TaskID  string               `json:"taskId"`
	Step    WorktreeCreationStep `json:"step"`
	Message string               `json:"message"`
}

// DiffChangedEvent tells that files changed in the worktree of a task.
type DiffChangedEvent struct {
	TaskID string `json:"taskId"`
}

// AgentSessionChangedEvent tells that a session of a task started, ended or
// was identified.
type AgentSessionChangedEvent struct {
	TaskID string `json:"taskId"`
}

// NotificationOpenedEvent tells that the user clicked a notification: of a
// task, or of a script run in TerminalID.
type NotificationOpenedEvent struct {
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId,omitempty"`
	// PullRequestURL is set when the notification is about a pull request.
	PullRequestURL string `json:"pullRequestUrl,omitempty"`
}

// PullRequestBoardReadEvent tells that the pull request board was read
// again; the frontend then asks for the latest board.
type PullRequestBoardReadEvent struct {
	ReadAt string `json:"readAt"`
}

// PullRequestChangedEvent tells what changed on a pull request of the
// board since the previous reading, as a notification would say it.
type PullRequestChangedEvent struct {
	// Key names the pull request, such as acme/api#12.
	Key   string `json:"key"`
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
}

// ScriptFailedEvent tells that a script ended with an error. TaskID is empty
// for a script run on its own.
type ScriptFailedEvent struct {
	TerminalID string `json:"terminalId"`
	TaskID     string `json:"taskId"`
	ScriptID   string `json:"scriptId"`
	Name       string `json:"name"`
	ExitCode   int    `json:"exitCode"`
}

// SchedulesChangedEvent tells that a scheduled task was saved, deleted or
// run.
type SchedulesChangedEvent struct{}

// BabysitterChangedEvent tells that the babysitting of the pull request of a
// task started, stopped or did something.
type BabysitterChangedEvent struct {
	TaskID string `json:"taskId"`
}

// ThemesChangedEvent tells that the list of themes changed.
type ThemesChangedEvent struct{}

// PluginsChangedEvent tells that plugins were loaded, enabled or disabled.
type PluginsChangedEvent struct{}

// PluginSettingsChangedEvent tells that the user changed the settings of a
// plugin.
type PluginSettingsChangedEvent struct {
	PluginIdentifier string `json:"pluginIdentifier"`
}

// PluginPermissionRequestedEvent tells that the code of a plugin waits for
// the user to allow a call.
type PluginPermissionRequestedEvent struct {
	RequestID string `json:"requestId"`
}

// PluginPermissionDecidedEvent tells that a call of a plugin no longer waits,
// answered, withdrawn or expired.
type PluginPermissionDecidedEvent struct {
	RequestID string `json:"requestId"`
}

// ProjectEvent names the project a project event is about.
type ProjectEvent struct {
	ProjectID string `json:"projectId"`
}

// AgentStatusChangedEvent tells that one agent of a task changed state; the
// task status sums up its agents.
type AgentStatusChangedEvent struct {
	TaskID     string     `json:"taskId"`
	TerminalID string     `json:"terminalId"`
	Status     TaskStatus `json:"status"`
}

// AgentsIntroducedEvent tells that Overdrive told an agent about others at
// work in the same folder.
type AgentsIntroducedEvent struct {
	TaskID string `json:"taskId"`
	// TerminalID is the terminal of the agent that was told.
	TerminalID           string   `json:"terminalId"`
	NeighbourTerminalIDs []string `json:"neighbourTerminalIds"`
}

// TerminalProgramChangedEvent tells that an agent started or ended in the
// foreground of a shell; an empty provider means the shell is back.
type TerminalProgramChangedEvent struct {
	TerminalID         string `json:"terminalId"`
	TaskID             string `json:"taskId"`
	ProviderIdentifier string `json:"providerIdentifier"`
}

// TerminalFilesDroppedEvent tells that the user dropped files on a terminal,
// or on the chat of the agent it runs.
type TerminalFilesDroppedEvent struct {
	TerminalID string   `json:"terminalId"`
	Paths      []string `json:"paths"`
}

// NotificationSoundEvent asks the interface to play a sound of its own along
// with a notification.
type NotificationSoundEvent struct {
	Sound string `json:"sound"`
}

// SSHAccessRequestedEvent tells that the agent of a task asks to use an SSH
// connection and waits for the user to allow or deny it.
type SSHAccessRequestedEvent struct {
	RequestID      string `json:"requestId"`
	TaskID         string `json:"taskId"`
	TaskTitle      string `json:"taskTitle"`
	ConnectionName string `json:"connectionName"`
	// Action is run, upload, download or forward.
	Action string `json:"action"`
	// Detail is the command, the paths or the port the agent asks for.
	Detail string `json:"detail"`
}

// SSHAccessDecidedEvent tells that a request to use an SSH connection was
// answered, withdrawn or timed out.
type SSHAccessDecidedEvent struct {
	RequestID string `json:"requestId"`
}

// SSHTunnelsChangedEvent tells that a port forwarded through SSH opened or
// closed.
type SSHTunnelsChangedEvent struct{}

// SandboxExitsChangedEvent tells that the agent of a task asks to run a
// command outside its sandbox, or no longer does.
type SandboxExitsChangedEvent struct {
	TaskID string `json:"taskId"`
}

// StayAwakeChangedEvent tells that the computer started or stopped staying
// awake, or that its options or countdown to sleep changed.
type StayAwakeChangedEvent struct{}

// BuildFinishedEvent tells that a build of the branch of a task ended: it
// was seen running, then with a result.
type BuildFinishedEvent struct {
	TaskID string `json:"taskId"`
	Branch string `json:"branch"`
	// Provider is the service of the build, such as jenkins, or sonar for a
	// quality gate that changed.
	Provider string `json:"provider"`
	// Name is the name of the build, such as a Jenkins job, GitHub checks or a GitLab pipeline.
	Name string `json:"name"`
	// Status is passing, failing, unstable or aborted.
	Status string `json:"status"`
	URL    string `json:"url"`
}

// SubagentsChangedEvent tells how many subagents the agents of a task run.
type SubagentsChangedEvent struct {
	TaskID string `json:"taskId"`
	Count  int    `json:"count"`
}

// BackgroundShell is a command an agent left running in the background,
// such as a development server or a long build.
type BackgroundShell struct {
	ID string `json:"id"`
	// Command is the description the agent gave the command, or its first line.
	Command string `json:"command"`
}

// BackgroundShellsChangedEvent tells which commands the agent of a terminal
// runs in the background.
type BackgroundShellsChangedEvent struct {
	TaskID     string            `json:"taskId"`
	TerminalID string            `json:"terminalId"`
	Shells     []BackgroundShell `json:"shells"`
}

// RemoteControlChangedEvent tells whether the agent of a terminal can be
// followed and driven from another device.
type RemoteControlChangedEvent struct {
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	// URL is the page of the session on the web; empty while remote control
	// is off.
	URL string `json:"url"`
}

// ProjectRunChangedEvent tells that the project of a workspace started in a
// terminal, or was stopped.
type ProjectRunChangedEvent struct {
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	// Stopped tells that it no longer runs, or was asked to stop.
	Stopped bool `json:"stopped"`
	// Addresses are where it answers, when listing the runs.
	Addresses []string `json:"addresses"`
}

// ProjectRunAddressesEvent tells where the project running in a terminal
// answers, such as http://localhost:4200/; none when it just started.
type ProjectRunAddressesEvent struct {
	TerminalID string   `json:"terminalId"`
	Addresses  []string `json:"addresses"`
}

// BotMessageEvent carries what a bot tells the user, from a conversation.
type BotMessageEvent struct {
	BotID   string `json:"botId"`
	TaskID  string `json:"taskId"`
	Name    string `json:"name"`
	Message string `json:"message"`
}

// BotActivityEvent tells that a bot did something, or that something
// happened to it, which its activity now holds.
type BotActivityEvent struct {
	BotID string `json:"botId"`
}

// NotificationsChangedEvent tells that the notification history changed: an
// entry came, was read or the history was cleared. Unread counts the entries
// still unread.
type NotificationsChangedEvent struct {
	Unread int `json:"unread"`
}

// AutomergeChangedEvent tells that the automatic merge of a task changed.
// Merged is set once, when it merged the pull request, with the title of the
// task and the address of the pull request.
type AutomergeChangedEvent struct {
	TaskID string `json:"taskId"`
	Merged bool   `json:"merged,omitempty"`
	Title  string `json:"title,omitempty"`
	URL    string `json:"url,omitempty"`
}

// UsageConsumer is a conversation that spends much of a plan limit lately.
type UsageConsumer struct {
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	Title      string `json:"title"`
	// Project is the project of its task, or the folder it works in: a title
	// such as "main" names a branch of any of them.
	Project string `json:"project"`
	// Share is its part of the recent spending, from 0 to 1.
	Share float64 `json:"share"`
}

// UsageAlertEvent warns that a plan limit of Claude fills up fast: at its
// pace, the limit is reached before it resets, or the share chosen is.
type UsageAlertEvent struct {
	// Window is fiveHour or sevenDay.
	Window string `json:"window"`
	// Level is "limit" when the limit itself would be reached, "threshold"
	// when only the share chosen would be.
	Level               string          `json:"level"`
	UsedPercentage      float64         `json:"usedPercentage"`
	ProjectedPercentage float64         `json:"projectedPercentage"`
	LimitAt             *time.Time      `json:"limitAt"`
	ResetsAt            time.Time       `json:"resetsAt"`
	Consumers           []UsageConsumer `json:"consumers"`
}

// BudgetReachedEvent tells that an agent spent the budget the user set, in
// dollars at the API prices.
type BudgetReachedEvent struct {
	TaskID     string  `json:"taskId"`
	TerminalID string  `json:"terminalId"`
	Title      string  `json:"title"`
	Project    string  `json:"project"`
	Spent      float64 `json:"spent"`
	Budget     float64 `json:"budget"`
	// Stopped tells that the agent was stopped.
	Stopped bool `json:"stopped"`
}
