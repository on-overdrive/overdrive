package agents

import "testing"

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key, value string) error {
	settings[key] = value
	return nil
}

func TestDefaultAgentIsKeptUntilCleared(t *testing.T) {
	registry := NewRegistry(namedProvider{"claude-code", "claude"})
	service := NewService(registry, memorySettings{}, nil)

	if service.DefaultAgent() != "" {
		t.Fatal("a default agent was set from the start")
	}
	if err := service.SetDefaultAgent("claude-code"); err != nil {
		t.Fatal(err)
	}
	if got := service.DefaultAgent(); got != "claude-code" {
		t.Fatalf("DefaultAgent() = %q", got)
	}
	if err := service.SetDefaultAgent("unknown"); err == nil {
		t.Fatal("an unknown agent became the default")
	}
	if err := service.SetDefaultAgent(""); err != nil || service.DefaultAgent() != "" {
		t.Fatalf("clearing the default: %v, %q", err, service.DefaultAgent())
	}
}

func TestAnAgentTurnedOffIsKeptButMarked(t *testing.T) {
	registry := NewRegistry(namedProvider{"claude-code", "claude"}, namedProvider{"opencode", "opencode"})
	service := NewService(registry, memorySettings{}, nil)
	disabledOf := func() map[string]bool {
		disabled := map[string]bool{}
		for _, provider := range service.Providers() {
			disabled[provider.Identifier] = provider.Disabled
		}
		return disabled
	}

	if err := service.SetAgentEnabled("opencode", false); err != nil {
		t.Fatal(err)
	}
	if disabled := disabledOf(); !disabled["opencode"] || disabled["claude-code"] || len(disabled) != 2 {
		t.Fatalf("disabled = %v", disabled)
	}
	if err := service.SetAgentEnabled("opencode", true); err != nil || disabledOf()["opencode"] {
		t.Fatalf("turning it on again: %v", err)
	}
	if err := service.SetAgentEnabled("unknown", false); err == nil {
		t.Fatal("an unknown agent was turned off")
	}
}
