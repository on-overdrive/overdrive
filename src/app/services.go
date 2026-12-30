package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/activity"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/agents/codex"
	"github.com/overdrive-app/overdrive/src/features/agents/customcommand"
	"github.com/overdrive-app/overdrive/src/features/agents/kimi"
	"github.com/overdrive-app/overdrive/src/features/agents/opencode"
	"github.com/overdrive-app/overdrive/src/features/agents/pi"
	"github.com/overdrive-app/overdrive/src/features/applicationmenu"
	"github.com/overdrive-app/overdrive/src/features/assistant"
	"github.com/overdrive-app/overdrive/src/features/automerge"
	"github.com/overdrive-app/overdrive/src/features/babysitter"
	"github.com/overdrive-app/overdrive/src/features/bots"
	"github.com/overdrive-app/overdrive/src/features/checks"
	"github.com/overdrive-app/overdrive/src/features/claudeaccounts"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/codereview"
	"github.com/overdrive-app/overdrive/src/features/contexts"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/dictation"
	"github.com/overdrive-app/overdrive/src/features/diffs"
	"github.com/overdrive-app/overdrive/src/features/editors"
	"github.com/overdrive-app/overdrive/src/features/files"
	"github.com/overdrive-app/overdrive/src/features/jira"
	"github.com/overdrive-app/overdrive/src/features/layouts"
	"github.com/overdrive-app/overdrive/src/features/linear"
	"github.com/overdrive-app/overdrive/src/features/mcpservers"
	"github.com/overdrive-app/overdrive/src/features/notifications"
	"github.com/overdrive-app/overdrive/src/features/onboarding"
	"github.com/overdrive-app/overdrive/src/features/plugins"
	"github.com/overdrive-app/overdrive/src/features/ports"
	"github.com/overdrive-app/overdrive/src/features/projectchoice"
	"github.com/overdrive-app/overdrive/src/features/projectruns"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/reviews"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/schedules"
	"github.com/overdrive-app/overdrive/src/features/scripts"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/settings"
	"github.com/overdrive-app/overdrive/src/features/sourcecontrol"
	"github.com/overdrive-app/overdrive/src/features/sshconnections"
	"github.com/overdrive-app/overdrive/src/features/stayawake"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/teams"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/features/themes"
	"github.com/overdrive-app/overdrive/src/features/updates"
	"github.com/overdrive-app/overdrive/src/features/usage"
	"github.com/overdrive-app/overdrive/src/features/websessions"
	"github.com/overdrive-app/overdrive/src/features/windowchrome"
	"github.com/overdrive-app/overdrive/src/features/workflows"
	"github.com/overdrive-app/overdrive/src/features/worktrees"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/secrets"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
)

