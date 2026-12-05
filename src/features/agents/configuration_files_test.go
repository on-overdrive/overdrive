package agents

import (
	"os"
	"path/filepath"
	"testing"
)

// configuredProvider is an agent with configuration files in a folder.
type configuredProvider struct {
	namedProvider
	directory string
}

func (provider configuredProvider) ConfigurationFiles() []ConfigurationFile {
	return []ConfigurationFile{
		NewConfigurationFile("AGENTS.md", "Instructions", filepath.Join(provider.directory, "AGENTS.md"), ""),
		NewConfigurationFile("settings.json", "Settings", filepath.Join(provider.directory, "nested", "settings.json"), "{}\n"),
	}
}

func TestPrepareConfigurationFileCreatesItOnceAndOnlyWhenListed(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "AGENTS.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	provider := configuredProvider{namedProvider{"claude-code", "claude"}, directory}
	service := NewService(NewRegistry(provider), memorySettings{}, nil)

	files := service.ConfigurationFiles()["claude-code"]
	if len(files) != 2 || !files[0].Exists || files[1].Exists {
		t.Fatalf("files = %+v, want the instructions only to exist", files)
	}

	settings := filepath.Join(directory, "nested", "settings.json")
	if _, err := service.PrepareConfigurationFile("claude-code", settings); err != nil {
		t.Fatal(err)
	}
	if content, _ := os.ReadFile(settings); string(content) != "{}\n" {
		t.Fatalf("settings = %q, want the initial content", content)
	}

	instructions := filepath.Join(directory, "AGENTS.md")
	if _, err := service.PrepareConfigurationFile("claude-code", instructions); err != nil {
		t.Fatal(err)
	}
	if content, _ := os.ReadFile(instructions); string(content) != "mine" {
		t.Fatalf("instructions = %q, want them kept", content)
	}

	if _, err := service.PrepareConfigurationFile("claude-code", filepath.Join(directory, "other")); err == nil {
		t.Fatal("a file the agent does not list was prepared")
	}
}
