package plugins

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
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
	service := NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, settings, discardingPublisher{}, Workspace{})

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
	if len(contributions.styles) != 1 || len(contributions.StatusBarItems) != 1 || len(contributions.Commands) != 1 {
		t.Fatalf("example interface = %+v", contributions)
	}
}

func newTestService(t *testing.T, root string) (*Service, *recordingSinks) {
	t.Helper()
	sinks := &recordingSinks{themes: map[string][]domain.Theme{}, agents: map[string][]domain.CustomAgentDefinition{}, profiles: map[string][]domain.ContextProfile{}}
	return NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, memorySettings{}, discardingPublisher{}, Workspace{}), sinks
}

func TestReloadCollectsTheInterfaceOfEnabledPlugins(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "glow", map[string]string{
		ManifestFileName: `{"apiVersion":1,"identifier":"glow","name":"Glow","contributes":{
			"stylesheets":["styles/glow.css"],
			"statusBarItems":[{"identifier":"docs","title":"Docs","url":"https://example.com/docs"}],
			"commands":[{"identifier":"settings","title":"Glow settings","command":"settings.open"}]}}`,
		"styles/glow.css": `app-status-bar { color: red; }`,
	})
	service, _ := newTestService(t, root)

	descriptions := service.Reload()
	if len(descriptions) != 1 || descriptions[0].Error != "" || descriptions[0].InterfaceCount != 3 {
		t.Fatalf("descriptions = %+v", descriptions)
	}
	interfaces := service.UserInterface()
	if len(interfaces) != 1 || interfaces[0].Styles[0] != `app-status-bar { color: red; }` ||
		interfaces[0].StatusBarItems[0].URL != "https://example.com/docs" || interfaces[0].Commands[0].Command != "settings.open" {
		t.Fatalf("interfaces = %+v", interfaces)
	}

	if _, err := service.SetEnabled("glow", false); err != nil {
		t.Fatal(err)
	}
	if len(service.UserInterface()) != 0 {
		t.Fatalf("a disabled plugin kept its interface: %+v", service.UserInterface())
	}
}

func TestReadManifestRefusesInvalidInterfaceContributions(t *testing.T) {
	cases := map[string]string{
		"a stylesheet outside the plugin": `"stylesheets":["../outside.css"]`,
		"a missing stylesheet":            `"stylesheets":["missing.css"]`,
		"an item without a title":         `"statusBarItems":[{"identifier":"docs","url":"https://example.com"}]`,
		"an item with no action":          `"statusBarItems":[{"identifier":"docs","title":"Docs"}]`,
		"an item with two actions":        `"commands":[{"identifier":"docs","title":"Docs","url":"https://example.com","command":"settings.open"}]`,
		"a script address":                `"commands":[{"identifier":"docs","title":"Docs","url":"javascript:alert(1)"}]`,
		"a file address":                  `"statusBarItems":[{"identifier":"docs","title":"Docs","url":"file:///etc/passwd"}]`,
	}
	for name, contributions := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writePlugin(t, root, "plugin", map[string]string{
				ManifestFileName: `{"apiVersion":1,"identifier":"plugin","name":"Plugin","contributes":{` + contributions + `}}`,
			})
			if _, err := readManifest(filepath.Join(root, "plugin")); err == nil {
				t.Fatal("the manifest was accepted")
			}
		})
	}
}

func pluginRepository(t *testing.T, identifier string) string {
	t.Helper()
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, ManifestFileName, `{"apiVersion":1,"identifier":"`+identifier+`","name":"Remote","version":"1.0.0"}`)
	gittest.Run(t, repository, "add", ManifestFileName)
	gittest.Run(t, repository, "commit", "--message", "add the manifest")
	return repository
}

func TestInstallClonesUpdatesAndUninstallsAPlugin(t *testing.T) {
	repository := pluginRepository(t, "remote")
	root := filepath.Join(t.TempDir(), "plugins")
	service, _ := newTestService(t, root)

	descriptions, err := service.Install(repository, "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(descriptions) != 1 || descriptions[0].Identifier != "remote" || descriptions[0].Source != repository ||
		descriptions[0].Directory != filepath.Join(root, "remote") {
		t.Fatalf("descriptions = %+v", descriptions)
	}
	if _, err := service.Install(repository, ""); err == nil {
		t.Fatal("the same plugin was installed twice")
	}

	gittest.WriteFile(t, repository, ManifestFileName, `{"apiVersion":1,"identifier":"remote","name":"Remote","version":"2.0.0"}`)
	gittest.Run(t, repository, "commit", "--all", "--message", "release 2.0.0")
	descriptions, err = service.Update("remote")
	if err != nil {
		t.Fatal(err)
	}
	if descriptions[0].Version != "2.0.0" {
		t.Fatalf("version after the update = %q", descriptions[0].Version)
	}

	descriptions, err = service.Uninstall("remote")
	if err != nil {
		t.Fatal(err)
	}
	if len(descriptions) != 0 {
		t.Fatalf("descriptions after uninstalling = %+v", descriptions)
	}
	if _, err := os.Stat(filepath.Join(root, "remote")); !os.IsNotExist(err) {
		t.Fatalf("the plugin folder is still there: %v", err)
	}
}

func TestInstallRefusesARepositoryWithoutAPlugin(t *testing.T) {
	cases := map[string]string{
		"no manifest":           gittest.NewRepository(t),
		"an unsafe identifier":  pluginRepository(t, "../escape"),
		"a dash-leading option": "--upload-pack=touch /tmp/owned",
	}
	for name, address := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			service, _ := newTestService(t, root)
			if _, err := service.Install(address, ""); err == nil {
				t.Fatal("the installation succeeded")
			}
			entries, _ := os.ReadDir(root)
			if len(entries) != 0 {
				t.Fatalf("the installation left %d folders behind", len(entries))
			}
		})
	}
}