// services holds the feature services exposed to the frontend and the
// internal components they share. Dependencies are wired here so features
// never construct each other.
type services struct {
	// shutdownOnce runs the shutdown once: Wails calls it on quit, and Run
	// defers it for the paths that return.
	// restartingForUpdate keeps the terminals running through the shutdown.
	restartingForUpdate atomic.Bool
	shutdownOnce        sync.Once
	webSessions         *websessions.Service
	paths               applicationpaths.Paths
	database            *sql.DB
	bus                 *eventbus.Bus

	terminalManager  *terminals.Manager
	hookListener     *notifications.HookListener
	activityDetector *notifications.ActivityDetector
	openRequests     *notifications.OpenRequestTracker
	sessions         *sessions.Repository
	usageTracker     *usage.Tracker
	taskRepository   *tasks.Repository
	notifier         *notifications.Notifier
	orchestrator     *tasks.Orchestrator
	agentRegistry    *agents.Registry
	profiles         *contexts.ProfileRepository
	changeWatcher    *diffs.ChangeWatcher
	commandServer    *cli.Server
	sshBroker        *sshconnections.Broker
	sandboxBroker    *sandboxexits.Broker
	sshTunnels       *sshconnections.Tunnels
	teams            *teams.Coordinator

	Terminals *terminals.Service
	Projects  *projects.Service
	// ClaudeAccounts are the Claude accounts Claude Code signs in with.
	ClaudeAccounts  *claudeaccounts.Service
	Worktrees       *worktrees.Service
	Agents          *agents.Service
	Tasks           *tasks.Service
	Sessions        *sessions.Service
	Contexts        *contexts.Service
	Layouts         *layouts.Service
	Notifications   *notifications.Service
	Diffs           *diffs.Service
	SourceControl   *sourcecontrol.Service
	Themes          *themes.Service
	Plugins         *plugins.Service
	WindowChrome    *windowchrome.Service
	ApplicationMenu *applicationmenu.Service
	Usage           *usage.Service
	Activity        *activity.Service
	Jira            *jira.Service
	Conversations   *conversations.Service
	Dictation       *dictation.Service
	Linear          *linear.Service
	Scripts         *scripts.Service
	ProjectRuns     *projectruns.Service
	Checks          *checks.Service
	Reviews         *reviews.Service
	Editors         *editors.Service
	Files           *files.Service
	Ports           *ports.Service
	Updates         *updates.Service
	Schedules       *schedules.Service
	Workflows       *workflows.Service
	Blueprints      *workflows.BlueprintService
	WorkflowHelp    *workflows.AssistantService
	WorkflowTests   *workflows.TestService
	ProjectChoice   *projectchoice.Service
	Babysitter      *babysitter.Service
	Automerge       *automerge.Service
	Assistant       *assistant.Service
	CodeReview      *codereview.Service
	SSH             *sshconnections.Service
	SandboxExits    *sandboxexits.Service
	StayAwake       *stayawake.Service
	Onboarding      *onboarding.Service
	Bots            *bots.Service
	// MCPServers is the library of MCP servers the bots get.
	MCPServers *mcpservers.Service

	// mainWindow is set once the main window exists.
	mainWindow *application.WebviewWindow
}

func newServices() (*services, error) {
	paths, err := applicationpaths.Resolve()
	if err != nil {
		return nil, err
	}
	// Agents installed through version managers are only on the PATH of the
	// user's login shell.
	executablelookup.LoadLoginShellPath(context.Background())
	exposeCommandLine(hookExecutable())
	// Only the application itself can be started as a host, not a test binary.
	return newServicesAt(paths, terminalhost.NewSpawner(hookExecutable(), paths.TerminalHostDirectory(), terminalHostCommand))
}

