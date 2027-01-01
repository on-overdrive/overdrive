package tasks

import (
	"reflect"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

// recordingAgents keeps what the agents were started with.
type recordingAgents struct {
	fakeAgents
	specifications []AgentSpecification
}

func (agents *recordingAgents) Launch(identifier string, specification AgentSpecification) (AgentCommand, error) {
	agents.specifications = append(agents.specifications, specification)
	return agents.fakeAgents.Launch(identifier, specification)
}

func (agents *recordingAgents) Resume(identifier string, specification AgentSpecification, session string) (AgentCommand, error) {
	agents.specifications = append(agents.specifications, specification)
	return agents.fakeAgents.Resume(identifier, specification, session)
}

// profileContexts names the profile of the context it writes.
type profileContexts struct {
	*fakeContexts
	profiles []string
}

func (contexts *profileContexts) Profile(identifier string) (*domain.ContextProfile, error) {
	return &domain.ContextProfile{Identifier: identifier}, nil
}

func (contexts *profileContexts) WriteContext(_ string, rendering ContextRendering) (string, error) {
	name := ""
	if rendering.Profile != nil {
		name = rendering.Profile.Identifier
	}
	contexts.profiles = append(contexts.profiles, name)
	return "/context.md", nil
}

type fixedExtras struct {
	extras AgentExtras
}

func (source fixedExtras) ExtrasOf(projectID string) (AgentExtras, bool) {
	return source.extras, projectID == "project"
}

func TestAgentsOfAProjectStartWithItsExtras(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	agents := &recordingAgents{}
	contexts := &profileContexts{fakeContexts: &fakeContexts{}}
	server := MCPServerSpecification{Name: "docs", URL: "https://example.com/mcp", LeftOutTools: []string{"delete"}}
	environment.orchestrator.dependencies.Agents = agents
	environment.orchestrator.dependencies.Contexts = contexts
	environment.orchestrator.dependencies.Extras = fixedExtras{extras: AgentExtras{
		Choice:                domain.ModelChoice{Model: "opus", Effort: "high"},
		ContextProfile:        "reviewer",
		MCPServers:            []MCPServerSpecification{server},
		LeftOutOverdriveTools: []string{"app_run"},
	}}
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Bot", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })

	specification := agents.specifications[0]
	if specification.Choice != (domain.ModelChoice{Model: "opus", Effort: "high"}) || specification.Work != domain.AgentWorkBot {
		t.Fatalf("model = %+v for %q work", specification.Choice, specification.Work)
	}
	if !reflect.DeepEqual(specification.MCPServers, []MCPServerSpecification{server}) {
		t.Fatalf("servers = %+v", specification.MCPServers)
	}
	if !reflect.DeepEqual(specification.LeftOutOverdriveTools, []string{"app_run"}) {
		t.Fatalf("left out tools = %v", specification.LeftOutOverdriveTools)
	}
	if contexts.profiles[0] != "reviewer" {
		t.Fatalf("profile = %q", contexts.profiles[0])
	}
}

func TestAProjectWithoutExtrasKeepsItsAgentsAsTheyWere(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	agents := &recordingAgents{}
	environment.orchestrator.dependencies.Agents = agents
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Plain", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) })

	specification := agents.specifications[0]
	if specification.Choice != (domain.ModelChoice{}) || specification.Work != domain.AgentWorkUser || len(specification.MCPServers) != 0 {
		t.Fatalf("specification = %+v", specification)
	}
}
