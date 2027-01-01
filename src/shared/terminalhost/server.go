package terminalhost

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	// connectionTimeout ends a host nobody connected to.
	connectionTimeout = 30 * time.Second
	// reattachTimeout is how long processes wait for the next application.
	reattachTimeout = 5 * time.Minute
	readBufferSize  = 32 * 1024
	// historyCapacity is how much output of each process is given back to the
	// application that reattaches.
	historyCapacity = 1024 * 1024
	// inputQueueLength lets a process that does not read its input hold up
	// only its own terminal.
	inputQueueLength = 256
)

// Serve runs a host listening on a Unix socket, for one application at a
// time. Every process stops when that application goes away, unless it
// detached first: the host then waits for the next one.
func Serve(socketPath string) error {
	return serve(socketPath, Local{}, reattachTimeout)
}

func serve(socketPath string, spawner Spawner, patience time.Duration) error {
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socketPath, Net: "unix"})
	if err != nil {
		return fmt.Errorf("listening on %s: %w", socketPath, err)
	}
	// Closing removes the socket; its directory goes once empty.
	defer func() {
		_ = listener.Close()
		_ = os.Remove(filepath.Dir(socketPath))
	}()

	host := &server{spawner: spawner, processes: map[uint64]*hosted{}}
	defer host.closeAll()

	wait := connectionTimeout
	var deadline time.Time
	for {
		if deadline.IsZero() {
			deadline = time.Now().Add(wait)
		}
		if err := listener.SetDeadline(deadline); err != nil {
			return err
		}
		connection, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("waiting for the application: %w", err)
		}
		attached, err := host.serveConnection(connection)
		_ = connection.Close()
		if !host.detached {
			return err
		}
		// A connection that never greeted does not extend the wait.
		if attached {
			wait, deadline = patience, time.Time{}
		}
	}
}

type server struct {
	spawner Spawner
	// detached is set while the processes outlive the application; only the
	// goroutine serving connections uses it.
	detached bool

	// sending orders what is sent and what is remembered, so an application
	// reattaching misses and repeats nothing.
	sending sync.Mutex
	// encoder is nil while no application listens.
	encoder *json.Encoder

	mutex     sync.Mutex
	processes map[uint64]*hosted
}

type hosted struct {
	process Process
	label   []byte
	input   chan []byte

	// Guarded by server.sending.
	history  []byte
	exited   bool
	exitCode int
}

func (process *hosted) remember(chunk []byte) {
	process.history = append(process.history, chunk...)
	if overflow := len(process.history) - historyCapacity; overflow > 0 {
		process.history = append(process.history[:0], process.history[overflow:]...)
	}
}

// serveConnection serves one application until it disconnects, and reports
// whether it greeted.
func (host *server) serveConnection(connection net.Conn) (bool, error) {
	decoder := json.NewDecoder(connection)
	var hello message
	if err := decoder.Decode(&hello); err != nil || hello.Kind != kindHello {
		return false, errors.New("the connection did not greet")
	}
	encoder := json.NewEncoder(connection)
	if hello.Version != protocolVersion {
		_ = encoder.Encode(message{Kind: kindWelcome, Version: protocolVersion})
		// That application cannot use the processes: they stop now.
		host.detached = false
		return false, errors.New("the application speaks another protocol")
	}
	host.welcome(encoder)
	host.detached = false
	defer host.stopSending()
	for {
		var received message
		if err := decoder.Decode(&received); err != nil {
			// The application quit, or died.
			return true, nil
		}
		host.handle(received)
	}
}

// welcome greets an application with the processes left to it, then sends it
// everything that follows.
func (host *server) welcome(encoder *json.Encoder) {
	host.sending.Lock()
	defer host.sending.Unlock()
	host.mutex.Lock()
	kept := make([]keptProcess, 0, len(host.processes))
	for identifier, process := range host.processes {
		kept = append(kept, keptProcess{
			Process: identifier, Label: process.label, History: process.history,
			Exited: process.exited, ExitCode: process.exitCode,
		})
		if process.exited {
			delete(host.processes, identifier)
		}
	}
	host.mutex.Unlock()
	host.encoder = encoder
	host.sendLocked(message{Kind: kindWelcome, Version: protocolVersion, Confines: true, Processes: kept})
}

