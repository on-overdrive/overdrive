package plugins

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}
func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

type recordingSinks struct {
	themes   map[string][]domain.Theme
	agents   map[string][]domain.CustomAgentDefinition
	profiles map[string][]domain.ContextProfile
}

func (sinks *recordingSinks) SetPluginThemes(source string, themes []domain.Theme) {
	sinks.themes[source] = themes
}
func (sinks *recordingSinks) SetPluginAgents(source string, definitions []domain.CustomAgentDefinition) {
	sinks.agents[source] = definitions
}
func (sinks *recordingSinks) SetPluginProfiles(source string, profiles []domain.ContextProfile) {
	sinks.profiles[source] = profiles
}

type discardingPublisher struct{}

func (discardingPublisher) Publish(string, any) {}

func writePlugin(t *testing.T, root string, folder string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReloadAppliesEnabledPluginsAndReportsBrokenOnes(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "nord", map[string]string{
		ManifestFileName: `{"apiVersion":1,"identifier":"nordic","name":"Nordic","themeFiles":["themes/nordic.json"],
			"agentProviders":[],"contributes":{"themeFiles":["themes/nordic.json"],
			"agentProviders":[{"identifier":"aider","displayName":"Aider","command":["aider"]}],
			"contextProfiles":[{"identifier":"review","name":"Review","instructions":"Review it."}]}}`,
		"themes/nordic.json": `{"identifier":"nordic","name":"Nordic","appearance":"dark","tokens":{"--color-accent":"#88c0d0"}}`,
	})
	writePlugin(t, root, "broken", map[string]string{ManifestFileName: `{"apiVersion":9,"identifier":"broken","name":"Broken"}`})

	sinks := &recordingSinks{themes: map[string][]domain.Theme{}, agents: map[string][]domain.CustomAgentDefinition{}, profiles: map[string][]domain.ContextProfile{}}
	settings := memorySettings{}
	service := NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, settings, discardingPublisher{})

	descriptions := service.Reload()
	if len(descriptions) != 2 {
		t.Fatalf("found %d plugins, want 2", len(descriptions))
	}
	source := "plugin:nordic"
	if len(sinks.themes[source]) != 1 || len(sinks.agents[source]) != 1 || sinks.profiles[source][0].Identifier != "nordic.review" {
		t.Fatalf("contributions = %+v", sinks)
	}
	for _, description := range descriptions {
		if description.Identifier == "broken" && (description.Error == "" || description.Enabled) {
			t.Fatalf("broken plugin = %+v", description)
		}
	}

	if _, err := service.SetEnabled("nordic", false); err != nil {
		t.Fatal(err)
	}
	if len(sinks.themes[source]) != 0 || len(sinks.agents[source]) != 0 {
		t.Fatalf("disabling kept the contributions: %+v", sinks)
	}
}

func TestTheExamplePluginIsValid(t *testing.T) {
	manifest, err := readManifest(filepath.Join("..", "..", "..", "examples", "plugins", "nordic-night"))
	if err != nil {
		t.Fatalf("the example plugin is invalid: %v", err)
	}
	contributions := manifest.Contributes
	if len(contributions.Themes) != 1 || contributions.Themes[0].Validate() != nil {
		t.Fatalf("example themes = %+v", contributions.Themes)
	}
	if len(contributions.AgentProviders) != 1 || contributions.AgentProviders[0].Validate() != nil {
		t.Fatalf("example agents = %+v", contributions.AgentProviders)
	}
	if len(contributions.ContextProfiles) != 1 {
		t.Fatalf("example profiles = %+v", contributions.ContextProfiles)
	}
}
