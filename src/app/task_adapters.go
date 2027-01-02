package app

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/contexts"
	"github.com/overdrive-app/overdrive/src/features/jira"
	"github.com/overdrive-app/overdrive/src/features/linear"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/scripts"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/features/worktrees"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// The adapters below translate between the ports the tasks feature declares
// and the features implementing them.

type projectSource struct {
	repository *projects.Repository
}

func (source projectSource) List() ([]domain.Project, error) {
	return source.repository.List()
}

func (source projectSource) Find(projectID string) (domain.Project, error) {
	return source.repository.Find(projectID)
}

func (source projectSource) LoadConfiguration(repositoryPath string) (domain.ProjectConfiguration, error) {
	return projects.LoadConfiguration(repositoryPath)
}

type worktreeManager struct {
	manager *worktrees.Manager
}

func (adapter worktreeManager) Create(ctx context.Context, specification tasks.WorktreeSpecification) (tasks.PreparedWorktree, error) {
	worktree, err := adapter.manager.Create(ctx, worktrees.CreateRequest{
		RepositoryPath: specification.RepositoryPath,
		BaseBranch:     specification.BaseBranch,
		Directory:      specification.Directory,
		Title:          specification.Title,
		BranchName:     specification.BranchName,
		StartPoint:     worktrees.StartPoint{Kind: worktrees.StartPointKind(specification.StartPoint.Kind), Value: specification.StartPoint.Value},
		SharedFiles:    specification.SharedFiles,
		TakenPaths:     specification.TakenPaths,
	})
	return tasks.PreparedWorktree{Path: worktree.Path, Branch: worktree.Branch, StartPoint: worktree.StartPoint}, err
}

func (adapter worktreeManager) Remove(ctx context.Context, removal tasks.WorktreeRemoval) error {
	return adapter.manager.Remove(ctx, worktrees.RemoveRequest(removal))
}

func (adapter worktreeManager) RemovalRisks(ctx context.Context, removal tasks.WorktreeRemoval) tasks.RemovalRisks {
	return tasks.RemovalRisks(adapter.manager.RemovalRisks(ctx, worktrees.RemoveRequest(removal)))
}

func (adapter worktreeManager) Missing(worktreePath string) bool {
	return adapter.manager.Missing(worktreePath)
}

func (adapter worktreeManager) Restore(ctx context.Context, restoration tasks.WorktreeRestoration) error {
	return adapter.manager.Restore(ctx, worktrees.RestoreRequest(restoration))
}

func (adapter worktreeManager) CheckedOutAt(ctx context.Context, repositoryPath string, branch string) (string, error) {
	return adapter.manager.CheckedOutAt(ctx, repositoryPath, branch)
}

func (adapter worktreeManager) ExcludeFromGit(ctx context.Context, repositoryPath string, pattern string) error {
	return adapter.manager.ExcludeFromGit(ctx, repositoryPath, pattern)
}

type contextSource struct {
	profiles     *contexts.ProfileRepository
	taskContexts *contexts.TaskContextRepository
}