// newServicesAt wires the services over the files under paths, running the
// terminals with the spawner.
func newServicesAt(paths applicationpaths.Paths, spawner terminalhost.Spawner) (*services, error) {
	connection, err := database.Open(paths.DatabaseFile())
	if err != nil {
		return nil, fmt.Errorf("opening the database: %w", err)
	}

	bus := eventbus.New()
	terminalManager := terminals.NewManager(bus, spawner)

	projectRepository := projects.NewRepository(connection)
	gitWorktrees := worktrees.NewManager()
	sessionRepository := sessions.NewRepository(connection)
	sandboxed := sandboxedRepositories{folders: sessionRepository}
	gitcommand.Protect(gitProtection(paths, sandboxed))
	layoutRepository := layouts.NewRepository(connection)
	profileRepository := contexts.NewProfileRepository(paths.ProfilesDirectory())
	taskContextRepository := contexts.NewTaskContextRepository(connection)
	settingsRepository := settings.NewRepository(connection)
	claudeAccounts := claudeaccounts.NewService(settingsRepository, claudecode.ConfigurationDirectory())
	claudeAccounts.UseLoginTerminals(updateTerminals{manager: terminalManager})
	claudeProvider := claudecode.New()
	claudeProvider.UseAccounts(claudeAccounts.Directories)
	defaultClaudeDirectory := func() string { return claudeAccounts.Directory(claudeAccounts.Default()) }
	claudeProvider.UseDefaultAccount(defaultClaudeDirectory)
	claudeProvider.UseGitCopiesFolder(paths.SandboxProgramsDirectory())
	agentRegistry := agents.NewRegistry(claudeProvider, codex.New(), opencode.New(), pi.New(), kimi.New())
	agentsService := agents.NewService(agentRegistry, settingsRepository, newCustomProvider)
	agentsService.UseUpdateTerminals(updateTerminals{manager: terminalManager})
	agentsService.UseClaudeAccount(defaultClaudeDirectory)

	usageTracker := usage.NewTracker(bus, settingsRepository, claudecode.ProjectsDirectory())
	// The meters show the plan limits of the default Claude account.
	usageTracker.UseAccounts(func(taskID string, agentID string) bool {
		session, err := sessionRepository.LatestForAgent(taskID, agentID)
		return err == nil && !claudeAccounts.IsDefault(session.Account)
	})

	hookListener, err := notifications.NewHookListener(nil)
	if err != nil {
		return nil, err
	}
	hookListener.SetSpoolDirectory(paths.HookSpoolDirectory())
	activityDetector := notifications.NewActivityDetector(nil)
	notifier := notifications.NewNotifier(settingsRepository, bus, notifications.NewHistory(connection))
	notifier.SetSoundsDirectory(paths.SoundsDirectory())
	subagentTracker := notifications.NewSubagentTracker(bus)
	hookListener.SetSubagentTracker(subagentTracker)
	openRequests := notifications.NewOpenRequestTracker()
	hookListener.SetOpenRequestTracker(openRequests)

	secretStore := secrets.NewStore(paths.Root)
	jiraService := jira.NewService(settingsRepository, secretStore)
	linearService := linear.NewService(settingsRepository, secretStore, linear.DefaultEndpoint)
	sshRepository := sshconnections.NewRepository(connection)
	taskRepository := tasks.NewRepository(connection)
	workflowRepository := workflows.NewRepository(connection)
	// The agents of a bot start as its settings say: the extras join the bots
	// and the library once both exist.
	mcpLibrary := mcpservers.NewService(settingsRepository, claudeCodeFiles{accounts: claudeAccounts})
	botExtras := &botAgentExtras{servers: mcpLibrary}
	orchestrator := tasks.NewOrchestrator(tasks.Dependencies{
		Extras:     botExtras,
		Repository: taskRepository,
		Projects:   projectSource{repository: projectRepository},
		Worktrees:  worktreeManager{manager: gitWorktrees},
		Contexts:   contextSource{profiles: profileRepository, taskContexts: taskContextRepository},
		Agents: agentLauncher{
			registry:         agentRegistry,
			options:          agentsService,
			mcpServers:       withoutStages(overdriveMCPServers(hookExecutable()), settingsRepository),
			accountDirectory: claudeAccounts.Directory,
		},
		Accounts:       claudeAccounts,
		Terminals:      terminalRunner{manager: terminalManager},
		Sessions:       sessionRepository,
		Layouts:        layoutRepository,
		Hooks:          hookListener,
		Interpreters:   hookInterpreters{runtimeDirectory: paths.RuntimeDirectory()},
		Settings:       settingsRepository,
		Branches:       branchReader{},
		Issues:         trackerIssues{jira: jiraService, linear: linearService},
		SSHConnections: sshConnectionNames{repository: sshRepository},
		Workflows:      workflowStandings{repository: workflowRepository, settings: settingsRepository},
		Factory:        workflowEntrances{repository: workflowRepository, publisher: bus},
		OverdriveTools: overdriveTools{settings: settingsRepository},
		Conversations: agentConversations{
			launcher:         agentLauncher{registry: agentRegistry},
			claudeProjects:   claudecode.ProjectsDirectory(),
			openCodeDatabase: openCodeDatabasePath(),
			usage:            usageTracker,
		},
		Publisher:      bus,
		HookExecutable: hookExecutable(),
	})
	hookListener.SetSink(orchestrator)
	bus.Subscribe(domain.EventProjectAdded, func(event eventbus.Event) {
		if project, ok := event.Payload.(domain.ProjectEvent); ok {
			_ = orchestrator.EnsureMainWorkspace(project.ProjectID)
		}
	})
	bus.Subscribe(domain.EventTerminalProgramChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.TerminalProgramChangedEvent); ok && change.TaskID != "" {
			orchestrator.SetDetectedAgent(change.TaskID, change.TerminalID, change.ProviderIdentifier)
		}
	})
	bus.Subscribe(domain.EventProjectRemoving, func(event eventbus.Event) {
		if project, ok := event.Payload.(domain.ProjectEvent); ok {
			orchestrator.CloseProjectTerminals(project.ProjectID)
		}
	})
	hookListener.SetUsageSink(usageTracker)
	workGate := automaticWorkGate{savings: orchestrator, usage: usageTracker}
	activityDetector.SetSink(orchestrator)
	terminalManager.AddObserver(orchestrator)
	terminalManager.AddObserver(activityDetector)
	terminalManager.AddObserver(openRequests)
	scriptService := scripts.NewService(
		scripts.NewRepository(paths.ScriptsFile()),
		scriptTerminals{manager: terminalManager},
		scriptFailures{publisher: bus},
		paths.RuntimeDirectory(),
	)
	terminalManager.AddObserver(scriptService)
	notifier.Subscribe(bus)
	subagentTracker.Subscribe(bus)
	changeWatcher := diffs.NewChangeWatcher(bus)
	diffService := diffs.NewService(changeWatcher)

	themeRegistry := themes.NewRegistry(paths.ThemesDirectory(), bus)
	projectService := projects.NewService(projectRepository, bus)
	taskService := tasks.NewService(orchestrator, taskRepository)
	webSessions := websessions.NewService(paths.WebSessionsDirectory())
	pluginService := plugins.NewService(paths.PluginsDirectory(), plugins.Sinks{
		Themes:   themeRegistry,
		Agents:   pluginAgents{registry: agentRegistry},
		Profiles: profileRepository,
	}, settingsRepository, bus, plugins.Workspace{
		Projects: projectService,
		Tasks:    pluginTasks{orchestrator: orchestrator, service: taskService},
		Sessions: pluginSessions{service: webSessions},
		Issues:   pluginIssues{jira: jiraService},
	})

	sshPasswords := sshconnections.NewPasswords(secretStore, hookExecutable(), filepath.Join(paths.Root, "ssh-passwords"))
	sshGatekeeper := sshconnections.NewGatekeeper(sshRepository, bus)
	sshTunnels := sshconnections.NewTunnels(bus)
	sandboxGrants := sandboxexits.NewRepository(connection)
	sandboxGatekeeper := sandboxexits.NewGatekeeper(sandboxGrants, sandboxAgents{orchestrator: orchestrator}, bus)
	terminalManager.AddObserver(sandboxGatekeeper)
	bus.Subscribe(domain.EventTaskRemoved, func(event eventbus.Event) {
		if removed, ok := event.Payload.(domain.TaskRemovedEvent); ok {
			sshTunnels.CloseTask(removed.TaskID)
		}
	})

	// The bots remove the schedules they made, and the schedules wake the
	// bots: the schedules join the bots once both exist.
	botScheduleDeleter := &botSchedules{}
	botService := bots.NewService(
		paths.BotsDirectory(),
		botProjects{projects: projectService},
		botWorkspaces{orchestrator: orchestrator, repository: taskRepository, terminals: terminalManager},
		sessionRepository,
		botFolderTrust{accountDirectories: claudeAccounts.Directories},
		botScheduleDeleter,
		settingsRepository,
		botFirstPrompts{launcher: agentLauncher{registry: agentRegistry}},
		botTokens{projectsDirectory: claudecode.ProjectsDirectory()},
		bus,
	)
	botExtras.bots = botService
	bots.UseTranscripts(botService, botFirstPrompts{launcher: agentLauncher{registry: agentRegistry}})
	// A bot working on its own, in the background, stays silent.
	bus.Subscribe(domain.EventAgentStatusChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.AgentStatusChangedEvent); ok {
			bots.ObserveAgentStatus(botService, change)
		}
	})
	notifier.SetSilence(func(taskID string) bool { return bots.Silent(botService, taskID) })

	schedulesService := schedules.NewService(
		schedules.NewRepository(connection),
		scheduledTaskStarter{orchestrator: orchestrator, bots: botService},
		scheduledAgents{registry: agentRegistry},
		workGate,
		bus,
	)
	botScheduleDeleter.service = schedulesService

	featureServices := &services{
		paths:            paths,
		database:         connection,
		bus:              bus,
		terminalManager:  terminalManager,
		hookListener:     hookListener,
		activityDetector: activityDetector,
		openRequests:     openRequests,
		sessions:         sessionRepository,
		usageTracker:     usageTracker,
		taskRepository:   taskRepository,
		notifier:         notifier,
		orchestrator:     orchestrator,
		agentRegistry:    agentRegistry,
		profiles:         profileRepository,
		changeWatcher:    changeWatcher,
		sshBroker:        sshconnections.NewBroker(sshRepository, sshGatekeeper, sshTunnels, sshTasks{repository: taskRepository}, sshPasswords),
		sshTunnels:       sshTunnels,
		sandboxBroker:    sandboxexits.NewBroker(sandboxGatekeeper, sandboxTasks{repository: taskRepository}),
		webSessions:      webSessions,

		Terminals:      terminals.NewService(terminalManager),
		Projects:       projectService,
		Worktrees:      worktrees.NewService(gitWorktrees),
		Agents:         agentsService,
		ClaudeAccounts: claudeAccounts,
		Tasks:          taskService,
		Sessions:       sessions.NewService(sessionRepository, sessionTranscripts{registry: agentRegistry, summaries: &conversations.Summaries{}}),
		Bots:           botService,
		MCPServers:     mcpLibrary,
		Dictation:      dictation.NewService(paths.DictationModelsDirectory(), bus),
		Conversations: conversations.NewService(
			conversationSessions{repository: sessionRepository, running: orchestrator},
			agentLauncher{registry: agentRegistry},
			conversationTerminals{terminalManager},
			conversationWorktrees{repository: taskRepository},
			bus,
		),
		Contexts:      contexts.NewService(profileRepository, taskContextRepository),
		Layouts:       layouts.NewService(layoutRepository, layoutTerminals{manager: terminalManager}),
		Notifications: notifications.NewService(notifier, subagentTracker),
		Diffs:         diffService,
		SourceControl: sourcecontrol.NewService(settingsRepository),
		Themes:        themes.NewService(themeRegistry),
		Plugins:       pluginService,
		Usage:         usage.NewService(usageTracker, claudeSessions{repository: sessionRepository}),
		Jira:          jiraService,
		Linear:        linearService,
		Scripts:       scriptService,
		Checks:        checks.NewService(settingsRepository),
		ProjectRuns: projectruns.NewService(
			settingsRepository,
			runProjects{assistantProjects{repository: projectRepository}, sessionRepository},
			runInterpreters{runtimeDirectory: paths.RuntimeDirectory()},
			runTerminals{manager: terminalManager},
			runPublisher{scriptFailures{publisher: bus}},
		),
		Editors: editors.NewService(),
		Files:   files.NewService(conversationWorktrees{repository: taskRepository}),
		Ports:   ports.NewService(),
		Updates: updates.NewService(settingsRepository),
		Assistant: assistant.NewService(
			assistantAgents{registry: agentRegistry, options: agentsService},
			assistantProjects{repository: projectRepository},
			assistantTerminals{manager: terminalManager},
		),
		ProjectChoice: projectchoice.NewService(
			assistantAgents{registry: agentRegistry, options: agentsService},
			choosableProjects{projects: projectRepository, tasks: taskRepository},
		),
		CodeReview: codereview.NewService(
			assistantAgents{registry: agentRegistry, options: agentsService, work: domain.AgentWorkTriage},
			diffService,
		),
		Schedules:    schedulesService,
		SandboxExits: sandboxexits.NewService(sandboxGatekeeper, sandboxGrants, sshProjects{repository: projectRepository}),
		SSH: sshconnections.NewService(sshRepository, sshGatekeeper, sshTunnels,
			sshTasks{repository: taskRepository}, sshProjects{repository: projectRepository},
			sshTerminals{manager: terminalManager}, sshPasswords),
		Reviews:   reviews.NewService(settingsRepository, secrets.NewStore(paths.Root), projectIdentifiers{repository: projectRepository}, bus),
		StayAwake: stayawake.NewService(systemPower{}, workingAgents{orchestrator: orchestrator}, settingsRepository, bus),
	}
	featureServices.Onboarding = onboarding.NewService(
		onboardingProjects{projects: featureServices.Projects, repository: projectRepository, tasks: taskRepository},
		onboardingSessions{repository: sessionRepository},
		settingsRepository,
		onboardingPlaces(),
		sessionSources()...,
	)
	featureServices.Workflows = workflows.NewService(workflowRepository, workflowAgents{
		agents: teamAgents{tasks: taskRepository, agents: taskAgentsOf(featureServices), gate: workGate},
		tasks:  featureServices.Tasks,
	}, settingsRepository, bus)
	if err := workflows.UseChecks(featureServices.Workflows, workflowChecks{
		service: featureServices.Checks, tasks: taskRepository, projects: projectRepository,
		forge: reviewsForge{reviews: featureServices.Reviews},
		sandbox: checksSandbox{
			sessions: conversationSessions{repository: sessionRepository, running: orchestrator}, grants: sandboxGrants, paths: paths,
		},
	}); err != nil {
		slog.Error("reading the checks of the tasks", "error", err)
	}
	featureServices.WorkflowTests = workflows.NewTestService(workflowRepository, workflowTesters{
		agents: assistantAgents{registry: agentRegistry, options: agentsService}, tasks: taskRepository, sessions: sessionRepository,
		prompts: botFirstPrompts{launcher: agentLauncher{registry: agentRegistry}}, gate: workGate,
		bases: workflowChecks{tasks: taskRepository, projects: projectRepository, forge: reviewsForge{reviews: featureServices.Reviews}},
	}, bus, paths.TestScreenshotsDirectory())
	if err := workflows.UseTests(featureServices.Workflows, featureServices.WorkflowTests); err != nil {
		slog.Error("reading the cases to test of the tasks", "error", err)
	}
	bus.Subscribe(domain.EventTaskRemoved, func(event eventbus.Event) {
		if removed, ok := event.Payload.(domain.TaskRemovedEvent); ok {
			workflows.ForgetTests(featureServices.WorkflowTests, removed.TaskID)
		}
	})
	tasks.UseWorktreeChecks(featureServices.Tasks, worktreeChecks{service: featureServices.Workflows})
	featureServices.Blueprints = workflows.NewBlueprintService(workflowRepository, settingsRepository, paths.BlueprintsDirectory())
	featureServices.WorkflowHelp = workflows.NewAssistantService(workflowRepository, workflowAssistants{
		assistantAgents: assistantAgents{registry: agentRegistry, options: agentsService},
	})
	bus.Subscribe(domain.EventAgentStatusChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.AgentStatusChangedEvent); ok {
			// Restarting an agent takes time, and reports statuses itself.
			go workflows.ObserveAgentStatus(featureServices.Workflows, change)
		}
	})
	reviews.UsePullRequestObserver(featureServices.Reviews, workflowPullRequests{service: featureServices.Workflows})
	featureServices.Activity = activity.NewService(
		activity.NewRepository(connection),
		projectIdentifiers{repository: projectRepository},
		activitySessions{usage: usageTracker, repository: sessionRepository},
		activityForges{reviews: featureServices.Reviews},
	)
	featureServices.Automerge = automerge.NewService(
		mergedTasks{repository: taskRepository},
		mergingForge{reviews: featureServices.Reviews},
		settingsRepository,
		bus,
	)
	featureServices.Babysitter = babysitter.NewService(
		babysatTasks{repository: taskRepository},
		babysatForge{reviews: featureServices.Reviews},
		babysatAgents{orchestrator: orchestrator, tasks: taskRepository, gate: workGate},
		settingsRepository,
		bus,
	)
	featureServices.teams = teams.NewCoordinator(
		teams.NewRepository(connection),
		teamTasks{Repository: taskRepository, projects: projectRepository},
		teamAgents{tasks: taskRepository, agents: taskAgentsOf(featureServices), gate: workGate},
		bus,
	)
	bus.Subscribe(domain.EventAgentStatusChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.AgentStatusChangedEvent); ok {
			featureServices.teams.ObserveAgentStatus(change)
		}
	})
	terminalManager.AddObserver(featureServices.ProjectRuns)
	// Questions and permission requests wait for an answer in the chat.
	hookListener.SetRequestDesk(featureServices.Conversations.Requests())
	conversations.UseRunningAgents(featureServices.Conversations, orchestrator)
	conversations.UseRunningCommands(featureServices.Conversations, agentLauncher{registry: agentRegistry})
	conversations.UseSubagentTokens(featureServices.Conversations, subagentTokens{counter: usage.NewTranscriptCounter()})
	updates.OnRestart(featureServices.Updates, featureServices.restartingForUpdate.Store)
	updates.UseSessionSurvival(featureServices.Updates, terminalManager.SurvivesRestart)
	featureServices.WindowChrome = windowchrome.NewService(featureServices.nativeWindow)
	featureServices.ApplicationMenu = applicationmenu.NewService(&applicationmenu.SystemMenuBar{}, bus)
	featureServices.commandServer = cli.NewServer(commandLinePorts(featureServices), paths.CommandLineConnectionFile())
	// New usage from Claude Code may put a plan limit at risk.
	usageService := featureServices.Usage
	usage.UseTaskTitles(usageService, taskTitles{repository: taskRepository, projects: projectRepository})
	usageLedger := usage.NewLedger(connection)
	usage.UseLedger(usageService, usageLedger)
	reviews.UseMergeRecorder(featureServices.Reviews, mergeRecorder{ledger: usageLedger})
	bus.Subscribe(domain.EventUsageChanged, func(eventbus.Event) { usage.NudgeAlerts(usageService) })
	return featureServices, nil
}

