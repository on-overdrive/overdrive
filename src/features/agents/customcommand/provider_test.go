package customcommand

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

func TestCustomCommandSubstitutesPlaceholders(t *testing.T) {
	provider := New(Definition{
		Identifier:        "aider",
		DisplayName:       "Aider",
		Command:           []string{"aider", "--read", ContextFilePlaceholder},
		ResumeLastCommand: []string{"aider", "--restore-chat-history"},
	})

	launch, _ := provider.Launch(agents.LaunchRequest{ContextFile: "/work/context.md"})
	if strings.Join(launch.Arguments, " ") != "aider --read /work/context.md" {
		t.Fatalf("launch arguments = %q", launch.Arguments)
	}
	resumed, _ := provider.Resume(agents.LaunchRequest{}, "")
	if strings.Join(resumed.Arguments, " ") != "aider --restore-chat-history" {
		t.Fatalf("resume arguments = %q", resumed.Arguments)
	}
	if !provider.Descriptor().SupportsResume || provider.Descriptor().SupportsHooks {
		t.Fatalf("descriptor = %+v", provider.Descriptor())
	}
}

func TestDefinitionValidate(t *testing.T) {
	if err := (Definition{Identifier: "x", DisplayName: "X"}).Validate(); err == nil {
		t.Fatal("a definition without a command must be invalid")
	}
}
