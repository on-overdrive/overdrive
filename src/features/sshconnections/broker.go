package sshconnections

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// defaultRemoteHost is where a forwarded port is, seen from the host, when
// the agent names no other machine.
const defaultRemoteHost = "localhost"

// Broker carries out what agents ask of the connections, each action once
// the user allowed it. The command line and the MCP server reach it.
type Broker struct {
	connections *Repository
	gatekeeper  *Gatekeeper
	tunnels     *Tunnels
	tasks       Tasks
	passwords   *Passwords
}

// NewBroker returns the broker of the agents' requests.
func NewBroker(connections *Repository, gatekeeper *Gatekeeper, tunnels *Tunnels, tasks Tasks, passwords *Passwords) *Broker {
	return &Broker{connections: connections, gatekeeper: gatekeeper, tunnels: tunnels, tasks: tasks, passwords: passwords}
}

// Connections lists the connections an agent can ask for.
func (broker *Broker) Connections() ([]ConnectionSummary, error) {
	connections, err := broker.connections.List()
	if err != nil {
		return nil, err
	}
	summaries := make([]ConnectionSummary, len(connections))
	for index, connection := range connections {
		summaries[index] = ConnectionSummary{Name: connection.Name, Description: connection.Description}
	}
	return summaries, nil
}

// Run runs a command on the host of the connection.
func (broker *Broker) Run(ctx context.Context, taskID string, name string, command string, reason string, timeout time.Duration) (CommandResult, error) {
	if strings.TrimSpace(command) == "" {
		return CommandResult{}, failures.New(failures.KindInvalidInput, "give the command to run")
	}
	access, err := broker.authorize(ctx, taskID, name, ActionRun, command, reason)
	if err != nil {
		return CommandResult{}, err
	}
	defer access.release()
	return execute(ctx, runArguments(access.connection, command), access.environment, boundedTimeout(timeout, defaultCommandTimeout))
}

// Upload copies a file or folder of the worktree of the task to the host.
func (broker *Broker) Upload(ctx context.Context, taskID string, name string, localPath string, remotePath string, reason string) (CommandResult, error) {
	if strings.TrimSpace(remotePath) == "" {
		return CommandResult{}, failures.New(failures.KindInvalidInput, "give the remote path")
	}
	task, err := broker.tasks.Find(taskID)
	if err != nil {
		return CommandResult{}, err
	}
	source, err := insideWorktree(task.WorktreePath, localPath)
	if err != nil {
		return CommandResult{}, err
	}
	access, err := broker.authorize(ctx, taskID, name, ActionUpload, localPath+" → "+remotePath, reason)
	if err != nil {
		return CommandResult{}, err
	}
	defer access.release()
	return execute(ctx, uploadArguments(access.connection, source, remotePath), access.environment, defaultCopyTimeout)
}

// Download copies a file or folder of the host into the worktree of the task.
func (broker *Broker) Download(ctx context.Context, taskID string, name string, remotePath string, localPath string, reason string) (CommandResult, error) {
	if strings.TrimSpace(remotePath) == "" {
		return CommandResult{}, failures.New(failures.KindInvalidInput, "give the remote path")
	}
	task, err := broker.tasks.Find(taskID)
	if err != nil {
		return CommandResult{}, err
	}
	target, err := insideWorktree(task.WorktreePath, localPath)
	if err != nil {
		return CommandResult{}, err
	}
	access, err := broker.authorize(ctx, taskID, name, ActionDownload, remotePath+" → "+localPath, reason)
	if err != nil {
		return CommandResult{}, err
	}
	defer access.release()
	// scp creates the file, not the folders above it.
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return CommandResult{}, failures.Wrap(failures.KindInvalidInput, "could not create the folder of "+localPath, err)
	}
	return execute(ctx, downloadArguments(access.connection, remotePath, target), access.environment, defaultCopyTimeout)
}

// Forward forwards a port the host reaches to a local port, until the task
// closes it or ends.
func (broker *Broker) Forward(ctx context.Context, taskID string, name string, remoteHost string, remotePort int, reason string) (Tunnel, error) {
	if remotePort <= 0 || remotePort > maximumPort {
		return Tunnel{}, failures.New(failures.KindInvalidInput, "give the remote port, from 1 to 65535")
	}
	remoteHost = strings.TrimSpace(remoteHost)
	if remoteHost == "" {
		remoteHost = defaultRemoteHost
	}
	if strings.ContainsAny(remoteHost, " /") {
		return Tunnel{}, failures.New(failures.KindInvalidInput, remoteHost+" is not a host name")
	}
	detail := remoteHost + ":" + strconv.Itoa(remotePort)
	access, err := broker.authorize(ctx, taskID, name, ActionForward, detail, reason)
	if err != nil {
		return Tunnel{}, err
	}
	defer access.release()
	return broker.tunnels.Open(access.connection, access.environment, access.task.ID, remoteHost, remotePort)
}

// Tunnels lists the tunnels the task opened.
func (broker *Broker) Tunnels(taskID string) []Tunnel {
	tunnels := []Tunnel{}
	for _, tunnel := range broker.tunnels.List() {
		if tunnel.TaskID == taskID {
			tunnels = append(tunnels, tunnel)
		}
	}
	return tunnels
}

// CloseTunnel closes a tunnel the task opened.
func (broker *Broker) CloseTunnel(taskID string, tunnelID string) error {
	tunnel, found := broker.tunnels.Find(tunnelID)
	if !found || tunnel.TaskID != taskID {
		return failures.New(failures.KindNotFound, "no tunnel "+tunnelID+" open for this task")
	}
	broker.tunnels.Close(tunnelID)
	return nil
}

// access is an action the user allowed, ready to run.
type access struct {
	connection Connection
	task       Task
	// environment lets ssh ask for the password, when there is one.
	environment map[string]string
	// release removes the password handed to ssh.
	release func()
}

func (broker *Broker) authorize(ctx context.Context, taskID string, name string, action Action, detail string, reason string) (access, error) {
	if taskID == "" {
		return access{}, failures.New(failures.KindInvalidInput, "only the agent of a task can use an SSH connection")
	}
	task, err := broker.tasks.Find(taskID)
	if err != nil {
		return access{}, err
	}
	connection, err := broker.connections.FindByName(name)
	if err != nil {
		return access{}, err
	}
	password, err := broker.gatekeeper.Authorize(ctx, AccessRequest{
		ConnectionID:   connection.ID,
		ConnectionName: connection.Name,
		TaskID:         task.ID,
		TaskTitle:      task.Title,
		ProjectID:      task.ProjectID,
		Action:         action,
		Detail:         detail,
		Reason:         strings.TrimSpace(reason),
		NeedsPassword:  connection.Authentication == AuthenticationAsk,
	})
	if err != nil {
		return access{}, err
	}
	if connection.Authentication == AuthenticationSaved {
		if password, err = broker.passwords.saved(connection); err != nil {
			return access{}, err
		}
	}
	environment, release, err := broker.passwords.handOver(ctx, connection, password)
	if err != nil {
		return access{}, err
	}
	return access{connection: connection, task: task, environment: environment, release: release}, nil
}