// start launches the background components once the application runs.
func (featureServices *services) start(ctx context.Context) error {
	featureServices.Plugins.Reload()
	if err := featureServices.recoverAgents(); err != nil {
		return err
	}
	featureServices.activityDetector.Start()
	featureServices.terminalManager.StartProgramWatch(featureServices.agentRegistry)
	// Notifications are optional: a failure leaves the rest working.
	_ = featureServices.notifier.Start(ctx)
	if runtime.GOOS == badgeSystem {
		go notifications.WatchBadge(ctx, featureServices.notifier, featureServices.bus, featureServices.orchestrator, dockBadge{dock: dock.New()})
	}
	// The command line is optional: a failure leaves the rest working.
	if err := featureServices.commandServer.Start(); err != nil {
		slog.Error("starting the command line server", "error", err)
	}
	// The context ends when the application quits.
	go featureServices.orchestrator.WatchBranches(ctx)
	go featureServices.orchestrator.WatchSilentAgents(ctx)
	go bots.WatchWake(ctx, featureServices.Bots)
	// The bots react once the rest is up, their agents included.
	go bots.React(featureServices.Bots, bots.EventOverdriveStarted, "")
	go conversations.WatchBackgroundShells(ctx, featureServices.Conversations, featureServices.orchestrator)
	go conversations.WatchRemoteControl(ctx, featureServices.Conversations, featureServices.orchestrator, agentLauncher{registry: featureServices.agentRegistry})
	go reviews.WatchBoard(ctx, featureServices.Reviews)
	// After the plugins, whose agents a schedule may use.
	go schedules.Watch(ctx, featureServices.Schedules)
	go babysitter.Run(ctx, featureServices.Babysitter)
	go featureServices.teams.Run(ctx)
	go workflows.WatchHolds(ctx, featureServices.Workflows)
	go automerge.Run(ctx, featureServices.Automerge)
	go stayawake.Watch(ctx, featureServices.StayAwake)
	go usage.WatchTokenHistory(ctx, featureServices.usageTracker)
	go usage.WatchAlerts(ctx, featureServices.Usage)
	go usage.WatchBudgets(ctx, featureServices.Usage, budgetedAgents{
		orchestrator: featureServices.orchestrator,
		repository:   featureServices.taskRepository,
		terminals:    featureServices.terminalManager,
		bots:         featureServices.Bots,
	})
	go activity.Watch(ctx, featureServices.Activity)
	return nil
}

