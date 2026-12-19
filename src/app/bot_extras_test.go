package app

import (
	"reflect"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

func TestTheAgentGetsTheServerOfOverdriveThenThoseOfItsTask(t *testing.T) {
	launcher := agentLauncher{mcpServers: overdriveMCPServers("/opt/overdrive")}
	specification := tasks.AgentSpecification{
		TaskID: "task",
		MCPServers: []tasks.MCPServerSpecification{
			{Name: "docs", URL: "https://example.com/mcp", Headers: map[string]string{"Authorization": "token"}, LeftOutTools: []string{"delete"}},
		},
	}

	servers := launcher.mcpServersOf(specification)
	if len(servers) != 2 || servers[0].Name != "overdrive" {
		t.Fatalf("servers = %+v", servers)
	}
	expected := agents.MCPServer{Name: "docs", URL: "https://example.com/mcp", Headers: map[string]string{"Authorization": "token"}, LeftOutTools: []string{"delete"}}
	if !reflect.DeepEqual(servers[1], expected) {
		t.Fatalf("server = %+v, want %+v", servers[1], expected)
	}

	// Turned off, the server of Overdrive goes; those the task asks for stay.
	specification.LeaveOutOverdriveTools = true
	if servers := launcher.mcpServersOf(specification); len(servers) != 1 || servers[0].Name != "docs" {
		t.Fatalf("servers without Overdrive = %+v", servers)
	}
	if servers := launcher.mcpServersOf(tasks.AgentSpecification{LeaveOutOverdriveTools: true}); servers != nil {
		t.Fatalf("servers = %+v, want none", servers)
	}
}
