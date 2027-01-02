package tasks

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type fakeProjects struct {
	project       domain.Project
	configuration domain.ProjectConfiguration
}

func (fake fakeProjects) Find(string) (domain.Project, error) { return fake.project, nil }
func (fake fakeProjects) List() ([]domain.Project, error) {
	return []domain.Project{fake.project}, nil
}
func (fake fakeProjects) LoadConfiguration(string) (domain.ProjectConfiguration, error) {
	return fake.configuration, nil
}

type fakeWorktrees struct {
	removalFailure error
	directory      string
	excluded       []string
	created        []WorktreeSpecification
	removed        []WorktreeRemoval
	missing        bool
	restored       []WorktreeRestoration
	// checkedOut maps branches to the worktree holding them.
	checkedOut map[string]string
	// failure fails the creation of worktrees when set.
	failure error
	// creating, when set, tells that a creation began, which ends once it is
	// received from again.
	creating chan struct{}
}

func (fake *fakeWorktrees) Create(_ context.Context, specification WorktreeSpecification) (PreparedWorktree, error) {
	fake.created = append(fake.created, specification)
	if fake.creating != nil {
		fake.creating <- struct{}{}
		fake.creating <- struct{}{}
	}
	if fake.failure != nil {
		return PreparedWorktree{}, fake.failure
	}
	return PreparedWorktree{Path: filepath.Join(fake.directory, "task"), Branch: "task-branch", StartPoint: specification.BaseBranch}, nil
}
func (fake *fakeWorktrees) Remove(_ context.Context, removal WorktreeRemoval) error {
	fake.removed = append(fake.removed, removal)
	return fake.removalFailure
}
func (fake *fakeWorktrees) RemovalRisks(_ context.Context, _ WorktreeRemoval) RemovalRisks {
	return RemovalRisks{FirstUncommittedFiles: []string{}}
}
func (fake *fakeWorktrees) Missing(string) bool {
	return fake.missing
}
func (fake *fakeWorktrees) Restore(_ context.Context, restoration WorktreeRestoration) error {
	fake.restored = append(fake.restored, restoration)
	fake.missing = false
	return nil
}
func (fake *fakeWorktrees) CheckedOutAt(_ context.Context, _ string, branch string) (string, error) {
	return fake.checkedOut[branch], nil
}
func (fake *fakeWorktrees) ExcludeFromGit(_ context.Context, _ string, pattern string) error {
	fake.excluded = append(fake.excluded, pattern)
	return nil
}

type fakeContexts struct {
	saved    []domain.TaskContext
	handoffs []HandoffRendering
	// handoffFolders are the worktrees the handoffs were written in.
	handoffFolders []string
}

func (fake *fakeContexts) Profile(string) (*domain.ContextProfile, error) { return nil, nil }
func (fake *fakeContexts) TaskContext(taskID string) (domain.TaskContext, error) {
	return domain.TaskContext{TaskID: taskID}, nil
}
func (fake *fakeContexts) SaveTaskContext(taskContext domain.TaskContext) error {
	fake.saved = append(fake.saved, taskContext)
	return nil
}
func (fake *fakeContexts) WriteContext(string, ContextRendering) (string, error) {
	return "/context.md", nil
}
func (fake *fakeContexts) WriteHandoff(worktreePath string, rendering HandoffRendering) (string, error) {
	fake.handoffs = append(fake.handoffs, rendering)
	fake.handoffFolders = append(fake.handoffFolders, worktreePath)
	return "/handoff.md", nil
}
func (fake *fakeContexts) ContextDirectory() string { return ".overdrive" }

type fakeAgents struct{}

// The options of the fake agents leave the sandbox off, in the default mode.
func (fakeAgents) Launch(_ string, specification AgentSpecification) (AgentCommand, error) {
	return AgentCommand{Arguments: []string{"agent"}, SessionIdentifier: "session-1", Environment: accountEnvironment(specification), Sandboxed: specification.Sandbox == domain.SandboxChoiceOn, Mode: cmp.Or(specification.Mode, "default")}, nil
}
func (fakeAgents) Resume(_ string, specification AgentSpecification, identifier string) (AgentCommand, error) {
	return AgentCommand{Arguments: []string{"agent", "--resume", identifier}, SessionIdentifier: identifier, Environment: accountEnvironment(specification), Sandboxed: specification.Sandbox == domain.SandboxChoiceOn, Mode: cmp.Or(specification.Mode, "default")}, nil
}

// accountEnvironment shows the Claude account an agent runs with.
func accountEnvironment(specification AgentSpecification) map[string]string {
	if specification.Account == "" {
		return nil
	}
	return map[string]string{"ACCOUNT": specification.Account}
}
func (fakeAgents) DiscoverSession(context.Context, string, string, time.Time) (string, error) {
	return "", nil
}
func (fakeAgents) SupportsHooks(string) bool  { return true }
func (fakeAgents) SupportsResume(string) bool { return true }
func (fakeAgents) SupportsPrompt(identifier string) bool {
	return identifier != "silent"
}
func (fakeAgents) Transcript(string, string) string { return "" }
func (fakeAgents) ReportedMode(_ string, reported string) string {
	if reported == "unknown" {
		return ""
	}
	return reported
}

type fakeTerminals struct {
	mutex   sync.Mutex
	started []TerminalStart
	running map[string]bool
	written map[string]string
	// endless keeps the terminals from ending.
	endless bool
}

