package tasks

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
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
	directory string
	excluded  []string
	removed   []WorktreeRemoval
}

func (fake *fakeWorktrees) Create(_ context.Context, specification WorktreeSpecification) (PreparedWorktree, error) {
	return PreparedWorktree{Path: filepath.Join(fake.directory, "task"), Branch: "task-branch", StartPoint: specification.BaseBranch}, nil
}
func (fake *fakeWorktrees) Remove(_ context.Context, removal WorktreeRemoval) error {
	fake.removed = append(fake.removed, removal)
	return nil
}
func (fake *fakeWorktrees) ExcludeFromGit(_ context.Context, _ string, pattern string) error {
	fake.excluded = append(fake.excluded, pattern)
	return nil
}

type fakeContexts struct {
	saved []domain.TaskContext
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
func (fake *fakeContexts) ContextDirectory() string { return ".overdrive" }

type fakeAgents struct{}

func (fakeAgents) Launch(string, AgentSpecification) (AgentCommand, error) {
	return AgentCommand{Arguments: []string{"agent"}, SessionIdentifier: "session-1"}, nil
}
func (fakeAgents) Resume(_ string, _ AgentSpecification, identifier string) (AgentCommand, error) {
	return AgentCommand{Arguments: []string{"agent", "--resume", identifier}, SessionIdentifier: identifier}, nil
}
func (fakeAgents) DiscoverSession(context.Context, string, string, time.Time) (string, error) {
	return "", nil
}
func (fakeAgents) SupportsHooks(string) bool  { return true }
func (fakeAgents) SupportsResume(string) bool { return true }

type fakeTerminals struct {
	mutex   sync.Mutex
	started []TerminalStart
	running map[string]bool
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
func (fake *fakeTerminals) IsRunning(terminalID string) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.running[terminalID]
}
func (fake *fakeTerminals) Exited(string) (<-chan struct{}, error) {
	exited := make(chan struct{})
	close(exited)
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
}

func (fake *fakeSessions) Start(session domain.AgentSession) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.sessions = append(fake.sessions, session)
	return nil
}
func (fake *fakeSessions) SetProviderSessionIdentifier(string, string) error { return nil }
func (fake *fakeSessions) End(string, time.Time, int) error                  { return nil }
func (fake *fakeSessions) LatestForAgent(string, string) (domain.AgentSession, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.sessions[len(fake.sessions)-1], nil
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
	publisher    *recordingPublisher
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
		publisher:  &recordingPublisher{},
	}
	environment.orchestrator = NewOrchestrator(Dependencies{
		Repository:     environment.repository,
		Projects:       fakeProjects{project: project, configuration: configuration},
		Worktrees:      &fakeWorktrees{directory: t.TempDir()},
		Contexts:       &fakeContexts{},
		Agents:         fakeAgents{},
		Terminals:      environment.terminals,
		Sessions:       &fakeSessions{},
		Layouts:        environment.layouts,
		Hooks:          fakeHooks{},
		Settings:       &memorySettings{values: map[string]string{}},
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
