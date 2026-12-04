package app

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/sshconnections"
	"github.com/overdrive-app/overdrive/src/features/tasks"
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