func (fake *fakeTerminals) Start(start TerminalStart) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.started = append(fake.started, start)
	fake.running[start.TerminalID] = true
	return nil
}
func (fake *fakeTerminals) Close(terminalID string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	delete(fake.running, terminalID)
	return nil
}
func (fake *fakeTerminals) CloseTask(string) {}
func (fake *fakeTerminals) Write(terminalID string, data string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if fake.written == nil {
		fake.written = map[string]string{}
	}
	fake.written[terminalID] += data
	return nil
}
func (fake *fakeTerminals) IsRunning(terminalID string) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.running[terminalID]
}
func (fake *fakeTerminals) Exited(string) (<-chan struct{}, error) {
	exited := make(chan struct{})
	if !fake.endless {
		close(exited)
	}
	return exited, nil
}
func (fake *fakeTerminals) startedTerminals() []TerminalStart {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]TerminalStart{}, fake.started...)
}

type fakeSessions struct {
	mutex    sync.Mutex
	sessions []domain.AgentSession
	proofs   map[string]string
}

func (fake *fakeSessions) Start(session domain.AgentSession) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.sessions = append(fake.sessions, session)
	return nil
}
func (fake *fakeSessions) SetProviderSessionIdentifier(string, string) error { return nil }
func (fake *fakeSessions) End(sessionID string, endedAt time.Time, exitCode int) error {
	return fake.update(sessionID, func(session *domain.AgentSession) {
		session.EndedAt, session.ExitCode = &endedAt, &exitCode
	})
}
func (fake *fakeSessions) Reopen(reopened domain.AgentSession) error {
	return fake.update(reopened.ID, func(session *domain.AgentSession) { *session = reopened })
}
func (fake *fakeSessions) SetProof(sessionID string, proof string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if fake.proofs == nil {
		fake.proofs = map[string]string{}
	}
	fake.proofs[sessionID] = proof
	return nil
}
func (fake *fakeSessions) SetMode(sessionID string, mode string) error {
	return fake.update(sessionID, func(session *domain.AgentSession) { session.Mode = mode })
}
func (fake *fakeSessions) Interrupt(sessionID string, endedAt time.Time) error {
	return fake.update(sessionID, func(session *domain.AgentSession) {
		session.EndedAt, session.ExitCode = &endedAt, nil
	})
}
func (fake *fakeSessions) InterruptOpen(running []string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for index := range fake.sessions {
		if fake.sessions[index].EndedAt == nil && !slices.Contains(running, fake.sessions[index].ID) {
			startedAt := fake.sessions[index].StartedAt
			fake.sessions[index].EndedAt = &startedAt
		}
	}
	return nil
}
func (fake *fakeSessions) update(sessionID string, change func(*domain.AgentSession)) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for index := range fake.sessions {
		if fake.sessions[index].ID == sessionID {
			change(&fake.sessions[index])
		}
	}
	return nil
}
func (fake *fakeSessions) all() []domain.AgentSession {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]domain.AgentSession{}, fake.sessions...)
}
func (fake *fakeSessions) LatestForAgent(string, string) (domain.AgentSession, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.sessions[len(fake.sessions)-1], nil
}

func (fake *fakeSessions) List(string) ([]domain.AgentSession, error) {
	listed := fake.all()
	slices.Reverse(listed)
	return listed, nil
}
func (fake *fakeSessions) Find(sessionID string) (domain.AgentSession, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, session := range fake.sessions {
		if session.ID == sessionID {
			return session, nil
		}
	}
	return domain.AgentSession{}, failures.New(failures.KindNotFound, "no such session")
}

// fakeBranches answers for the folders it knows, and fails for the others.
type fakeBranches struct {
	mutex    sync.Mutex
	branches map[string]string
}

func (fake *fakeBranches) CurrentBranch(worktreePath string) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	branch, known := fake.branches[worktreePath]
	if !known {
		return "", failures.New(failures.KindNotFound, "not a checkout")
	}
	return branch, nil
}

func (fake *fakeBranches) set(worktreePath string, branch string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.branches[worktreePath] = branch
}

type fakeLayouts struct{ saved []domain.TerminalLayout }

func (fake *fakeLayouts) Save(layout domain.TerminalLayout) error {
	fake.saved = append(fake.saved, layout)
	return nil
}

type memorySettings struct {
	mutex  sync.Mutex
	values map[string]string
}

func (settings *memorySettings) Get(key string) (string, bool, error) {
	settings.mutex.Lock()
	defer settings.mutex.Unlock()
	value, found := settings.values[key]
	return value, found, nil
}

func (settings *memorySettings) Set(key string, value string) error {
	settings.mutex.Lock()
	defer settings.mutex.Unlock()
	settings.values[key] = value
	return nil
}

type fakeHooks struct{}

func (fakeHooks) Environment(taskID string, agentID string) map[string]string {
	return map[string]string{"OVERDRIVE_TASK_ID": taskID, "OVERDRIVE_AGENT_ID": agentID}
}

type recordingPublisher struct {
	mutex  sync.Mutex
	events []string
}

func (publisher *recordingPublisher) Publish(name string, payload any) {
	publisher.mutex.Lock()
	defer publisher.mutex.Unlock()
	if progress, ok := payload.(domain.WorktreeCreationProgressEvent); ok {
		name += ":" + string(progress.Step)
	}
	publisher.events = append(publisher.events, name)
}

