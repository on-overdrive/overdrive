package terminalhost

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

const (
	replyTimeout = 10 * time.Second
	// outputQueueLength is how many chunks of one process wait to be read
	// before the host is slowed down.
	outputQueueLength = 256
	// lostExitCode is the exit code of a process whose host went away.
	lostExitCode = -1
)

var (
	errHostGone = errors.New("the terminal host stopped")
	// errHostCannotConfine is told to the user, as the agent does not start.
	errHostCannotConfine = errors.New("the terminals still run in an earlier version of Overdrive, which has no sandbox: quit Overdrive and open it again")
)

// client spawns processes in a host, over one connection.
type client struct {
	connection net.Conn
	decoder    *json.Decoder

	sending sync.Mutex
	encoder *json.Encoder

	mutex     sync.Mutex
	next      uint64
	processes map[uint64]*remoteProcess
	replies   map[uint64]chan message
	gone      chan struct{}
	// confines tells that the host confines the processes asked to be.
	confines bool
	// detaching keeps the processes alive when the connection closes.
	detaching bool
	// attached are the processes the host already had.
	attached []Attached
}

// connect greets the host behind a connection and returns its client.
func connect(connection net.Conn) (*client, error) {
	host := &client{
		connection: connection,
		decoder:    json.NewDecoder(connection),
		encoder:    json.NewEncoder(connection),
		processes:  map[uint64]*remoteProcess{},
		replies:    map[uint64]chan message{},
		gone:       make(chan struct{}),
	}
	if err := connection.SetDeadline(time.Now().Add(replyTimeout)); err != nil {
		return nil, err
	}
	if err := host.send(message{Kind: kindHello, Version: protocolVersion}); err != nil {
		return nil, fmt.Errorf("greeting the terminal host: %w", err)
	}
	var welcome message
	if err := host.decoder.Decode(&welcome); err != nil {
		return nil, fmt.Errorf("greeting the terminal host: %w", err)
	}
	if welcome.Kind != kindWelcome || welcome.Version != protocolVersion {
		return nil, fmt.Errorf("the terminal host speaks protocol %d, not %d", welcome.Version, protocolVersion)
	}
	if err := connection.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	host.confines = welcome.Confines
	for _, kept := range welcome.Processes {
		host.adopt(kept)
	}
	go host.receive()
	return host, nil
}

func (host *client) alive() bool {
	select {
	case <-host.gone:
		return false
	default:
		return true
	}
}

func (host *client) send(sent message) error {
	host.sending.Lock()
	defer host.sending.Unlock()
	return host.encoder.Encode(sent)
}

func (host *client) receive() {
	for {
		var received message
		if err := host.decoder.Decode(&received); err != nil {
			host.lose()
			return
		}
		host.mutex.Lock()
		process := host.processes[received.Process]
		reply := host.replies[received.Request]
		if received.Kind == kindReply {
			delete(host.replies, received.Request)
		}
		if received.Kind == kindExit {
			delete(host.processes, received.Process)
		}
		host.mutex.Unlock()

		switch {
		case received.Kind == kindReply && reply != nil:
			reply <- received
		case received.Kind == kindOutput && process != nil:
			process.output <- received.Data
		case received.Kind == kindExit && process != nil:
			process.end(received.ExitCode)
		}
	}
}

func (host *client) newProcess(identifier uint64) *remoteProcess {
	return &remoteProcess{
		host:       host,
		identifier: identifier,
		output:     make(chan []byte, outputQueueLength),
		exited:     make(chan struct{}),
	}
}

// adopt registers a process found in the host, before its output is read.
func (host *client) adopt(kept keptProcess) {
	process := host.newProcess(kept.Process)
	host.next = max(host.next, kept.Process)
	if kept.Exited {
		process.end(kept.ExitCode)
	} else {
		host.processes[kept.Process] = process
	}
	host.attached = append(host.attached, Attached{Process: process, Label: kept.Label, History: kept.History})
}

// running reports whether the host has a process that still runs.
func (host *client) running() bool {
	host.mutex.Lock()
	defer host.mutex.Unlock()
	return len(host.processes) > 0
}

// detach asks the host to keep the processes, then leaves it.
func (host *client) detach() ([]Process, error) {
	host.mutex.Lock()
	host.detaching = true
	host.mutex.Unlock()
	if _, err := host.request(message{Kind: kindDetach}); err != nil {
		host.mutex.Lock()
		host.detaching = false
		host.mutex.Unlock()
		return nil, err
	}
	host.mutex.Lock()
	kept := make([]Process, 0, len(host.processes))
	for _, process := range host.processes {
		kept = append(kept, process)
	}
	host.mutex.Unlock()
	_ = host.connection.Close()
	return kept, nil
}

