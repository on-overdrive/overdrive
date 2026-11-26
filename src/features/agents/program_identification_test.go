package agents

import (
	"context"
	"testing"
	"time"
)

type namedProvider struct{ identifier, executable string }

func (provider namedProvider) Descriptor() Descriptor {
	return Descriptor{Identifier: provider.identifier, Executable: provider.executable}
}
func (namedProvider) Launch(LaunchRequest) (Launch, error)         { return Launch{}, nil }
func (namedProvider) Resume(LaunchRequest, string) (Launch, error) { return Launch{}, nil }
func (namedProvider) DiscoverSession(context.Context, string, time.Time) (string, error) {
	return "", ErrSessionUnknown
}

func TestIdentifyAgent(t *testing.T) {
	registry := NewRegistry(namedProvider{"claude-code", "claude"}, namedProvider{"codex", "codex"})
	cases := map[string][]string{
		"claude-code": {"/Users/me/.local/bin/claude", "--continue"},
		"codex":       {"node", "/usr/local/lib/node_modules/@openai/codex/bin/codex.js"},
		"":            {"-zsh"},
	}
	for expected, arguments := range cases {
		if identified := registry.IdentifyAgent(arguments); identified != expected {
			t.Errorf("IdentifyAgent(%q) = %q, want %q", arguments, identified, expected)
		}
	}
	if registry.IdentifyAgent(nil) != "" {
		t.Error("an empty command line identified an agent")
	}
}