func (source contextSource) Profile(identifier string) (*domain.ContextProfile, error) {
	profile, err := source.profiles.Find(identifier)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (source contextSource) TaskContext(taskID string) (domain.TaskContext, error) {
	return source.taskContexts.Find(taskID)
}

func (source contextSource) SaveTaskContext(taskContext domain.TaskContext) error {
	return source.taskContexts.Save(taskContext)
}

func (source contextSource) WriteContext(worktreePath string, rendering tasks.ContextRendering) (string, error) {
	return contexts.Write(worktreePath, contexts.RenderRequest(rendering))
}

func (source contextSource) WriteHandoff(worktreePath string, rendering tasks.HandoffRendering) (string, error) {
	return contexts.WriteHandoff(worktreePath, contexts.HandoffRequest(rendering))
}

func (source contextSource) ContextDirectory() string {
	return contexts.ContextDirectory
}

type agentLauncher struct {
	registry *agents.Registry
	options  *agents.Service
	// mcpServers are the MCP servers of Overdrive given to the agent of a
	// task; nil gives none.
	mcpServers func(taskID string, leftOutTools []string) []agents.MCPServer
	// accountDirectory gives the configuration folder of a Claude account;
	// nil runs every agent with its default one.
	accountDirectory func(account string) string
}

// launchRequest adds the options the user chose for the agent.
func (launcher agentLauncher) launchRequest(providerIdentifier string, specification tasks.AgentSpecification) agents.LaunchRequest {
	sandbox := launcher.options.Sandbox(providerIdentifier, specification.WorkingDirectory, specification.Sandbox)
	// On Windows the sandbox holds the whole agent: it cannot leave it yet.
	if sandbox == nil || runtime.GOOS == "windows" {
		specification.LeftOutOverdriveTools = append(slices.Clone(specification.LeftOutOverdriveTools), cli.SandboxTools()...)
	}
	return agents.LaunchRequest{
		TaskID:                specification.TaskID,
		WorkingDirectory:      specification.WorkingDirectory,
		ContextFile:           specification.ContextFile,
		HookExecutable:        specification.HookExecutable,
		HookEnvironment:       specification.HookEnvironment,
		SecretEnvironment:     map[string]string{domain.AgentProofVariable: specification.Proof},
		Prompt:                specification.Prompt,
		ExtraArguments:        launcher.options.LaunchArguments(providerIdentifier, specification.Work, agents.WorkOptions(specification.Choice), specification.Mode),
		MCPServers:            launcher.mcpServersOf(specification),
		AutoCompactPercentage: specification.AutoCompactPercentage,
		AccountDirectory:      launcher.accountDirectoryOf(specification.Account),
		Sandbox:               sandbox,
	}
}

func (launcher agentLauncher) accountDirectoryOf(account string) string {
	if launcher.accountDirectory == nil {
		return ""
	}
	return launcher.accountDirectory(account)
}

// mcpServersOf is the MCP server of Overdrive, unless the user turned it off,
// then the servers the task asks for, such as those of a bot.
func (launcher agentLauncher) mcpServersOf(specification tasks.AgentSpecification) []agents.MCPServer {
	servers := []agents.MCPServer{}
	if launcher.mcpServers != nil && !specification.LeaveOutOverdriveTools {
		servers = launcher.mcpServers(specification.TaskID, specification.LeftOutOverdriveTools)
	}
	for _, server := range specification.MCPServers {
		servers = append(servers, agents.MCPServer{
			Name: server.Name, Command: server.Command, Arguments: server.Arguments, Environment: server.Environment,
			URL: server.URL, Headers: server.Headers, LeftOutTools: server.LeftOutTools,
		})
	}
	if len(servers) == 0 {
		return nil
	}
	return servers
}

func (launcher agentLauncher) Launch(providerIdentifier string, specification tasks.AgentSpecification) (tasks.AgentCommand, error) {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return tasks.AgentCommand{}, err
	}
	request := launcher.launchRequest(providerIdentifier, specification)
	launch, err := provider.Launch(request)
	return agentCommandOf(launch, request.Sandbox != nil, launcher.options.Mode(providerIdentifier, specification.Mode)), err
}

func (launcher agentLauncher) Resume(providerIdentifier string, specification tasks.AgentSpecification, sessionIdentifier string) (tasks.AgentCommand, error) {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return tasks.AgentCommand{}, err
	}
	request := launcher.launchRequest(providerIdentifier, specification)
	launch, err := provider.Resume(request, sessionIdentifier)
	return agentCommandOf(launch, request.Sandbox != nil, launcher.options.Mode(providerIdentifier, specification.Mode)), err
}

func (launcher agentLauncher) DiscoverSession(ctx context.Context, providerIdentifier string, workingDirectory string, startedAfter time.Time) (string, error) {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return "", err
	}
	return provider.DiscoverSession(ctx, workingDirectory, startedAfter)
}

func (launcher agentLauncher) SupportsHooks(providerIdentifier string) bool {
	provider, err := launcher.registry.Find(providerIdentifier)
	return err == nil && provider.Descriptor().SupportsHooks
}

func (launcher agentLauncher) SupportsResume(providerIdentifier string) bool {
	provider, err := launcher.registry.Find(providerIdentifier)
	return err == nil && provider.Descriptor().SupportsResume
}

func (launcher agentLauncher) SupportsPrompt(providerIdentifier string) bool {
	provider, err := launcher.registry.Find(providerIdentifier)
	return err == nil && provider.Descriptor().SupportsPrompt
}

func (launcher agentLauncher) ReportsRequests(providerIdentifier string) bool {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return false
	}
	reporting, ok := provider.(agents.RequestReportingProvider)
	return ok && reporting.ReportsRequests()
}

func (launcher agentLauncher) Transcript(providerIdentifier string, sessionIdentifier string) string {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return ""
	}
	if withTranscript, ok := provider.(agents.TranscriptProvider); ok {
		return withTranscript.Transcript(sessionIdentifier)
	}
	return ""
}

func (launcher agentLauncher) RemoteSessionURL(providerIdentifier string, sessionIdentifier string) string {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return ""
	}
	if withRemoteControl, ok := provider.(agents.RemoteControlProvider); ok {
		return withRemoteControl.RemoteSessionURL(sessionIdentifier)
	}
	return ""
}

func (launcher agentLauncher) RunningShellCommands(providerIdentifier string, sessionIdentifier string) []string {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return nil
	}
	if withShellCommands, ok := provider.(agents.ShellCommandProvider); ok {
		return withShellCommands.RunningShellCommands(sessionIdentifier)
	}
	return nil
}

func (launcher agentLauncher) ReportedMode(providerIdentifier string, reported string) string {
	provider, err := launcher.registry.Find(providerIdentifier)
	if err != nil {
		return ""
	}
	if withModes, ok := provider.(agents.ModeReportingProvider); ok {
		return withModes.ReportedMode(reported)
	}
	return ""
}

