package mcpservers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
)

// claudeServer is a server as .claude.json declares it.
type claudeServer struct {
	Type      string            `json:"type"`
	Command   string            `json:"command"`
	Arguments []string          `json:"args"`
	Variables map[string]string `json:"env"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers"`
}

// readClaudeServers returns the servers declared for the user in a
// .claude.json file; none when the file does not exist. A server reached over
// server-sent events, which Claude Code deprecates, is left out.
func readClaudeServers(path string) ([]Server, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	var document struct {
		Servers map[string]claudeServer `json:"mcpServers"`
	}
	if err := json.Unmarshal(content, &document); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	names := make([]string, 0, len(document.Servers))
	for name := range document.Servers {
		names = append(names, name)
	}
	slices.Sort(names)
	servers := []Server{}
	for _, name := range names {
		declared := document.Servers[name]
		server := Server{
			Name:    strings.Trim(invalidNameCharacters.ReplaceAllString(strings.TrimSpace(name), "-"), "-"),
			Enabled: true,
		}
		switch {
		case declared.Type == "http" || (declared.Type == "" && declared.URL != ""):
			server.Transport, server.URL, server.Headers = TransportHTTP, declared.URL, declared.Headers
		case (declared.Type == "stdio" || declared.Type == "") && declared.Command != "":
			server.Transport, server.Command, server.Arguments, server.Environment = TransportStdio, declared.Command, declared.Arguments, declared.Variables
		default:
			continue
		}
		if normalized, err := server.normalized(); err == nil {
			servers = append(servers, normalized)
		}
	}
	return servers, nil
}

func isHTTPURL(address string) bool {
	parsed, err := url.Parse(address)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
