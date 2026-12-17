package sshconnections

import (
	"context"
	"net"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// Waiting for ssh to listen on the local port of a new tunnel.
const (
	tunnelReadyTimeout   = 20 * time.Second
	tunnelReadyPollDelay = 100 * time.Millisecond
)

// Tunnels runs the ssh processes forwarding ports, one per tunnel.
type Tunnels struct {
	publisher eventbus.Publisher

	mutex sync.Mutex
	open  map[string]*openTunnel
}

type openTunnel struct {
	tunnel Tunnel
	cancel context.CancelFunc
	ended  chan struct{}
}

// NewTunnels returns no tunnel open.
func NewTunnels(publisher eventbus.Publisher) *Tunnels {
	return &Tunnels{publisher: publisher, open: map[string]*openTunnel{}}
}

// Open forwards the remote port to a free port of the loopback interface and
// returns once ssh listens on it. The variables are added to those of ssh.
func (tunnels *Tunnels) Open(connection Connection, environment map[string]string, taskID string, remoteHost string, remotePort int) (Tunnel, error) {
	localPort, err := freeLocalPort()
	if err != nil {
		return Tunnel{}, err
	}
	operationContext, cancel := context.WithCancel(context.Background())
	arguments := forwardArguments(connection, localPort, remoteHost, remotePort)
	command := exec.CommandContext(operationContext, arguments[0], arguments[1:]...)
	command.Env = extendedEnvironment(environment)
	process.HideConsoleWindow(command)
	errorOutput := &boundedBuffer{limit: maximumStreamSize}
	command.Stderr = errorOutput
	if err := command.Start(); err != nil {
		cancel()
		return Tunnel{}, failures.Wrap(failures.KindExecutableMissing, "could not run ssh", err)
	}

	opened := &openTunnel{
		tunnel: Tunnel{
			ID:             domain.NewIdentifier(),
			ConnectionID:   connection.ID,
			ConnectionName: connection.Name,
			TaskID:         taskID,
			LocalPort:      localPort,
			RemoteHost:     remoteHost,
			RemotePort:     remotePort,
			StartedAt:      time.Now(),
		},
		cancel: cancel,
		ended:  make(chan struct{}),
	}
	go func() {
		_ = command.Wait()
		close(opened.ended)
		tunnels.remove(opened.tunnel.ID)
	}()

	if err := waitUntilListening(localPort, opened.ended); err != nil {
		cancel()
		<-opened.ended
		message := strings.TrimSpace(errorOutput.String())
		if message == "" {
			message = err.Error()
		}
		return Tunnel{}, failures.New(failures.KindInvalidInput, "could not forward the port: "+message)
	}
	tunnels.mutex.Lock()
	tunnels.open[opened.tunnel.ID] = opened
	tunnels.mutex.Unlock()
	// ssh may have ended between listening and the tunnel being recorded.
	select {
	case <-opened.ended:
		tunnels.remove(opened.tunnel.ID)
		return Tunnel{}, failures.New(failures.KindInvalidInput, "could not forward the port: ssh ended")
	default:
	}
	tunnels.publisher.Publish(domain.EventSSHTunnelsChanged, domain.SSHTunnelsChangedEvent{})
	return opened.tunnel, nil
}

// List returns the open tunnels, the oldest first.
func (tunnels *Tunnels) List() []Tunnel {
	tunnels.mutex.Lock()
	defer tunnels.mutex.Unlock()
	listed := make([]Tunnel, 0, len(tunnels.open))
	for _, opened := range tunnels.open {
		listed = append(listed, opened.tunnel)
	}
	slices.SortFunc(listed, func(first Tunnel, second Tunnel) int {
		return first.StartedAt.Compare(second.StartedAt)
	})
	return listed
}

// Find returns an open tunnel.
func (tunnels *Tunnels) Find(tunnelID string) (Tunnel, bool) {
	tunnels.mutex.Lock()
	defer tunnels.mutex.Unlock()
	opened, found := tunnels.open[tunnelID]
	if !found {
		return Tunnel{}, false
	}
	return opened.tunnel, true
}

// Close ends a tunnel; an unknown one is already closed.
func (tunnels *Tunnels) Close(tunnelID string) {
	tunnels.mutex.Lock()
	opened, found := tunnels.open[tunnelID]
	tunnels.mutex.Unlock()
	if found {
		opened.cancel()
		<-opened.ended
	}
}

// CloseTask ends the tunnels a task opened.
func (tunnels *Tunnels) CloseTask(taskID string) {
	for _, tunnel := range tunnels.List() {
		if tunnel.TaskID == taskID {
			tunnels.Close(tunnel.ID)
		}
	}
}

// CloseAll ends every tunnel, when the application quits.
func (tunnels *Tunnels) CloseAll() {
	for _, tunnel := range tunnels.List() {
		tunnels.Close(tunnel.ID)
	}
}

func (tunnels *Tunnels) remove(tunnelID string) {
	tunnels.mutex.Lock()
	_, found := tunnels.open[tunnelID]
	delete(tunnels.open, tunnelID)
	tunnels.mutex.Unlock()
	if found {
		tunnels.publisher.Publish(domain.EventSSHTunnelsChanged, domain.SSHTunnelsChangedEvent{})
	}
}

// freeLocalPort asks the system for a port of the loopback interface nobody
// listens on.
func freeLocalPort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, failures.Wrap(failures.KindConflict, "no local port is free", err)
	}
	defer func() { _ = listener.Close() }()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// waitUntilListening returns once something listens on the port. It tries
// to listen there itself rather than connect, so the remote service sees no
// connection.
func waitUntilListening(port int, ended <-chan struct{}) error {
	address := "127.0.0.1:" + strconv.Itoa(port)
	deadline := time.Now().Add(tunnelReadyTimeout)
	for time.Now().Before(deadline) {
		select {
		case <-ended:
			return failures.New(failures.KindInvalidInput, "ssh ended")
		default:
		}
		listener, err := net.Listen("tcp", address)
		if err != nil {
			return nil
		}
		_ = listener.Close()
		time.Sleep(tunnelReadyPollDelay)
	}
	return failures.New(failures.KindInvalidInput, "ssh did not open the port in time")
}
