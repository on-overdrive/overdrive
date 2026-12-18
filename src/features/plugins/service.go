package plugins

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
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

// ProjectLister lists the projects for plugins allowed to read them.
type ProjectLister interface {
	List() ([]domain.Project, error)
}

// TaskManager lists and creates tasks for plugins allowed to.
type TaskManager interface {
	List() ([]domain.Task, error)
	Create(request TaskCreation) (domain.Task, error)
	StartAgent(request AgentStart) error
}

// TaskCreation is a task a plugin creates: its agent starts on the prompt.
type TaskCreation struct {
	ProjectID          string `json:"projectId"`
	Title              string `json:"title"`
	Prompt             string `json:"prompt"`
	ProviderIdentifier string `json:"providerIdentifier"`
}

// AgentStart is an agent a plugin starts on a prompt in a new tab of a task,
// in the same worktree. The interface opens the tab and names its terminal.
type AgentStart struct {
	TaskID             string `json:"taskId"`
	TerminalID         string `json:"terminalId"`
	Prompt             string `json:"prompt"`
	ProviderIdentifier string `json:"providerIdentifier"`
}

// Workspace is what the plugin API reads and changes in the application.
type Workspace struct {
	Projects ProjectLister
	Tasks    TaskManager
	Sessions WebSessions
	Issues   IssueReader
}

// Sinks are the features plugins contribute to.
type Sinks struct {
	Themes   ThemeSink
	Agents   AgentSink
	Profiles ProfileSink
}

