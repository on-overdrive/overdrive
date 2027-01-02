package cli

import (
	"context"
	"testing"
	"time"
)

type recordedSSH struct {
	SSHConnections
	request    SSHRequest
	command    string
	timeout    time.Duration
	localPath  string
	remotePath string
	remoteHost string
	remotePort int
}

func (fake *recordedSSH) Run(_ context.Context, request SSHRequest, command string, timeout time.Duration) (SSHCommandResult, error) {
	fake.request, fake.command, fake.timeout = request, command, timeout
	return SSHCommandResult{}, nil
}

func (fake *recordedSSH) Upload(_ context.Context, request SSHRequest, localPath string, remotePath string) (SSHCommandResult, error) {
	fake.request, fake.localPath, fake.remotePath = request, localPath, remotePath
	return SSHCommandResult{}, nil
}

func (fake *recordedSSH) Forward(_ context.Context, request SSHRequest, remoteHost string, remotePort int) (SSHTunnel, error) {
	fake.request, fake.remoteHost, fake.remotePort = request, remoteHost, remotePort
	return SSHTunnel{}, nil
}

func runSSH(t *testing.T, taskID string, arguments ...string) (*recordedSSH, error) {
	t.Helper()
	fake := &recordedSSH{}
	operation := newCommands(Ports{Callers: trustingCallers{}, SSH: fake})
	_, err := operation.run(context.Background(), Invocation{
		Arguments:        append([]string{"ssh"}, arguments...),
		WorkingDirectory: "/work/api",
		TaskID:           taskID,
	})
	return fake, err
}

func TestSSHRunTakesTheCommandAfterTheSeparator(t *testing.T) {
	fake, err := runSSH(t, "task", "run", "prod", "--reason", "read the logs", "--timeout", "5m", "--", "tail", "-n", "50", "/var/log/app.log")
	if err != nil {
		t.Fatal(err)
	}
	expected := SSHRequest{TaskID: "task", Connection: "prod", Reason: "read the logs"}
	if fake.request != expected || fake.command != "tail -n 50 /var/log/app.log" || fake.timeout != 5*time.Minute {
		t.Fatalf("recorded %+v", fake)
	}
	fake, err = runSSH(t, "task", "run", "prod", "uptime")
	if err != nil || fake.command != "uptime" {
		t.Fatalf("command as an argument: %+v, %v", fake, err)
	}
}

func TestSSHCommandsNeedATaskAndAConnection(t *testing.T) {
	if _, err := runSSH(t, "", "run", "prod", "--", "uptime"); err == nil {
		t.Fatal("ran outside a task")
	}
	if _, err := runSSH(t, "task", "run", "--", "uptime"); err == nil {
		t.Fatal("ran without a connection")
	}
	if _, err := runSSH(t, "task", "run", "prod"); err == nil {
		t.Fatal("ran without a command")
	}
}

func TestSSHUploadResolvesTheLocalPathFromTheWorkingDirectory(t *testing.T) {
	fake, err := runSSH(t, "task", "upload", "prod", "dist/app.tar", "/srv/app.tar")
	if err != nil || fake.localPath != "/work/api/dist/app.tar" || fake.remotePath != "/srv/app.tar" {
		t.Fatalf("recorded %+v, %v", fake, err)
	}
}

func TestSSHForwardNeedsTheRemotePort(t *testing.T) {
	if _, err := runSSH(t, "task", "forward", "prod"); err == nil {
		t.Fatal("forwarded without a port")
	}
	fake, err := runSSH(t, "task", "forward", "prod", "--remote-port", "5432", "--remote-host", "db.internal")
	if err != nil || fake.remotePort != 5432 || fake.remoteHost != "db.internal" {
		t.Fatalf("recorded %+v, %v", fake, err)
	}
}