// agentCommandOf turns a launch into a task command, telling whether it runs
// in a sandbox, and in which mode.
func agentCommandOf(launch agents.Launch, sandboxed bool, mode string) tasks.AgentCommand {
	files := make([]tasks.GeneratedFile, len(launch.Files))
	for index, file := range launch.Files {
		files[index] = tasks.GeneratedFile(file)
	}
	return tasks.AgentCommand{
		Arguments:         launch.Arguments,
		SessionIdentifier: launch.SessionIdentifier,
		Files:             files,
		Environment:       launch.Environment,
		Confinement:       launch.Confinement,
		Sandboxed:         sandboxed,
		Mode:              mode,
	}
}

type terminalRunner struct {
	manager *terminals.Manager
}

func (runner terminalRunner) Start(start tasks.TerminalStart) error {
	_, err := runner.manager.Start(terminals.StartOptions{
		TerminalID:       start.TerminalID,
		TaskID:           start.TaskID,
		Role:             start.Role,
		Title:            start.Title,
		Command:          start.Command,
		WorkingDirectory: start.WorkingDirectory,
		Environment:      start.Environment,
		Confinement:      start.Confinement,
	})
	return err
}

func (runner terminalRunner) Close(terminalID string) error {
	return runner.manager.Close(terminalID)
}

func (runner terminalRunner) Write(terminalID string, data string) error {
	return runner.manager.Write(terminalID, data)
}

func (runner terminalRunner) CloseTask(taskID string) {
	runner.manager.CloseTask(taskID)
}

func (runner terminalRunner) IsRunning(terminalID string) bool {
	description, err := runner.manager.Describe(terminalID)
	return err == nil && description.Running
}

func (runner terminalRunner) Exited(terminalID string) (<-chan struct{}, error) {
	return runner.manager.Exited(terminalID)
}

// branchReader reads the branch a worktree has checked out.
// hookInterpreters run the worktree hooks with the interpreters of the
// scripts.
type hookInterpreters struct{ runtimeDirectory string }

func (interpreters hookInterpreters) Command(interpreter string, name string, content string) ([]string, error) {
	return scripts.FileCommand(interpreters.runtimeDirectory, interpreter, name, content)
}

// runInterpreters write the script of a run where its sandbox may read it.
type runInterpreters struct {
	runtimeDirectory string
}

func (interpreters runInterpreters) Command(directory string, interpreter string, name string, content string) ([]string, error) {
	if directory == "" {
		directory = interpreters.runtimeDirectory
	}
	return scripts.FileCommand(directory, interpreter, name, content)
}

type branchReader struct{}

func (branchReader) CurrentBranch(worktreePath string) (string, error) {
	return worktrees.CurrentBranch(worktreePath)
}

// issueBriefTimeout bounds the reading of a tracker issue, which a new task
// waits for before starting its agent.
const issueBriefTimeout = 10 * time.Second

// trackerIssues briefs agents from the connected issue trackers. Linear holds
// the keys of its teams; Jira the others, with Linear as a fallback when Jira
// does not know the key.
type trackerIssues struct {
	jira   *jira.Service
	linear *linear.Service
}

func (issues trackerIssues) IssueBrief(key string) (string, error) {
	jiraConfiguration, jiraErr := issues.jira.Configuration()
	jiraConnected := jiraErr == nil && jiraConfiguration.Connected()
	linearConfiguration, linearErr := issues.linear.Configuration()
	linearConnected := linearErr == nil && linearConfiguration.Connected()

	readFromLinear := func() (string, error) {
		issue, err := issues.linear.Issue(key)
		return issue.Brief, err
	}
	switch {
	case linearConnected && issues.linear.Handles(key):
		return withinIssueBriefTimeout(readFromLinear)
	case jiraConnected:
		return withinIssueBriefTimeout(func() (string, error) {
			issue, err := issues.jira.Issue(key)
			if failures.Is(err, failures.KindNotFound) && linearConnected {
				return readFromLinear()
			}
			return issue.Brief, err
		})
	case linearConnected:
		return withinIssueBriefTimeout(readFromLinear)
	default:
		return "", errTrackerNotConnected
	}
}

// withinIssueBriefTimeout gives up on a tracker that answers too slowly.
func withinIssueBriefTimeout(read func() (string, error)) (string, error) {
	type result struct {
		brief string
		err   error
	}
	done := make(chan result, 1)
	go func() {
		brief, err := read()
		done <- result{brief: brief, err: err}
	}()
	select {
	case outcome := <-done:
		return outcome.brief, outcome.err
	case <-time.After(issueBriefTimeout):
		return "", errTrackerTimeout
	}
}

var (
	errTrackerNotConnected = errors.New("no issue tracker is connected")
	errTrackerTimeout      = errors.New("the issue tracker did not answer in time")
)