func (host *server) stopSending() {
	host.sending.Lock()
	defer host.sending.Unlock()
	host.encoder = nil
}

// send drops failures: a broken connection also ends the reading loop.
func (host *server) send(sent message) {
	host.sending.Lock()
	defer host.sending.Unlock()
	host.sendLocked(sent)
}

func (host *server) sendLocked(sent message) {
	if host.encoder != nil {
		_ = host.encoder.Encode(sent)
	}
}

// detach keeps the processes: the reply is the last thing sent.
func (host *server) detach(request uint64) {
	host.sending.Lock()
	defer host.sending.Unlock()
	host.detached = true
	host.sendLocked(message{Kind: kindReply, Request: request})
	host.encoder = nil
}

func (host *server) handle(received message) {
	switch received.Kind {
	case kindSpawn:
		host.spawn(received)
		return
	case kindDetach:
		host.detach(received.Request)
		return
	}
	host.mutex.Lock()
	target := host.processes[received.Process]
	host.mutex.Unlock()

	switch received.Kind {
	case kindForeground:
		reply := message{Kind: kindReply, Request: received.Request}
		if target != nil {
			reply.Arguments = target.process.ForegroundArguments()
		}
		host.send(reply)
	case kindWrite:
		if target != nil {
			select {
			case target.input <- received.Data:
			default:
				// The process stopped reading long ago; the input is lost.
			}
		}
	case kindResize:
		if target != nil {
			_ = target.process.Resize(received.Columns, received.Rows)
		}
	case kindClose:
		if target != nil {
			target.process.Close()
		}
	}
}

func (host *server) spawn(received message) {
	reply := message{Kind: kindReply, Request: received.Request}
	if received.Specification == nil {
		reply.Error = "nothing to start"
		host.send(reply)
		return
	}
	process, err := host.spawner.Spawn(*received.Specification)
	if err != nil {
		reply.Error = err.Error()
		host.send(reply)
		return
	}
	started := &hosted{process: process, label: received.Specification.Label, input: make(chan []byte, inputQueueLength)}
	host.mutex.Lock()
	host.processes[received.Process] = started
	host.mutex.Unlock()
	// The reply goes first, so the output never precedes it.
	host.send(reply)

	done := make(chan struct{})
	go started.feed(done)
	go host.pump(received.Process, started, done)
}

func (process *hosted) feed(done <-chan struct{}) {
	for {
		select {
		case data := <-process.input:
			_ = process.process.Write(data)
		case <-done:
			return
		}
	}
}

func (host *server) pump(identifier uint64, started *hosted, done chan<- struct{}) {
	buffer := make([]byte, readBufferSize)
	for {
		count, err := started.process.Read(buffer)
		if count > 0 {
			host.sending.Lock()
			started.remember(buffer[:count])
			host.sendLocked(message{Kind: kindOutput, Process: identifier, Data: buffer[:count]})
			host.sending.Unlock()
		}
		if err != nil {
			break
		}
	}
	code := started.process.Wait()
	close(done)

	host.sending.Lock()
	defer host.sending.Unlock()
	started.exited, started.exitCode = true, code
	// Without an application to tell, the exit waits for the next one.
	if host.encoder == nil {
		return
	}
	host.mutex.Lock()
	delete(host.processes, identifier)
	host.mutex.Unlock()
	host.sendLocked(message{Kind: kindExit, Process: identifier, ExitCode: code})
}

func (host *server) closeAll() {
	host.mutex.Lock()
	defer host.mutex.Unlock()
	for _, started := range host.processes {
		started.process.Close()
	}
}
