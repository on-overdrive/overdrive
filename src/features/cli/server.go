package cli

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	tokenByteCount    = 32
	serverReadTimeout = 5 * time.Second
	// announcementInterval is how often the server checks that the command
	// line can still find it.
	announcementInterval = 2 * time.Second
	// announcementTimeout bounds the connection to another instance, which is
	// on this computer.
	announcementTimeout = 500 * time.Millisecond
)

// Server runs the commands sent by the command line. It listens on the
// loopback interface and writes how to reach it, with a random token, to a
// file only the user can read.
type Server struct {
	commands       *commands
	connectionFile string
	token          string
	server         *http.Server
	interval       time.Duration
	stopWatching   context.CancelFunc
	watching       sync.WaitGroup
}

// NewServer returns a server over the ports. Call Start once the application
// runs.
func NewServer(ports Ports, connectionFile string) *Server {
	return &Server{commands: newCommands(ports), connectionFile: connectionFile, interval: announcementInterval}
}

// Start listens on a free loopback port and announces it.
func (server *Server) Start() error {
	tokenBytes := make([]byte, tokenByteCount)
	if _, err := rand.Read(tokenBytes); err != nil {
		return fmt.Errorf("generating the command line token: %w", err)
	}
	server.token = hex.EncodeToString(tokenBytes)

	socket, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listening for the command line: %w", err)
	}
	routes := http.NewServeMux()
	routes.HandleFunc(commandPath, server.handle)
	server.server = &http.Server{Handler: routes, ReadHeaderTimeout: serverReadTimeout}
	go func() { _ = server.server.Serve(socket) }()

	target := connection{URL: "http://" + socket.Addr().String() + commandPath, Token: server.token}
	announcementError := server.announce(target)
	ctx, cancel := context.WithCancel(context.Background())
	server.stopWatching = cancel
	server.watching.Go(func() { server.keepAnnounced(ctx, target) })
	return announcementError
}

// keepAnnounced announces the server again once the instance of the
// application that replaced its announcement is gone. Without it, opening and
// closing a second window would leave the agents unable to reach this one.
func (server *Server) keepAnnounced(ctx context.Context, target connection) {
	ticker := time.NewTicker(server.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			announced, err := readConnection(server.connectionFile)
			if err == nil && (announced.Token == target.Token || answers(announced)) {
				continue
			}
			if err := server.announce(target); err != nil {
				slog.Warn("announcing the command line server again", "error", err)
			}
		}
	}
}

// answers reports whether an instance still listens where it announced it.
func answers(target connection) bool {
	address, err := url.Parse(target.URL)
	if err != nil {
		return false
	}
	socket, err := net.DialTimeout("tcp", address.Host, announcementTimeout)
	if err != nil {
		return false
	}
	_ = socket.Close()
	return true
}

// Stop closes the server and removes its announcement, unless another
// instance of the application replaced it.
func (server *Server) Stop() {
	if server.server == nil {
		return
	}
	server.stopWatching()
	server.watching.Wait()
	_ = server.server.Close()
	if announced, err := readConnection(server.connectionFile); err == nil && announced.Token == server.token {
		_ = os.Remove(server.connectionFile)
	}
}

func (server *Server) announce(target connection) error {
	content, err := json.Marshal(target)
	if err != nil {
		return err
	}
	// A file left by an earlier run would keep its permissions.
	if err := os.Remove(server.connectionFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("replacing the command line connection: %w", err)
	}
	if err := os.WriteFile(server.connectionFile, content, connectionFileMode); err != nil {
		return fmt.Errorf("announcing the command line connection: %w", err)
	}
	return nil
}

func (server *Server) handle(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if subtle.ConstantTimeCompare([]byte(request.Header.Get(tokenHeader)), []byte(server.token)) != 1 {
		http.Error(response, "forbidden", http.StatusForbidden)
		return
	}
	var invocation Invocation
	if err := json.NewDecoder(io.LimitReader(request.Body, maximumRequestSize)).Decode(&invocation); err != nil {
		http.Error(response, "invalid command", http.StatusBadRequest)
		return
	}
	invocation.Proof = request.Header.Get(proofHeader)
	response.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(response).Encode(server.run(request.Context(), invocation))
}

func (server *Server) run(operationContext context.Context, invocation Invocation) reply {
	result, err := server.commands.run(operationContext, invocation)
	if err == nil {
		return reply{Result: result}
	}
	var usage usageError
	if errors.As(err, &usage) {
		return reply{Error: usage.Error(), Usage: true}
	}
	var failure *failures.Failure
	if errors.As(err, &failure) {
		return reply{Error: failure.Message}
	}
	return reply{Error: err.Error()}
}

func readConnection(path string) (connection, error) {
	var target connection
	content, err := os.ReadFile(path)
	if err != nil {
		return target, err
	}
	return target, json.Unmarshal(content, &target)
}
