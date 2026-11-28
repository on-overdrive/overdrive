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
	"net"
	"net/http"
	"os"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	tokenByteCount    = 32
	serverReadTimeout = 5 * time.Second
)

// Server runs the commands sent by the command line. It listens on the
// loopback interface and writes how to reach it, with a random token, to a
// file only the user can read.
type Server struct {
	commands       *commands
	connectionFile string
	token          string
	server         *http.Server
}

// NewServer returns a server over the ports. Call Start once the application
// runs.
func NewServer(ports Ports, connectionFile string) *Server {
	return &Server{commands: newCommands(ports), connectionFile: connectionFile}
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

	return server.announce(connection{URL: "http://" + socket.Addr().String() + commandPath, Token: server.token})
}

// Stop closes the server and removes its announcement, unless another
// instance of the application replaced it.
func (server *Server) Stop() {
	if server.server == nil {
		return
	}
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