func (publisher *recordingPublisher) has(name string) bool {
	publisher.mutex.Lock()
	defer publisher.mutex.Unlock()
	for _, event := range publisher.events {
		if event == name {
			return true
		}
	}
	return false
}

type testEnvironment struct {
	orchestrator *Orchestrator
	repository   *Repository
	terminals    *fakeTerminals
	layouts      *fakeLayouts
	sessions     *fakeSessions
	branches     *fakeBranches
	publisher    *recordingPublisher
	worktrees    *fakeWorktrees
}

func newTestEnvironment(t *testing.T, configuration domain.ProjectConfiguration) testEnvironment {
	t.Helper()
	connection, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })

	project := domain.Project{ID: "project", Name: "demo", Path: t.TempDir(), BaseBranch: "main", GitRepository: true, CreatedAt: time.Now()}
	if _, err := connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES (?, ?, ?, ?, ?)`,
		project.ID, project.Name, project.Path, project.BaseBranch, database.FormatTime(project.CreatedAt)); err != nil {
		t.Fatal(err)
	}

	environment := testEnvironment{
		repository: NewRepository(connection),
		terminals:  &fakeTerminals{running: map[string]bool{}},
		layouts:    &fakeLayouts{},
		sessions:   &fakeSessions{},
		branches:   &fakeBranches{branches: map[string]string{}},
		publisher:  &recordingPublisher{},
		worktrees:  &fakeWorktrees{directory: t.TempDir()},
	}
	environment.orchestrator = NewOrchestrator(Dependencies{
		Repository:     environment.repository,
		Projects:       fakeProjects{project: project, configuration: configuration},
		Worktrees:      environment.worktrees,
		Contexts:       &fakeContexts{},
		Agents:         fakeAgents{},
		Terminals:      environment.terminals,
		Sessions:       environment.sessions,
		Layouts:        environment.layouts,
		Hooks:          fakeHooks{},
		Settings:       &memorySettings{values: map[string]string{}},
		Branches:       environment.branches,
		Publisher:      environment.publisher,
		HookExecutable: "/bin/overdrive",
	})
	return environment
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCreatePreparesTheWorktreeAndStartsTheAgent(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{
		Worktree: domain.WorktreeConfiguration{SetupScript: "npm install"},
	})

	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Fix login", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		return environment.publisher.has(domain.EventWorktreeCreationProgress + ":" + string(domain.WorktreeCreationStepReady))
	})

	started := environment.terminals.startedTerminals()
	if len(started) != 2 || started[0].Role != domain.TerminalRoleSetup || started[1].TerminalID != domain.AgentTerminalID(task.ID) {
		t.Fatalf("started terminals = %+v, want the setup script then the agent", started)
	}
	if started[1].Environment["OVERDRIVE_TASK_ID"] != task.ID {
		t.Fatalf("agent environment = %v, want the hook variables", started[1].Environment)
	}
	if len(environment.layouts.saved) != 1 {
		t.Fatalf("saved layouts = %d, want the setup layout", len(environment.layouts.saved))
	}

	saved, _ := environment.repository.Find(task.ID)
	if saved.Branch != "task-branch" || saved.Status != domain.TaskStatusIdle {
		t.Fatalf("task = %+v, want its branch and an idle status", saved)
	}
}

func TestWorktreeHooksRunGlobalThenProjectThenRepositoryScript(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{
		Worktree: domain.WorktreeConfiguration{SetupScript: "make setup"},
	})
	if err := environment.orchestrator.SetWorktreeHook("", "cp ../.env .env"); err != nil {
		t.Fatal(err)
	}
	if err := environment.orchestrator.SetWorktreeHook("project", "npm install"); err != nil {
		t.Fatal(err)
	}
	_, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Hooks", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		return environment.publisher.has(domain.EventWorktreeCreationProgress + ":" + string(domain.WorktreeCreationStepReady))
	})

	setup := environment.terminals.startedTerminals()[0]
	script := setup.Command[len(setup.Command)-1]
	global, project, repository := strings.Index(script, "cp ../.env"), strings.Index(script, "npm install"), strings.Index(script, "make setup")
	if global < 0 || global >= project || project >= repository {
		t.Fatalf("setup script = %q, want the global hook, the project hook, then overdrive.yaml", script)
	}
	if setup.Environment["OVERDRIVE_BRANCH"] != "task-branch" || setup.Environment["OVERDRIVE_WORKTREE_PATH"] == "" {
		t.Fatalf("setup environment = %v", setup.Environment)
	}

	hooks, _ := environment.orchestrator.WorktreeHooks()
	if hooks.Global != "cp ../.env .env" || hooks.Projects["project"] != "npm install" || hooks.RepositoryScripts["project"] != "make setup" {
		t.Fatalf("hooks = %+v", hooks)
	}
}

type fakeInterpreters struct{}

func (fakeInterpreters) Command(interpreter string, name string, content string) ([]string, error) {
	if interpreter != "bash" {
		return nil, failures.New(failures.KindExecutableMissing, interpreter+" is not installed on this computer")
	}
	return []string{"/usr/bin/bash", "/runtime/" + name + ".sh"}, nil
}

func TestAWorktreeHookRunsWithItsInterpreter(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{
		Worktree: domain.WorktreeConfiguration{SetupScript: "make setup"},
	})
	environment.orchestrator.dependencies.Interpreters = fakeInterpreters{}
	_ = environment.orchestrator.SetWorktreeHook("", "cp ../.env .env")
	_ = environment.orchestrator.SetWorktreeHookInterpreter("", "bash")
	_ = environment.orchestrator.SetWorktreeHook("project", "npm install")
	_ = environment.orchestrator.SetWorktreeHookInterpreter("project", "fish")

	script := environment.orchestrator.worktreeScript("task", environment.orchestrator.setupHooks("project", "make setup"))
	if strings.Contains(script, "cp ../.env") || !strings.Contains(script, "/runtime/worktree-hook-global-task.sh") {
		t.Fatalf("setup script = %q, want the global hook run by its interpreter", script)
	}
	if !strings.Contains(script, "fish is not installed") || !strings.Contains(script, "exit 1") {
		t.Fatalf("setup script = %q, want it to stop when the interpreter is missing", script)
	}
	if !strings.Contains(script, "make setup") {
		t.Fatalf("setup script = %q, want the overdrive.yaml script in the default shell", script)
	}
	hooks, _ := environment.orchestrator.WorktreeHooks()
	if hooks.GlobalInterpreter != "bash" || hooks.ProjectInterpreters["project"] != "fish" {
		t.Fatalf("hooks = %+v", hooks)
	}
}

// Each start gives the agent a token of its own, known before its first command.
func TestEachStartGivesTheAgentItsOwnProof(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Proof", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	terminalID := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(terminalID) })
	if err := environment.orchestrator.Stop(task.ID); err != nil {
		t.Fatal(err)
	}
	if err := environment.orchestrator.Resume(task.ID); err != nil {
		t.Fatal(err)
	}
	started := environment.terminals.startedTerminals()
	first, second := started[0].Environment[domain.AgentProofVariable], started[len(started)-1].Environment[domain.AgentProofVariable]
	if len(started) != 2 || first == "" || second == "" || first == second {
		t.Fatalf("%d starts; the tokens are missing or the same", len(started))
	}
	sessions := environment.sessions.all()
	if environment.sessions.proofs[sessions[len(sessions)-1].ID] != second {
		t.Error("the session does not know the token of its agent")
	}
}

// The agent that creates a task may write the overdrive.yaml its setup comes
// from, after the user read it.
func TestOnlyTheSetupScriptTheUserReadRuns(t *testing.T) {
	for name, testCase := range map[string]struct {
		allowed string
		runs    bool
	}{
		"as read": {"# bash\ncp ../.env .env\nmake setup", true},
		"changed": {"make build", false},
		"none":    {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			environment := newTestEnvironment(t, domain.ProjectConfiguration{
				Worktree: domain.WorktreeConfiguration{SetupScript: "make setup"},
			})
			environment.orchestrator.dependencies.Interpreters = fakeInterpreters{}
			_ = environment.orchestrator.SetWorktreeHook("", "cp ../.env .env")
			_ = environment.orchestrator.SetWorktreeHookInterpreter("", "bash")
			if script, err := SetupScript(&Service{orchestrator: environment.orchestrator}, "project"); err != nil || script != "# bash\ncp ../.env .env\nmake setup" {
				t.Fatalf("the user reads %q, %v", script, err)
			}
			if _, err := environment.orchestrator.Create(CreateRequest{
				ProjectID: "project", Title: "Setup", ProviderIdentifier: "claude-code", AllowedSetup: &testCase.allowed,
			}); err != nil {
				t.Fatal(err)
			}
			step := domain.WorktreeCreationStepFailed
			if testCase.runs {
				step = domain.WorktreeCreationStepReady
			}
			waitFor(t, func() bool {
				return environment.publisher.has(domain.EventWorktreeCreationProgress + ":" + string(step))
			})
			if started := len(environment.terminals.startedTerminals()); (started > 0) != testCase.runs {
				t.Errorf("%d terminals started", started)
			}
		})
	}
}

func TestAgentExitUpdatesTheStatus(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Exit", ProviderIdentifier: "claude-code"})
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })

	environment.orchestrator.SetStatus(task.ID, domain.TaskStatusRunning)
	environment.orchestrator.ObserveExit(domain.AgentTerminalID(task.ID), task.ID, 1)

	saved, _ := environment.repository.Find(task.ID)
	if saved.Status != domain.TaskStatusFailed {
		t.Fatalf("status = %s, want failed", saved.Status)
	}
}

func TestResumeUsesTheLastSession(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Resume", ProviderIdentifier: "claude-code"})
	agentTerminal := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agentTerminal) })

	_ = environment.terminals.Close(agentTerminal)
	environment.orchestrator.ObserveExit(agentTerminal, task.ID, 0)
	if err := environment.orchestrator.Resume(task.ID); err != nil {
		t.Fatal(err)
	}

	started := environment.terminals.startedTerminals()
	last := started[len(started)-1]
	if len(last.Command) != 3 || last.Command[1] != "--resume" || last.Command[2] != "session-1" {
		t.Fatalf("resume command = %q", last.Command)
	}
}

func TestRecoverAfterRestart(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Restart", ProviderIdentifier: "claude-code"})
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })
	environment.orchestrator.SetStatus(task.ID, domain.TaskStatusWaitingForInput)

	if err := environment.orchestrator.RecoverAfterRestart(); err != nil {
		t.Fatal(err)
	}
	saved, _ := environment.repository.Find(task.ID)
	if saved.Status != domain.TaskStatusIdle {
		t.Fatalf("status = %s, want idle", saved.Status)
	}
}

// An agent that failed before the application quit, as every agent stopped
// on Windows did, starts again idle.
func TestRecoverAfterRestartClearsAFailedAgent(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Restart", ProviderIdentifier: "claude-code"})
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })
	environment.orchestrator.SetStatus(task.ID, domain.TaskStatusFailed)

	if err := environment.orchestrator.RecoverAfterRestart(); err != nil {
		t.Fatal(err)
	}
	saved, _ := environment.repository.Find(task.ID)
	if saved.Status != domain.TaskStatusIdle {
		t.Fatalf("status = %s, want idle", saved.Status)
	}
}

func TestMainWorkspaceIsCreatedOnceAndCannotBeDeleted(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	for range 2 {
		if err := environment.orchestrator.EnsureMainWorkspaces(); err != nil {
			t.Fatal(err)
		}
	}
	main, found, err := environment.repository.MainOf("project")
	if err != nil || !found || main.Branch != "main" || main.ProviderIdentifier != "" {
		t.Fatalf("main workspace = %+v, %v, %v", main, found, err)
	}
	tasks, _ := environment.repository.List()
	if len(tasks) != 1 {
		t.Fatalf("found %d tasks, want one main workspace", len(tasks))
	}
	if err := environment.orchestrator.Delete(DeleteRequest{TaskID: main.ID}); err == nil {
		t.Fatal("deleting the main workspace must fail")
	}
	if err := environment.orchestrator.Start(main.ID); err == nil {
		t.Fatal("starting an agent without a provider must fail")
	}

	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: main.ID, ProviderIdentifier: "claude-code"}); err != nil {
		t.Fatal(err)
	}
	if !environment.terminals.IsRunning(domain.AgentTerminalID(main.ID)) {
		t.Fatal("the agent did not start in the main workspace")
	}
	saved, _ := environment.repository.Find(main.ID)
	if saved.ProviderIdentifier != "claude-code" {
		t.Fatalf("the main workspace took provider %q", saved.ProviderIdentifier)
	}
}

func TestSeveralAgentsShareATaskAndItsStatus(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Two agents", ProviderIdentifier: "claude-code"})
	first := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(first) })

	second := domain.NewAgentTerminalID(task.ID)
	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: second, ProviderIdentifier: "codex"}); err != nil {
		t.Fatal(err)
	}
	if !environment.terminals.IsRunning(second) {
		t.Fatal("the second agent did not start")
	}
	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: "elsewhere"}); err == nil {
		t.Fatal("an agent outside the agent terminals of its task must be refused")
	}

	environment.orchestrator.SetAgentStatus(task.ID, first, domain.TaskStatusRunning)
	environment.orchestrator.SetAgentStatus(task.ID, second, domain.TaskStatusWaitingForInput)
	if saved, _ := environment.repository.Find(task.ID); saved.Status != domain.TaskStatusWaitingForInput {
		t.Fatalf("task status = %s, want the most urgent agent status", saved.Status)
	}
	environment.orchestrator.SetAgentStatus(task.ID, second, domain.TaskStatusRunning)
	if saved, _ := environment.repository.Find(task.ID); saved.Status != domain.TaskStatusRunning {
		t.Fatalf("task status = %s, want running", saved.Status)
	}

	environment.orchestrator.ObserveExit(second, task.ID, 0)
	if !environment.terminals.IsRunning(first) {
		t.Fatal("the exit of one agent stopped the other")
	}
}

// A killed or crashed application notes nothing on its way out.
func TestAgentsResumeAfterTheApplicationIsKilled(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	if err := environment.orchestrator.SetAutoResume(true); err != nil {
		t.Fatal(err)
	}
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Survive", ProviderIdentifier: "claude-code"})
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool {
		value, _, _ := environment.orchestrator.dependencies.Settings.Get(agentsAtShutdownSettings)
		return strings.Contains(value, agent)
	})

	// The process disappears: its terminals die and nothing else runs.
	_ = environment.terminals.Close(agent)
	restarted := NewOrchestrator(environment.orchestrator.dependencies)
	restarted.ResumeRememberedAgents()
	if !environment.terminals.IsRunning(agent) {
		t.Fatal("the agent did not resume")
	}

	// An agent that ended is not resumed.
	_ = environment.terminals.Close(agent)
	restarted.ObserveExit(agent, task.ID, 0)
	NewOrchestrator(environment.orchestrator.dependencies).ResumeRememberedAgents()
	if environment.terminals.IsRunning(agent) {
		t.Fatal("an agent that had ended resumed")
	}
}

func TestRememberedAgentsResumeOnlyWhenTheOptionIsOn(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Resume me", ProviderIdentifier: "claude-code"})
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agent) })

	quit := func() {
		if err := environment.orchestrator.RememberRunningAgents(); err != nil {
			t.Fatal(err)
		}
		_ = environment.terminals.Close(agent)
		environment.orchestrator.ObserveExit(agent, task.ID, 0)
	}

	quit()
	environment.orchestrator.ResumeRememberedAgents()
	if environment.terminals.IsRunning(agent) {
		t.Fatal("the agent resumed with the option off")
	}

	if err := environment.orchestrator.SetAutoResume(true); err != nil {
		t.Fatal(err)
	}
	if err := environment.orchestrator.Start(task.ID); err != nil {
		t.Fatal(err)
	}
	quit()
	environment.orchestrator.ResumeRememberedAgents()
	if !environment.terminals.IsRunning(agent) {
		t.Fatal("the agent did not resume with the option on")
	}
	started := environment.terminals.startedTerminals()
	if last := started[len(started)-1]; len(last.Command) < 2 || last.Command[1] != "--resume" {
		t.Fatalf("resume command = %q", last.Command)
	}

	_ = environment.terminals.Close(agent)
	environment.orchestrator.ResumeRememberedAgents()
	if environment.terminals.IsRunning(agent) {
		t.Fatal("the agent resumed twice")
	}
}

func TestAnAgentTypedInAShellCountsUntilItEnds(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Shell", ProviderIdentifier: "claude-code"})
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })

	environment.orchestrator.SetDetectedAgent(task.ID, "shell", "claude-code")
	if !environment.orchestrator.IsDetectedAgent("shell") || environment.orchestrator.AgentUsesHooks(task.ID, "shell") {
		t.Fatal("a typed agent must be detected and followed without hooks")
	}
	environment.orchestrator.SetAgentStatus(task.ID, "shell", domain.TaskStatusWaitingForInput)
	if saved, _ := environment.repository.Find(task.ID); saved.Status != domain.TaskStatusWaitingForInput {
		t.Fatalf("status = %s, want waiting for input", saved.Status)
	}

	environment.orchestrator.SetDetectedAgent(task.ID, "shell", "")
	if environment.orchestrator.IsDetectedAgent("shell") {
		t.Fatal("the agent is still detected after it ended")
	}
	if saved, _ := environment.repository.Find(task.ID); saved.Status == domain.TaskStatusWaitingForInput {
		t.Fatal("the ended agent still sets the task status")
	}
}

func TestAnAgentTypedInAShellEndsWithIt(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := readyTask(t, environment)
	environment.orchestrator.SetDetectedAgent(task.ID, "shell", "claude-code")
	environment.orchestrator.SetAgentStatus(task.ID, "shell", domain.TaskStatusRunning)

	environment.orchestrator.ObserveExit("shell", task.ID, 0)
	if _, known := environment.orchestrator.AgentStatuses(task.ID)["shell"]; known || environment.orchestrator.IsDetectedAgent("shell") {
		t.Fatal("the agent outlives its shell")
	}
	if saved, _ := environment.repository.Find(task.ID); saved.Status == domain.TaskStatusRunning {
		t.Fatal("the task is still said to work")
	}
}

func TestStoppedAndCutShortSessionsEndWithoutFailing(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Stop me", ProviderIdentifier: "claude-code"})
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agent) })

	// The user stops the agent: its process is killed by a signal.
	_ = environment.terminals.Close(agent)
	environment.orchestrator.ObserveExit(agent, task.ID, stoppedExitCode)
	sessions := environment.sessions.all()
	if len(sessions) != 1 || sessions[0].EndedAt == nil || sessions[0].ExitCode != nil {
		t.Fatalf("stopped session = %+v", sessions)
	}
	if status := environment.orchestrator.AgentStatuses(task.ID)[agent]; status == domain.TaskStatusFailed {
		t.Fatal("a stopped agent counts as failed")
	}

	// The application quits while the agent runs.
	if err := environment.orchestrator.Start(task.ID); err != nil {
		t.Fatal(err)
	}
	environment.orchestrator.InterruptRunningSessions()
	if sessions := environment.sessions.all(); sessions[1].EndedAt == nil || sessions[1].ExitCode != nil {
		t.Fatalf("session at quit = %+v", sessions[1])
	}

	// A session an older version left open ends on the next launch.
	_ = environment.sessions.Start(domain.AgentSession{ID: "left-open", TaskID: task.ID, StartedAt: time.Now()})
	if err := environment.orchestrator.RecoverAfterRestart(); err != nil {
		t.Fatal(err)
	}
	for _, session := range environment.sessions.all() {
		if session.EndedAt == nil {
			t.Fatalf("session %s still runs after a restart", session.ID)
		}
	}
}

func TestResumingASessionKeepsItsEntry(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Resume me", ProviderIdentifier: "claude-code"})
	agent := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agent) })
	_ = environment.terminals.Close(agent)
	environment.orchestrator.ObserveExit(agent, task.ID, 0)
	first := environment.sessions.all()[0]

	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: agent, Resume: true, SessionID: first.ID}); err != nil {
		t.Fatal(err)
	}
	sessions := environment.sessions.all()
	if len(sessions) != 1 || sessions[0].ID != first.ID || sessions[0].EndedAt != nil {
		t.Fatalf("sessions after resuming = %+v", sessions)
	}

	// The resumed run ends like any other, on the same entry.
	_ = environment.terminals.Close(agent)
	environment.orchestrator.ObserveExit(agent, task.ID, 0)
	if sessions := environment.sessions.all(); len(sessions) != 1 || sessions[0].EndedAt == nil {
		t.Fatalf("sessions after the resumed run = %+v", sessions)
	}
}

func TestWorkspacesFollowTheBranchTheirFolderChecksOut(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	if err := environment.orchestrator.EnsureMainWorkspace("project"); err != nil {
		t.Fatal(err)
	}
	main, found, err := environment.repository.MainOf("project")
	if err != nil || !found {
		t.Fatalf("main workspace = %v, %v", found, err)
	}

	environment.branches.set(main.WorktreePath, "feat/plugins")
	environment.orchestrator.RefreshBranches()

	main, _ = environment.repository.Find(main.ID)
	if main.Branch != "feat/plugins" || main.Title != "feat/plugins" {
		t.Fatalf("main workspace after a switch = %+v", main)
	}
}

func TestAFolderThatBecomesARepositoryIsAnnounced(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	project, _ := environment.orchestrator.dependencies.Projects.Find("project")
	project.GitRepository, project.BaseBranch = false, ""
	environment.orchestrator.dependencies.Projects = fakeProjects{project: project}
	if err := environment.orchestrator.EnsureMainWorkspace("project"); err != nil {
		t.Fatal(err)
	}
	environment.orchestrator.RefreshBranches()
	if environment.publisher.has(domain.EventProjectChanged) {
		t.Fatal("a plain folder was announced as changed")
	}

	environment.branches.set(project.Path, "main")
	environment.orchestrator.RefreshBranches()
	if !environment.publisher.has(domain.EventProjectChanged) {
		t.Fatal("the new repository was not announced")
	}
}

func TestABranchOpenedWithoutAnAgentGetsAShell(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, err := environment.orchestrator.Create(CreateRequest{
		ProjectID: "project", Title: "feat/plugins", ProviderIdentifier: "claude-code", WithoutAgent: true,
		StartPoint: StartPoint{Kind: "existingBranch", Value: "feat/plugins"},
	})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		saved, _ := environment.repository.Find(task.ID)
		return saved.Status == domain.TaskStatusIdle
	})
	if environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) {
		t.Fatal("the agent started")
	}
	saved := environment.layouts.saved
	if len(saved) == 0 || saved[len(saved)-1].TaskID != task.ID || saved[len(saved)-1].Tabs[0].Root.Role != domain.TerminalRoleShell {
		t.Fatalf("layouts = %+v", saved)
	}
}

// An agent that failed outranks one at work, until the user looks at the task.
func TestAFailedAgentIsClearedOnceSeen(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	service := NewService(environment.orchestrator, environment.repository)
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Two agents", ProviderIdentifier: "claude-code"})
	first := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(first) })
	second := domain.NewAgentTerminalID(task.ID)
	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: second, ProviderIdentifier: "codex"}); err != nil {
		t.Fatal(err)
	}

	environment.orchestrator.ObserveExit(second, task.ID, 1)
	environment.orchestrator.SetAgentStatus(task.ID, first, domain.TaskStatusRunning)
	if saved, _ := environment.repository.Find(task.ID); saved.Status != domain.TaskStatusFailed {
		t.Fatalf("task status = %s, want failed", saved.Status)
	}
	if err := service.MarkSeen(task.ID); err != nil {
		t.Fatal(err)
	}
	if saved, _ := environment.repository.Find(task.ID); saved.Status != domain.TaskStatusRunning {
		t.Fatalf("task status once seen = %s, want the running agent", saved.Status)
	}
}

// A task whose worktree could not be created has no agent to clear.
func TestATaskThatFailedBeforeItsAgentsStaysFailed(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	service := NewService(environment.orchestrator, environment.repository)
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Broken", ProviderIdentifier: "claude-code"})
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })
	environment.orchestrator.SetStatus(task.ID, domain.TaskStatusFailed)
	if err := service.MarkSeen(task.ID); err != nil {
		t.Fatal(err)
	}
	if saved, _ := environment.repository.Find(task.ID); saved.Status != domain.TaskStatusFailed {
		t.Fatalf("task status once seen = %s, want failed", saved.Status)
	}
}

// The fake gives every task the same worktree, as when the folder of a task
// went away and the next one got its path.
func TestAWorktreeSharedByTwoTasksIsNeitherGivenAgainNorRemovedWithOne(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	create := func() domain.Task {
		t.Helper()
		task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Shared", ProviderIdentifier: "claude-code", WithoutAgent: true})
		if err != nil {
			t.Fatal(err)
		}
		waitFor(t, func() bool {
			saved, _ := environment.repository.Find(task.ID)
			return saved.WorktreePath != ""
		})
		saved, _ := environment.repository.Find(task.ID)
		return saved
	}
	first := create()
	second := create()

	if taken := environment.worktrees.created[1].TakenPaths; len(taken) != 1 || taken[0] != first.WorktreePath {
		t.Fatalf("paths taken = %v, want the worktree of the first task", taken)
	}
	if err := environment.orchestrator.Delete(DeleteRequest{TaskID: first.ID, DeleteBranch: true, Force: true}); err != nil {
		t.Fatal(err)
	}
	if len(environment.worktrees.removed) != 0 {
		t.Fatal("the worktree of the other task was removed")
	}
	if err := environment.orchestrator.Delete(DeleteRequest{TaskID: second.ID}); err != nil {
		t.Fatal(err)
	}
	if len(environment.worktrees.removed) != 1 {
		t.Fatal("the worktree of the last task was kept")
	}
}

func TestRestoreWorktreeChecksTheBranchOfTheTaskOutAgain(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{
		Worktree: domain.WorktreeConfiguration{SharedFiles: []string{".env"}},
	})
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Review", ProviderIdentifier: "claude-code", WithoutAgent: true})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		saved, _ := environment.repository.Find(task.ID)
		return saved.WorktreePath != ""
	})
	environment.worktrees.missing = true

	missing, err := environment.orchestrator.WorktreeMissing(task.ID)
	if err != nil || !missing {
		t.Fatalf("WorktreeMissing() = %v, %v", missing, err)
	}
	if err := environment.orchestrator.RestoreWorktree(task.ID); err != nil {
		t.Fatal(err)
	}

	saved, _ := environment.repository.Find(task.ID)
	if len(environment.worktrees.restored) != 1 {
		t.Fatalf("restored %d worktrees, want 1", len(environment.worktrees.restored))
	}
	restored := environment.worktrees.restored[0]
	if restored.WorktreePath != saved.WorktreePath || restored.Branch != "task-branch" ||
		restored.StartPoint != "main" || restored.RepositoryPath == "" ||
		len(restored.SharedFiles) != 1 || restored.SharedFiles[0] != ".env" {
		t.Fatalf("restored = %+v", restored)
	}
}

func TestAnAgentRunsWithTheAccountOfItsProjectAndASessionKeepsItsOwn(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	project, _ := environment.orchestrator.dependencies.Projects.Find("project")
	project.ClaudeAccount = "work"
	environment.orchestrator.dependencies.Projects = fakeProjects{project: project}
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Accounts", ProviderIdentifier: "claude-code"})
	agentTerminal := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agentTerminal) })
	started := environment.terminals.startedTerminals()
	if account := started[len(started)-1].Environment["ACCOUNT"]; account != "work" {
		t.Fatalf("account = %q, want work", account)
	}
	session, _ := environment.sessions.LatestForAgent(task.ID, agentTerminal)
	if session.Account != "work" {
		t.Fatalf("session account = %q", session.Account)
	}

	// The project moves to another account: the session goes on with its own.
	project.ClaudeAccount = ""
	environment.orchestrator.dependencies.Projects = fakeProjects{project: project}
	_ = environment.terminals.Close(agentTerminal)
	environment.orchestrator.ObserveExit(agentTerminal, task.ID, 0)
	if err := environment.orchestrator.Resume(task.ID); err != nil {
		t.Fatal(err)
	}
	started = environment.terminals.startedTerminals()
	if account := started[len(started)-1].Environment["ACCOUNT"]; account != "work" {
		t.Fatalf("resumed account = %q, want work", account)
	}
}

func TestANewAgentRunsWithTheAccountTheUserChose(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	project, _ := environment.orchestrator.dependencies.Projects.Find("project")
	project.ClaudeAccount = "work"
	environment.orchestrator.dependencies.Projects = fakeProjects{project: project}
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Accounts", ProviderIdentifier: "claude-code"})
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })

	second := domain.NewAgentTerminalID(task.ID)
	personal := "personal"
	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: second, ProviderIdentifier: "claude-code", Account: &personal}); err != nil {
		t.Fatal(err)
	}
	started := environment.terminals.startedTerminals()
	if account := started[len(started)-1].Environment["ACCOUNT"]; account != "personal" {
		t.Fatalf("account = %q, want personal", account)
	}
	session, _ := environment.sessions.LatestForAgent(task.ID, second)
	if session.Account != "personal" {
		t.Fatalf("session account = %q", session.Account)
	}
}

type defaultAccount string

func (account defaultAccount) Resolve(asked string) string {
	if asked == "" {
		return string(account)
	}
	return asked
}

func TestAProjectWithoutAnAccountRunsWithTheDefaultOneAndKeepsIt(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	environment.orchestrator.dependencies.Accounts = defaultAccount("work")
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Default", ProviderIdentifier: "claude-code"})
	agentTerminal := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agentTerminal) })
	session, _ := environment.sessions.LatestForAgent(task.ID, agentTerminal)
	if session.Account != "work" {
		t.Fatalf("session account = %q, want the default one", session.Account)
	}
}

func TestWorktreesKeepTheOrderOfTheUserAfterTheNewOnes(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	created := time.Now()
	save := func(taskID string, age time.Duration) {
		t.Helper()
		task := domain.Task{
			ID: taskID, ProjectID: "project", Kind: domain.TaskKindWorktree, Title: taskID,
			ProviderIdentifier: "claude", Status: domain.TaskStatusIdle, CreatedAt: created.Add(-age), UpdatedAt: created,
		}
		if err := environment.repository.Save(task); err != nil {
			t.Fatal(err)
		}
	}
	expectOrder := func(expected ...string) {
		t.Helper()
		listed, err := environment.repository.List()
		if err != nil {
			t.Fatal(err)
		}
		taskIDs := []string{}
		for _, task := range listed {
			taskIDs = append(taskIDs, task.ID)
		}
		if !slices.Equal(taskIDs, expected) {
			t.Fatalf("order = %v, want %v", taskIDs, expected)
		}
	}
	save("first", 3*time.Hour)
	save("second", 2*time.Hour)
	save("third", time.Hour)
	expectOrder("third", "second", "first")

	if err := environment.repository.Reorder([]string{"first", "third", "second"}); err != nil {
		t.Fatal(err)
	}
	expectOrder("first", "third", "second")

	// Saving a task again, as when its status changes, keeps its place.
	save("second", 2*time.Hour)
	save("new", 0)
	expectOrder("new", "first", "third", "second")
}