// Description is what the frontend shows of a plugin.
type Description struct {
	Identifier   string `json:"identifier"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Description  string `json:"description"`
	Enabled      bool   `json:"enabled"`
	Error        string `json:"error"`
	ThemeCount   int    `json:"themeCount"`
	AgentCount   int    `json:"agentCount"`
	ProfileCount int    `json:"profileCount"`
	// InterfaceCount counts the stylesheets, status bar items, commands and
	// panels.
	InterfaceCount  int    `json:"interfaceCount"`
	Directory       string `json:"directory"`
	ManifestVersion int    `json:"manifestVersion"`
	// Source is the git repository the plugin was installed from, empty for
	// a folder copied by hand.
	Source string `json:"source"`
	// Verified tells that the plugin is, unchanged, what a repository of the
	// organization of Overdrive holds.
	Verified bool `json:"verified"`
	// RunsCode tells that the plugin has a background script or panels.
	RunsCode bool `json:"runsCode"`
	// Permissions are the permissions the plugin needs, with what the user
	// decided for each.
	Permissions []PermissionState `json:"permissions"`
	// Settings are what the user can change for the plugin.
	Settings []SettingDefinition `json:"settings"`
	// NeedsReview tells that the user has not decided for every permission
	// yet, for a new plugin or one whose update asks for more.
	NeedsReview bool `json:"needsReview"`
}

// UserInterface is what an enabled plugin changes in the interface, limited
// to what its permissions allow.
type UserInterface struct {
	PluginIdentifier string   `json:"pluginIdentifier"`
	PluginName       string   `json:"pluginName"`
	Styles           []string `json:"styles"`
	StatusBarItems   []Action `json:"statusBarItems"`
	Commands         []Action `json:"commands"`
	// Background is the address of the page running the main script, empty
	// when the plugin has none or may not run it.
	Background string      `json:"background"`
	Panels     []PanelView `json:"panels"`
	// Permissions are the permissions the plugin may use, allowed or asked
	// each time.
	Permissions []Permission `json:"permissions"`
}

// PanelView is a panel of a plugin with the address of its page.
type PanelView struct {
	Identifier string `json:"identifier"`
	Title      string `json:"title"`
	Icon       string `json:"icon"`
	URL        string `json:"url"`
	// Location is "sidePanel" or "main".
	Location string `json:"location"`
}

// loadedPlugin is a plugin read at the last load.
type loadedPlugin struct {
	manifest  Manifest
	directory string
	required  []Permission
	enabled   bool
}

// Service loads the plugins, lets the frontend enable them and decide their
// permissions, and answers the calls of their code.
type Service struct {
	directory string
	sinks     Sinks
	settings  SettingsStore
	publisher eventbus.Publisher
	workspace Workspace
	gate      *permissionGate
	// official tells the repositories whose plugins are verified.
	official func(address string) bool

	mutex          sync.Mutex
	descriptions   []Description
	userInterfaces []UserInterface
	appliedSources []string
	plugins        map[string]loadedPlugin
	// storageMutex serializes the changes to the storage of plugins.
	storageMutex sync.Mutex
}

// NewService returns the plugins service; call Reload to load them.
func NewService(directory string, sinks Sinks, settings SettingsStore, publisher eventbus.Publisher, workspace Workspace) *Service {
	return &Service{
		directory: directory,
		sinks:     sinks,
		settings:  settings,
		publisher: publisher,
		workspace: workspace,
		gate:      newPermissionGate(publisher),
		official:  isOfficialRepository,
		plugins:   map[string]loadedPlugin{},
	}
}

// List returns the plugins found at the last load.
func (service *Service) List() []Description {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return append([]Description{}, service.descriptions...)
}

// UserInterface returns the interface changes of the enabled plugins, in the
// order they were loaded.
func (service *Service) UserInterface() []UserInterface {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return append([]UserInterface{}, service.userInterfaces...)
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

// SetPermissions records what the user decided for permissions of a plugin,
// then reloads the plugins. Only the permissions the plugin needs can be
// decided.
func (service *Service) SetPermissions(identifier string, accesses map[Permission]Access) ([]Description, error) {
	if err := service.recordPermissions(identifier, accesses); err != nil {
		return nil, err
	}
	return service.Reload(), nil
}

// recordPermissions saves decisions under the mutex, so that a decision
// taken at call time cannot be lost between the read and the save.
func (service *Service) recordPermissions(identifier string, accesses map[Permission]Access) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	plugin, found := service.plugins[identifier]
	if !found {
		return failures.New(failures.KindNotFound, "no plugin "+identifier+" is installed")
	}
	saved, _, err := service.loadDecisions()
	if err != nil {
		return err
	}
	for permission, access := range accesses {
		if !slices.Contains(plugin.required, permission) {
			return failures.New(failures.KindInvalidInput, plugin.manifest.Name+" does not ask for "+string(permission))
		}
		if err := validAccess(permission, access); err != nil {
			return failures.Wrap(failures.KindInvalidInput, err.Error(), err)
		}
		saved.set(identifier, permission, access)
	}
	return service.saveDecisions(saved)
}

// Reload reads every plugin folder again and applies the contributions of
// the enabled ones, as far as their permissions allow.
func (service *Service) Reload() []Description {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	for _, source := range service.appliedSources {
		service.applyContributions(source, Contributions{})
	}
	service.appliedSources = nil
	service.descriptions = []Description{}
	service.userInterfaces = []UserInterface{}
	service.plugins = map[string]loadedPlugin{}

	disabled := service.disabledPlugins()
	saved, decided, err := service.loadDecisions()
	readable := err == nil
	if !readable {
		// Without the decisions, everything stays denied for this load, and
		// nothing is saved over them.
		decided = true
	}
	verifiedCommits, err := service.verifiedCommits()
	if err != nil {
		slog.Warn("reading the verified plugins", "error", err)
	}
	entries, _ := os.ReadDir(service.directory)
	for _, entry := range entries {
		// Dot folders are hidden ones and plugins still being installed.
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		directory := filepath.Join(service.directory, entry.Name())
		manifest, err := readManifest(directory)
		required := requiredPermissions(manifest)
		if err == nil && !decided && manifest.APIVersion == declarativeAPIVersion {
			// Plugins installed before permissions existed keep what they had.
			for _, permission := range required {
				saved.set(manifest.Identifier, permission, AccessAllow)
			}
		}
		description := Description{
			Identifier:      manifest.Identifier,
			Name:            manifest.Name,
			Version:         manifest.Version,
			Description:     manifest.Description,
			Directory:       directory,
			ManifestVersion: manifest.APIVersion,
			Source:          sourceOf(directory),
		}
		if description.Identifier == "" {
			description.Identifier = entry.Name()
			description.Name = entry.Name()
		}
		description.Verified = service.isVerified(directory, description.Source, verifiedCommits[description.Identifier])
		description.Enabled = !disabled[description.Identifier]
		if err != nil {
			description.Error = err.Error()
			description.Enabled = false
		} else {
			contributions := manifest.Contributes
			description.ThemeCount = len(contributions.Themes)
			description.AgentCount = len(contributions.AgentProviders)
			description.ProfileCount = len(contributions.ContextProfiles)
			description.InterfaceCount = len(contributions.styles) + len(contributions.StatusBarItems) +
				len(contributions.Commands) + len(contributions.Panels)
			description.RunsCode = manifest.Main != "" || len(contributions.Panels) > 0
			description.Settings = contributions.Settings
			description.Permissions = saved.permissionStates(manifest.Identifier, required)
			for _, state := range description.Permissions {
				description.NeedsReview = description.NeedsReview || !state.Reviewed
			}
			if _, duplicate := service.plugins[manifest.Identifier]; !duplicate {
				service.plugins[manifest.Identifier] = loadedPlugin{
					manifest: manifest, directory: directory, required: required, enabled: description.Enabled,
				}
			}
		}
		if description.Enabled {
			source := "plugin:" + manifest.Identifier
			service.applyContributions(source, allowedContributions(manifest.Contributes, saved, manifest.Identifier))
			service.appliedSources = append(service.appliedSources, source)
			service.userInterfaces = append(service.userInterfaces, userInterfaceOf(manifest, saved))
		}
		service.descriptions = append(service.descriptions, description)
	}
	if readable && !decided {
		_ = service.saveDecisions(saved)
	}

	service.publisher.Publish(domain.EventPluginsChanged, domain.PluginsChangedEvent{})
	return append([]Description{}, service.descriptions...)
}

// allowedContributions keeps the contributions whose permission is allowed.
func allowedContributions(contributions Contributions, saved decisions, pluginIdentifier string) Contributions {
	allowed := func(permission Permission) bool {
		access, _ := saved.access(pluginIdentifier, permission)
		return access == AccessAllow
	}
	kept := Contributions{}
	if allowed(PermissionThemes) {
		kept.Themes = contributions.Themes
	}
	if allowed(PermissionAgents) {
		kept.AgentProviders = contributions.AgentProviders
	}
	if allowed(PermissionContextProfiles) {
		kept.ContextProfiles = contributions.ContextProfiles
	}
	if allowed(PermissionStyles) {
		kept.styles = contributions.styles
	}
	if allowed(PermissionStatusBar) {
		kept.StatusBarItems = contributions.StatusBarItems
	}
	if allowed(PermissionCommands) {
		kept.Commands = contributions.Commands
	}
	if allowed(PermissionPanels) {
		kept.Panels = contributions.Panels
	}
	return kept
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

func userInterfaceOf(manifest Manifest, saved decisions) UserInterface {
	contributions := allowedContributions(manifest.Contributes, saved, manifest.Identifier)
	userInterface := UserInterface{
		PluginIdentifier: manifest.Identifier,
		PluginName:       manifest.Name,
		Styles:           append([]string{}, contributions.styles...),
		StatusBarItems:   append([]Action{}, contributions.StatusBarItems...),
		Commands:         append([]Action{}, contributions.Commands...),
		Panels:           []PanelView{},
		Permissions:      []Permission{},
	}
	for _, permission := range requiredPermissions(manifest) {
		if access, _ := saved.access(manifest.Identifier, permission); access != AccessDeny {
			userInterface.Permissions = append(userInterface.Permissions, permission)
		}
	}
	if access, _ := saved.access(manifest.Identifier, PermissionBackground); manifest.Main != "" && access == AccessAllow {
		userInterface.Background = backgroundAddress(manifest.Identifier)
	}
	for _, panel := range contributions.Panels {
		userInterface.Panels = append(userInterface.Panels, PanelView{
			Identifier: panel.Identifier,
			Title:      panel.Title,
			Icon:       panel.Icon,
			URL:        fileAddress(manifest.Identifier, panel.Entry),
			Location:   locationOf(panel),
		})
	}
	return userInterface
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

func locationOf(panel Panel) string {
	if panel.Location == PanelLocationMain {
		return PanelLocationMain
	}
	return PanelLocationSide
}
