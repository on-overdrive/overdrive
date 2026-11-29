package terminalhost

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	// connectionTimeout ends a host nobody connected to.
	connectionTimeout = 30 * time.Second
	readBufferSize    = 32 * 1024
	// inputQueueLength lets a process that does not read its input hold up
	// only its own terminal.
	inputQueueLength = 256
)

// Serve runs a host listening on a Unix socket. It serves the one application
// that connects, and stops every process when that application goes away.
func Serve(socketPath string) error {
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socketPath, Net: "unix"})
	if err != nil {
		return fmt.Errorf("listening on %s: %w", socketPath, err)
	}
	if err := listener.SetDeadline(time.Now().Add(connectionTimeout)); err != nil {
		listener.Close()
		return err
	}
	connection, err := listener.Accept()
	// Closing removes the socket: nobody else connects.
	listener.Close()
	if err != nil {
		return fmt.Errorf("waiting for the application: %w", err)
	}
	defer connection.Close()
	return serveConnection(connection, Local{})
}

type server struct {
	spawner Spawner

	sending sync.Mutex
	encoder *json.Encoder

	mutex     sync.Mutex
	processes map[uint64]*hosted
}

type hosted struct {
	process Process
	input   chan []byte
}

func serveConnection(connection net.Conn, spawner Spawner) error {
	host := &server{spawner: spawner, encoder: json.NewEncoder(connection), processes: map[uint64]*hosted{}}
	defer host.closeAll()

	decoder := json.NewDecoder(connection)
	var hello message
	if err := decoder.Decode(&hello); err != nil {
		return fmt.Errorf("reading the greeting: %w", err)
	}
	host.send(message{Kind: kindWelcome, Version: protocolVersion})
	if hello.Kind != kindHello || hello.Version != protocolVersion {
		return errors.New("the application speaks another protocol")
	}
	for {
		var received message
		if err := decoder.Decode(&received); err != nil {
			// The application quit, or died.
			return nil
		}
		host.handle(received)
	}
}

// send drops failures: a broken connection also ends the reading loop.
func (host *server) send(sent message) {
	host.sending.Lock()
	defer host.sending.Unlock()
	_ = host.encoder.Encode(sent)
}

func (host *server) handle(received message) {
	if received.Kind == kindSpawn {
		host.spawn(received)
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
	started := &hosted{process: process, input: make(chan []byte, inputQueueLength)}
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
			host.send(message{Kind: kindOutput, Process: identifier, Data: buffer[:count]})
		}
		if err != nil {
			break
		}
	}
	code := started.process.Wait()
	close(done)
	host.mutex.Lock()
	delete(host.processes, identifier)
	host.mutex.Unlock()
	host.send(message{Kind: kindExit, Process: identifier, ExitCode: code})
}

func (host *server) closeAll() {
	host.mutex.Lock()
	defer host.mutex.Unlock()
	for _, started := range host.processes {
		started.process.Close()
	}
}
