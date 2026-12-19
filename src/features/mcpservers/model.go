// Package mcpservers keeps the library of MCP servers the user gives to bots:
// local commands over stdio, and servers reached over HTTP. It imports those
// already declared in Claude Code and tests a server by connecting to it.
package mcpservers

import "time"

// Transport tells how a server is reached.
type Transport string

// The transports.
const (
	// TransportStdio starts a command and talks to it over its standard streams.
	TransportStdio Transport = "stdio"
	// TransportHTTP talks to a server over streamable HTTP.
	TransportHTTP Transport = "http"
)

// Tool is a tool a server offers.
type Tool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Check is the result of the last test of a server.
type Check struct {
	// Tools are the tools the server listed; empty when it failed.
	Tools     []Tool    `json:"tools"`
	CheckedAt time.Time `json:"checkedAt"`
	// Error tells why the connection failed; empty when it worked.
	Error string `json:"error"`
}

// Server is an MCP server of the library.
type Server struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Transport is stdio or http.
	Transport Transport `json:"transport"`
	// Command, Arguments and Environment start a stdio server.
	Command     string            `json:"command"`
	Arguments   []string          `json:"arguments"`
	Environment map[string]string `json:"environment"`
	// URL and Headers reach an HTTP server.
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	// Enabled off keeps the server in the library, but no bot gets it.
	Enabled bool `json:"enabled"`
	// Check is the last test of the server; nil when it never ran.
	Check *Check `json:"check"`
}
