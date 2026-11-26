package plugins

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const disabledPluginsSettingKey = "plugins.disabled"

// ThemeSink receives the themes of a plugin.
type ThemeSink interface {
	SetPluginThemes(source string, themes []domain.Theme)
}

// AgentSink receives the custom agents of a plugin.
type AgentSink interface {
	SetPluginAgents(source string, definitions []domain.CustomAgentDefinition)
}

// ProfileSink receives the context profiles of a plugin.
type ProfileSink interface {
	SetPluginProfiles(source string, profiles []domain.ContextProfile)
}

// SettingsStore remembers which plugins are disabled.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// Sinks are the features plugins contribute to.
type Sinks struct {
	Themes   ThemeSink
	Agents   AgentSink
	Profiles ProfileSink
}

// Description is what the frontend shows of a plugin.
type Description struct {
	Identifier      string `json:"identifier"`
	Name            string `json:"name"`
	Version         string `json:"version"`
	Description     string `json:"description"`
	Enabled         bool   `json:"enabled"`
	Error           string `json:"error"`
	ThemeCount      int    `json:"themeCount"`
	AgentCount      int    `json:"agentCount"`
	ProfileCount    int    `json:"profileCount"`
	Directory       string `json:"directory"`
	ManifestVersion int    `json:"manifestVersion"`
}

// Service loads the plugins and lets the frontend enable or disable them.
type Service struct {
	directory string
	sinks     Sinks
	settings  SettingsStore
	publisher eventbus.Publisher

	mutex          sync.Mutex
	descriptions   []Description
	appliedSources []string
}

// NewService returns the plugins service; call Reload to load them.
func NewService(directory string, sinks Sinks, settings SettingsStore, publisher eventbus.Publisher) *Service {
	return &Service{directory: directory, sinks: sinks, settings: settings, publisher: publisher}
}

// List returns the plugins found at the last load.
func (service *Service) List() []Description {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return append([]Description{}, service.descriptions...)
}

// Directory returns the folder plugins are installed in.
func (service *Service) Directory() string {
	return service.directory
}

// SetEnabled enables or disables a plugin, then reloads the plugins.
func (service *Service) SetEnabled(identifier string, enabled bool) ([]Description, error) {
	disabled := service.disabledPlugins()
	if enabled {
		delete(disabled, identifier)
	} else {
		disabled[identifier] = true
	}
	names := make([]string, 0, len(disabled))
	for name := range disabled {
		names = append(names, name)
	}
	sort.Strings(names)
	encoded, _ := json.Marshal(names)
	if err := service.settings.Set(disabledPluginsSettingKey, string(encoded)); err != nil {
		return nil, failures.Wrap(failures.KindInvalidInput, "could not save the plugin choice", err)
	}
	return service.Reload(), nil
}

// Reload reads every plugin folder again and applies the contributions of
// the enabled ones.
func (service *Service) Reload() []Description {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	for _, source := range service.appliedSources {
		service.applyContributions(source, Contributions{})
	}
	service.appliedSources = nil
	service.descriptions = []Description{}

	disabled := service.disabledPlugins()
	entries, _ := os.ReadDir(service.directory)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		directory := filepath.Join(service.directory, entry.Name())
		manifest, err := readManifest(directory)
		description := Description{
			Identifier:      manifest.Identifier,
			Name:            manifest.Name,
			Version:         manifest.Version,
			Description:     manifest.Description,
			Directory:       directory,
			ManifestVersion: manifest.APIVersion,
		}
		if description.Identifier == "" {
			description.Identifier = entry.Name()
			description.Name = entry.Name()
		}
		description.Enabled = !disabled[description.Identifier]
		if err != nil {
			description.Error = err.Error()
			description.Enabled = false
		} else {
			description.ThemeCount = len(manifest.Contributes.Themes)
			description.AgentCount = len(manifest.Contributes.AgentProviders)
			description.ProfileCount = len(manifest.Contributes.ContextProfiles)
		}
		if description.Enabled {
			source := "plugin:" + manifest.Identifier
			service.applyContributions(source, manifest.Contributes)
			service.appliedSources = append(service.appliedSources, source)
		}
		service.descriptions = append(service.descriptions, description)
	}

	service.publisher.Publish(domain.EventPluginsChanged, domain.PluginsChangedEvent{})
	return append([]Description{}, service.descriptions...)
}

func (service *Service) applyContributions(source string, contributions Contributions) {
	if service.sinks.Themes != nil {
		service.sinks.Themes.SetPluginThemes(source, contributions.Themes)
	}
	if service.sinks.Agents != nil {
		service.sinks.Agents.SetPluginAgents(source, contributions.AgentProviders)
	}
	if service.sinks.Profiles != nil {
		service.sinks.Profiles.SetPluginProfiles(source, contributions.ContextProfiles)
	}
}

func (service *Service) disabledPlugins() map[string]bool {
	disabled := map[string]bool{}
	value, found, err := service.settings.Get(disabledPluginsSettingKey)
	if err != nil || !found {
		return disabled
	}
	var names []string
	_ = json.Unmarshal([]byte(value), &names)
	for _, name := range names {
		disabled[name] = true
	}
	return disabled
}
