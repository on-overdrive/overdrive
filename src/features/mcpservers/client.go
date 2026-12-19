package mcpservers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

const (
	// testTimeout bounds a whole test of a server: starting it, the handshake
	// and the list of its tools.
	testTimeout = 30 * time.Second
	// protocolVersion is the revision of MCP the test speaks.
	protocolVersion = "2025-06-18"
	// maximumToolPages stops a server that never ends its list.
	maximumToolPages = 20
	// maximumMessageSize bounds a message read from a server.
	maximumMessageSize = 16 * 1024 * 1024
	initializeID       = 1
)

// connection is a way to talk to a server.
type connection interface {
	// request sends a request and returns the result of its response.
	request(ctx context.Context, identifier int, method string, parameters any) (json.RawMessage, error)
	notify(ctx context.Context, method string) error
	close()
}

// connectAndList connects to a server, runs initialize then tools/list, and
// returns its tools.
func connectAndList(server Server) ([]Tool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	var link connection
	var err error
	if server.Transport == TransportHTTP {
		link = &httpConnection{address: server.URL, headers: server.Headers, client: &http.Client{}}
	} else if link, err = startProcess(ctx, server); err != nil {
		return nil, err
	}
	defer link.close()
	tools, err := listTools(ctx, link)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, errors.New("the server did not answer in time")
	}
	return tools, err
}

func listTools(ctx context.Context, link connection) ([]Tool, error) {
	if _, err := link.request(ctx, initializeID, "initialize", map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]string{"name": "overdrive", "version": "1"},
	}); err != nil {
		return nil, err
	}
	if err := link.notify(ctx, "notifications/initialized"); err != nil {
		return nil, err
	}
	tools := []Tool{}
	cursor := ""
	for page := 0; page < maximumToolPages; page++ {
		parameters := map[string]any{}
		if cursor != "" {
			parameters["cursor"] = cursor
		}
		result, err := link.request(ctx, initializeID+1+page, "tools/list", parameters)
		if err != nil {
			return nil, err
		}
		var listed struct {
			Tools      []Tool `json:"tools"`
			NextCursor string `json:"nextCursor"`
		}
		if err := json.Unmarshal(result, &listed); err != nil {
			return nil, fmt.Errorf("the server listed its tools in a format Overdrive does not read: %w", err)
		}
		tools = append(tools, listed.Tools...)
		if cursor = listed.NextCursor; cursor == "" {
			break
		}
	}
	return tools, nil
}

// message is a JSON-RPC message of a server.
type message struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (received message) answers(identifier int) bool {
	return received.Method == "" && string(received.ID) == fmt.Sprint(identifier)
}

func (received message) outcome() (json.RawMessage, error) {
	if received.Error != nil {
		return nil, fmt.Errorf("the server answered with an error: %s", received.Error.Message)
	}
	return received.Result, nil
}

func encodeRequest(identifier int, method string, parameters any) []byte {
	encoded, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": identifier, "method": method, "params": parameters})
	return encoded
}

func encodeNotification(method string) []byte {
	encoded, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method})
	return encoded
}

// processConnection talks to a command over its standard streams, one JSON
// message per line.
type processConnection struct {
	command  *exec.Cmd
	input    io.WriteCloser
	messages chan message
	failed   chan error
}

func startProcess(ctx context.Context, server Server) (*processConnection, error) {
	path, err := executablelookup.Find(server.Command)
	if err != nil {
		return nil, fmt.Errorf("the command %q was not found on this computer", server.Command)
	}
	command := exec.CommandContext(ctx, path, server.Arguments...)
	command.Env = os.Environ()
	for name, value := range server.Environment {
		command.Env = append(command.Env, name+"="+value)
	}
	process.HideConsoleWindow(command)
	input, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("the command could not start: %w", err)
	}
	link := &processConnection{command: command, input: input, messages: make(chan message, 16), failed: make(chan error, 1)}
	go func() {
		scanner := bufio.NewScanner(output)
		scanner.Buffer(make([]byte, 0, 64*1024), maximumMessageSize)
		for scanner.Scan() {
			var received message
			// A line that is no message, such as a log, is skipped.
			if json.Unmarshal(scanner.Bytes(), &received) == nil {
				link.messages <- received
			}
		}
		link.failed <- errors.New("the server ended before it answered")
	}()
	return link, nil
}

func (link *processConnection) request(ctx context.Context, identifier int, method string, parameters any) (json.RawMessage, error) {
	if _, err := link.input.Write(append(encodeRequest(identifier, method, parameters), '\n')); err != nil {
		return nil, errors.New("the server ended before it answered")
	}
	for {
		select {
		case received := <-link.messages:
			if received.answers(identifier) {
				return received.outcome()
			}
		case err := <-link.failed:
			return nil, err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (link *processConnection) notify(_ context.Context, method string) error {
	_, err := link.input.Write(append(encodeNotification(method), '\n'))
	return err
}

func (link *processConnection) close() {
	_ = link.input.Close()
	if link.command.Process != nil {
		_ = link.command.Process.Kill()
	}
	_ = link.command.Wait()
}

// httpConnection talks to a server over streamable HTTP: each message is a
// POST, answered by JSON or by a stream of events.
type httpConnection struct {
	address string
	headers map[string]string
	client  *http.Client
	// session is the session the server opened, sent back on each message.
	session string
	version string
}

func (link *httpConnection) post(ctx context.Context, body []byte) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, link.address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	if link.session != "" {
		request.Header.Set("Mcp-Session-Id", link.session)
	}
	if link.version != "" {
		request.Header.Set("MCP-Protocol-Version", link.version)
	}
	for name, value := range link.headers {
		request.Header.Set(name, value)
	}
	response, err := link.client.Do(request)
	if err != nil {
		// The cause alone: the error of the request repeats the address.
		cause := errors.Unwrap(err)
		if cause == nil {
			cause = err
		}
		return nil, fmt.Errorf("the server could not be reached: %w", cause)
	}
	if response.StatusCode >= http.StatusBadRequest {
		response.Body.Close()
		return nil, fmt.Errorf("the server answered %s", response.Status)
	}
	return response, nil
}

func (link *httpConnection) request(ctx context.Context, identifier int, method string, parameters any) (json.RawMessage, error) {
	response, err := link.post(ctx, encodeRequest(identifier, method, parameters))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if session := response.Header.Get("Mcp-Session-Id"); session != "" {
		link.session = session
	}
	if method == "initialize" {
		link.version = protocolVersion
	}
	if strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		return answerFromStream(response.Body, identifier)
	}
	var received message
	if err := json.NewDecoder(io.LimitReader(response.Body, maximumMessageSize)).Decode(&received); err != nil {
		return nil, errors.New("the server did not answer with an MCP message")
	}
	return received.outcome()
}

// answerFromStream reads server-sent events until the answer to a request.
func answerFromStream(body io.Reader, identifier int) (json.RawMessage, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumMessageSize)
	for scanner.Scan() {
		data, found := strings.CutPrefix(scanner.Text(), "data:")
		if !found {
			continue
		}
		var received message
		if json.Unmarshal([]byte(strings.TrimSpace(data)), &received) == nil && received.answers(identifier) {
			return received.outcome()
		}
	}
	return nil, errors.New("the server ended before it answered")
}

func (link *httpConnection) notify(ctx context.Context, method string) error {
	response, err := link.post(ctx, encodeNotification(method))
	if err != nil {
		return err
	}
	return response.Body.Close()
}

func (link *httpConnection) close() {
	link.client.CloseIdleConnections()
}