// recoverAgents restores the agents: those left running by a restart into an
// update are followed again, the others are marked ended or resumed. It comes
// after the plugins, whose agents may be among them.
func (featureServices *services) recoverAgents() error {
	left, restarted := featureServices.readHandover()
	featureServices.hookListener.TakeOver(left.Hooks)
	if err := featureServices.hookListener.Start(); err != nil {
		return err
	}
	follow := func() {}
	if restarted {
		follow = featureServices.takeOver(left)
	}
	if err := featureServices.orchestrator.RecoverAfterRestart(); err != nil {
		return err
	}
	follow()
	if restarted {
		featureServices.hookListener.ReplaySpool()
	} else {
		featureServices.hookListener.DiscardSpool()
	}
	featureServices.orchestrator.ResumeRememberedAgents()
	return nil
}

// shutdown stops the running processes and closes the database; restarting
// into an update leaves those of the terminal host running. Running agents
// are noted first, for the automatic resume. It runs once.
func (featureServices *services) shutdown() {
	featureServices.shutdownOnce.Do(featureServices.stop)
}

func (featureServices *services) stop() {
	stayawake.Shutdown(featureServices.StayAwake)
	featureServices.commandServer.Stop()
	// Before the agents are noted and the terminals stopped: it may start some.
	featureServices.orchestrator.StopPreparing()
	_ = featureServices.orchestrator.RememberRunningAgents()
	if featureServices.restartingForUpdate.Load() {
		featureServices.leaveRunning()
	} else {
		featureServices.orchestrator.InterruptRunningSessions()
	}
	// Before the terminals: the agents they stop raise no notification.
	featureServices.notifier.Stop()
	// Stops the terminals not left running.
	featureServices.terminalManager.Shutdown()
	featureServices.sshTunnels.CloseAll()
	workflows.StopChecks(featureServices.Workflows)
	workflows.StopTests(featureServices.Workflows)
	featureServices.webSessions.Shutdown()
	featureServices.changeWatcher.Stop()
	featureServices.activityDetector.Stop()
	featureServices.hookListener.Stop()
	_ = featureServices.database.Close()
}

// nativeWindow returns the platform window once the application runs.
func (featureServices *services) nativeWindow() unsafe.Pointer {
	if featureServices.mainWindow == nil {
		return nil
	}
	return featureServices.mainWindow.NativeWindow()
}

// hookExecutable is the binary agents call from their hooks: this one.
func hookExecutable() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	return executable
}

func newCustomProvider(definition domain.CustomAgentDefinition) agents.Provider {
	return customcommand.New(definition)
}

// pluginAgents registers the custom agents plugins contribute.
type pluginAgents struct {
	registry *agents.Registry
}

func (sink pluginAgents) SetPluginAgents(source string, definitions []domain.CustomAgentDefinition) {
	sink.registry.SetSourceAgents(source, definitions, newCustomProvider)
}