// lose ends every process when the connection breaks.
func (host *client) lose() {
	host.mutex.Lock()
	var processes map[uint64]*remoteProcess
	if !host.detaching {
		processes = host.processes
		host.processes = map[uint64]*remoteProcess{}
	}
	close(host.gone)
	host.mutex.Unlock()
	_ = host.connection.Close()
	for _, process := range processes {
		process.end(lostExitCode)
	}
}

// request sends a message and waits for its reply.
func (host *client) request(sent message) (message, error) {
	reply := make(chan message, 1)
	host.mutex.Lock()
	host.next++
	sent.Request = host.next
	host.replies[sent.Request] = reply
	host.mutex.Unlock()
	defer func() {
		host.mutex.Lock()
		delete(host.replies, sent.Request)
		host.mutex.Unlock()
	}()

	if err := host.send(sent); err != nil {
		return message{}, fmt.Errorf("reaching the terminal host: %w", err)
	}
	select {
	case received := <-reply:
		return received, nil
	case <-host.gone:
		return message{}, errHostGone
	case <-time.After(replyTimeout):
		return message{}, errors.New("the terminal host does not answer")
	}
}

// Spawn implements Spawner.
func (host *client) Spawn(specification Specification) (Process, error) {
	if specification.Confinement != nil && !host.confines {
		return nil, errHostCannotConfine
	}
	if specification.Confinement != nil {
		// Here rather than in the host, which answers one message at a time.
		if err := specification.Confinement.Open(); err != nil {
			return nil, fmt.Errorf("preparing the sandbox: %w", err)
		}
	}
	host.mutex.Lock()
	if !host.alive() {
		host.mutex.Unlock()
		return nil, errHostGone
	}
	host.next++
	process := host.newProcess(host.next)
	host.processes[process.identifier] = process
	host.mutex.Unlock()

	reply, err := host.request(message{Kind: kindSpawn, Process: process.identifier, Specification: &specification})
	if err == nil && reply.Error != "" {
		err = errors.New(reply.Error)
	}
	if err != nil {
		process.Close()
		host.mutex.Lock()
		delete(host.processes, process.identifier)
		host.mutex.Unlock()
		return nil, err
	}
	return process, nil
}

// Outlives reports whether a process runs in a host, which can keep it while
// the application restarts.
func Outlives(process Process) bool {
	_, remote := process.(*remoteProcess)
	return remote
}

// remoteProcess is a process running in the host.
type remoteProcess struct {
	host       *client
	identifier uint64
	output     chan []byte
	// pending is the part of a chunk Read had no room for.
	pending []byte

	exited   chan struct{}
	exitOnce sync.Once
	exitCode int

	closeOnce sync.Once
}

func (process *remoteProcess) end(exitCode int) {
	process.exitOnce.Do(func() {
		process.exitCode = exitCode
		close(process.exited)
	})
}

// Read is called by one goroutine. The output received before the end of the
// process is all returned before io.EOF.
func (process *remoteProcess) Read(buffer []byte) (int, error) {
	if len(process.pending) == 0 {
		select {
		case process.pending = <-process.output:
		case <-process.exited:
			select {
			case process.pending = <-process.output:
			default:
				return 0, io.EOF
			}
		}
	}
	count := copy(buffer, process.pending)
	process.pending = process.pending[count:]
	return count, nil
}

func (process *remoteProcess) Write(data []byte) error {
	return process.host.send(message{Kind: kindWrite, Process: process.identifier, Data: data})
}

func (process *remoteProcess) Resize(columns int, rows int) error {
	return process.host.send(message{Kind: kindResize, Process: process.identifier, Columns: columns, Rows: rows})
}

func (process *remoteProcess) ForegroundArguments() []string {
	reply, err := process.host.request(message{Kind: kindForeground, Process: process.identifier})
	if err != nil {
		return nil
	}
	return reply.Arguments
}

func (process *remoteProcess) Wait() int {
	<-process.exited
	return process.exitCode
}

// Close asks the host to stop the process; its exit still arrives.
func (process *remoteProcess) Close() {
	process.closeOnce.Do(func() {
		_ = process.host.send(message{Kind: kindClose, Process: process.identifier})
	})
}
