package app

import (
	"context"
	"os"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/sshconnections"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
)

// sshTasks gives the SSH connections the task of an agent.
type sshTasks struct {
	repository *tasks.Repository
}

func (adapter sshTasks) Find(taskID string) (sshconnections.Task, error) {
	task, err := adapter.repository.Find(taskID)
	if err != nil {
		return sshconnections.Task{}, err
	}
	return sshconnections.Task{ID: task.ID, Title: task.Title, ProjectID: task.ProjectID, WorktreePath: task.WorktreePath}, nil
}

// sshProjects names the projects of the grants.
type sshProjects struct {
	repository *projects.Repository
}

func (adapter sshProjects) Name(projectID string) (string, error) {
	project, err := adapter.repository.Find(projectID)
	return project.Name, err
}

// commandLineSSH gives the command line, and through it the MCP server, the
// SSH connections.
type commandLineSSH struct {
	broker *sshconnections.Broker
}

func (adapter commandLineSSH) List() ([]cli.SSHConnection, error) {
	summaries, err := adapter.broker.Connections()
	if err != nil {
		return nil, err
	}
	connections := make([]cli.SSHConnection, len(summaries))
	for index, summary := range summaries {
		connections[index] = cli.SSHConnection{Name: summary.Name, Description: summary.Description}
	}
	return connections, nil
}

func (adapter commandLineSSH) Run(ctx context.Context, request cli.SSHRequest, command string, timeout time.Duration) (cli.SSHCommandResult, error) {
	result, err := adapter.broker.Run(ctx, request.TaskID, request.Connection, command, request.Reason, timeout)
	return commandLineResult(result), err
}

func (adapter commandLineSSH) Upload(ctx context.Context, request cli.SSHRequest, localPath string, remotePath string) (cli.SSHCommandResult, error) {
	result, err := adapter.broker.Upload(ctx, request.TaskID, request.Connection, localPath, remotePath, request.Reason)
	return commandLineResult(result), err
}

func (adapter commandLineSSH) Download(ctx context.Context, request cli.SSHRequest, remotePath string, localPath string) (cli.SSHCommandResult, error) {
	result, err := adapter.broker.Download(ctx, request.TaskID, request.Connection, remotePath, localPath, request.Reason)
	return commandLineResult(result), err
}

func (adapter commandLineSSH) Forward(ctx context.Context, request cli.SSHRequest, remoteHost string, remotePort int) (cli.SSHTunnel, error) {
	tunnel, err := adapter.broker.Forward(ctx, request.TaskID, request.Connection, remoteHost, remotePort, request.Reason)
	return commandLineTunnel(tunnel), err
}

func (adapter commandLineSSH) Tunnels(taskID string) []cli.SSHTunnel {
	tunnels := adapter.broker.Tunnels(taskID)
	listed := make([]cli.SSHTunnel, len(tunnels))
	for index, tunnel := range tunnels {
		listed[index] = commandLineTunnel(tunnel)
	}
	return listed
}

func (adapter commandLineSSH) CloseTunnel(taskID string, tunnelID string) error {
	return adapter.broker.CloseTunnel(taskID, tunnelID)
}

func commandLineResult(result sshconnections.CommandResult) cli.SSHCommandResult {
	return cli.SSHCommandResult{
		Output:    result.Output,
		Errors:    result.Errors,
		ExitCode:  result.ExitCode,
		Truncated: result.Truncated,
		TimedOut:  result.TimedOut,
	}
}

func commandLineTunnel(tunnel sshconnections.Tunnel) cli.SSHTunnel {
	return cli.SSHTunnel{
		ID:         tunnel.ID,
		Connection: tunnel.ConnectionName,
		LocalPort:  tunnel.LocalPort,
		RemoteHost: tunnel.RemoteHost,
		RemotePort: tunnel.RemotePort,
	}
}

// overdriveMCPServerName names the MCP server of Overdrive among those of an
// agent.
const overdriveMCPServerName = "overdrive"

// sshMCPServers gives the agents the MCP server of Overdrive once the user
// saved an SSH connection, the only thing its tools reach: other agents see
// nothing new.
func sshMCPServers(connections *sshconnections.Repository, executable string) func(taskID string) []agents.MCPServer {
	return func(taskID string) []agents.MCPServer {
		saved, err := connections.List()
		if executable == "" || err != nil || len(saved) == 0 {
			return nil
		}
		return []agents.MCPServer{{
			Name:        overdriveMCPServerName,
			Command:     executable,
			Arguments:   []string{cli.MCPCommand},
			Environment: map[string]string{agents.HookTaskIDVariable: taskID},
		}}
	}
}

// sshConnectionNames names the connections in the context of the agents.
type sshConnectionNames struct {
	repository *sshconnections.Repository
}

func (adapter sshConnectionNames) Names() []string {
	connections, err := adapter.repository.List()
	if err != nil {
		return nil
	}
	names := make([]string, len(connections))
	for index, connection := range connections {
		names[index] = connection.Name
	}
	return names
}

// sshTerminals runs the sessions the user opens like global scripts, in the
// scripts panel.
type sshTerminals struct {
	manager *terminals.Manager
}

func (adapter sshTerminals) StartSession(terminalID string, title string, command []string) error {
	home, _ := os.UserHomeDir()
	_, err := adapter.manager.Start(terminals.StartOptions{
		TerminalID:       terminalID,
		Role:             domain.TerminalRoleScript,
		Title:            title,
		Command:          command,
		WorkingDirectory: home,
	})
	return err
}

// updateTerminals starts the terminals agent command lines update in, from
// the home folder, outside any task.
type updateTerminals struct {
	manager *terminals.Manager
}

func (adapter updateTerminals) StartUpdate(terminalID string, title string, command []string) error {
	home, _ := os.UserHomeDir()
	_, err := adapter.manager.Start(terminals.StartOptions{
		TerminalID:       terminalID,
		Role:             domain.TerminalRoleScript,
		Title:            title,
		Command:          command,
		WorkingDirectory: home,
	})
	return err
}
