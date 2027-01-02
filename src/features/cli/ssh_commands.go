package cli

import (
	"path/filepath"
	"slices"
	"strings"
)

// commandSeparator ends the options of `ssh run` and `app run`; what follows
// is the command to run.
const commandSeparator = "--"

func (operation *commands) listSSHConnections(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	return operation.ports.SSH.List()
}

func (operation *commands) runOverSSH(current *call) (any, error) {
	remoteCommand := current.takeCommand()
	reason := current.flags.String("reason", "", "")
	timeout := current.flags.Duration("timeout", 0, "")
	maximumPositionals := 2
	if remoteCommand != "" {
		maximumPositionals = 1
	}
	if err := current.parse(maximumPositionals); err != nil {
		return nil, err
	}
	if remoteCommand == "" {
		remoteCommand = current.text(current.positional(1))
	}
	request, err := sshRequest(current, *reason, "ssh run CONNECTION -- COMMAND")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(remoteCommand) == "" {
		return nil, usage("ssh run: give the command after --")
	}
	return operation.ports.SSH.Run(current.operationContext, request, remoteCommand, *timeout)
}

// takeCommand removes what follows the separator from the arguments and
// returns it, empty without a separator.
func (current *call) takeCommand() string {
	return strings.Join(current.takeCommandWords(), " ")
}

// takeCommandWords removes what follows the separator from the arguments and
// returns each word of it.
func (current *call) takeCommandWords() []string {
	separator := slices.Index(current.remaining, commandSeparator)
	if separator < 0 {
		return nil
	}
	words := current.remaining[separator+1:]
	current.remaining = current.remaining[:separator]
	return words
}

func (operation *commands) uploadOverSSH(current *call) (any, error) {
	reason := current.flags.String("reason", "", "")
	if err := current.parse(3); err != nil {
		return nil, err
	}
	request, err := sshRequest(current, *reason, "ssh upload CONNECTION LOCAL REMOTE")
	if err != nil {
		return nil, err
	}
	localPath, remotePath := current.positional(1), current.positional(2)
	if localPath == "" || remotePath == "" {
		return nil, usage("ssh upload CONNECTION LOCAL REMOTE")
	}
	return operation.ports.SSH.Upload(current.operationContext, request, absolute(current, localPath), remotePath)
}

func (operation *commands) downloadOverSSH(current *call) (any, error) {
	reason := current.flags.String("reason", "", "")
	if err := current.parse(3); err != nil {
		return nil, err
	}
	request, err := sshRequest(current, *reason, "ssh download CONNECTION REMOTE LOCAL")
	if err != nil {
		return nil, err
	}
	remotePath, localPath := current.positional(1), current.positional(2)
	if localPath == "" || remotePath == "" {
		return nil, usage("ssh download CONNECTION REMOTE LOCAL")
	}
	return operation.ports.SSH.Download(current.operationContext, request, remotePath, absolute(current, localPath))
}

func (operation *commands) forwardOverSSH(current *call) (any, error) {
	reason := current.flags.String("reason", "", "")
	remoteHost := current.flags.String("remote-host", "", "")
	remotePort := current.flags.Int("remote-port", 0, "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	request, err := sshRequest(current, *reason, "ssh forward CONNECTION --remote-port PORT")
	if err != nil {
		return nil, err
	}
	if *remotePort == 0 {
		return nil, usage("ssh forward: give --remote-port")
	}
	return operation.ports.SSH.Forward(current.operationContext, request, *remoteHost, *remotePort)
}

func (operation *commands) listSSHTunnels(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	if current.invocation.TaskID == "" {
		return nil, usage("ssh tunnels: run it from the agent of a task")
	}
	return operation.ports.SSH.Tunnels(current.invocation.TaskID), nil
}

func (operation *commands) closeSSHTunnel(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	if current.invocation.TaskID == "" || current.positional(0) == "" {
		return nil, usage("ssh close-tunnel TUNNEL, from the agent of a task")
	}
	if err := operation.ports.SSH.CloseTunnel(current.invocation.TaskID, current.positional(0)); err != nil {
		return nil, err
	}
	return done{OK: true}, nil
}

// sshRequest names the connection and the task asking for it; only the agent
// of a task can ask.
func sshRequest(current *call, reason string, form string) (SSHRequest, error) {
	if current.positional(0) == "" {
		return SSHRequest{}, usage(form)
	}
	if err := requireProof(current); err != nil {
		return SSHRequest{}, err
	}
	if current.invocation.TaskID == "" {
		return SSHRequest{}, usage(current.name + ": run it from the agent of a task")
	}
	return SSHRequest{TaskID: current.invocation.TaskID, Connection: current.positional(0), Reason: reason}, nil
}

func absolute(current *call, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(current.invocation.WorkingDirectory, path)
}
