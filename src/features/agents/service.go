package agents

import (
	"encoding/json"
	"os"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Service lets the frontend list the agents a task can use and declare
// custom ones.
type Service struct {
	registry *Registry
	settings SettingsStore
	factory  CustomProviderFactory
	// updates reads and runs the updates of the agent command lines.
	updates cliUpdateDependencies
}

// NewService returns the agents service and registers the custom agents
// saved in the settings.
func NewService(registry *Registry, settings SettingsStore, factory CustomProviderFactory) *Service {
	registry.SetSourceAgents(SourceSettings, loadCustomAgents(settings), factory)
	return &Service{registry: registry, settings: settings, factory: factory}
}

// Providers returns every agent with whether it is installed, and whether
// the user turned it off.
func (service *Service) Providers() []Available {
	providers := service.registry.List()
	disabled := service.disabledAgents()
	for index := range providers {
		providers[index].Disabled = slices.Contains(disabled, providers[index].Identifier)
	}
	return providers
}

// CustomAgents returns the custom agents the user declared.
func (service *Service) CustomAgents() []domain.CustomAgentDefinition {
	return loadCustomAgents(service.settings)
}

// SaveCustomAgents replaces the custom agents the user declared.
func (service *Service) SaveCustomAgents(definitions []domain.CustomAgentDefinition) error {
	for _, definition := range definitions {
		if err := definition.Validate(); err != nil {
			return err
		}
	}
	encoded, err := json.Marshal(definitions)
	if err != nil {
		return err
	}
	if err := service.settings.Set(customAgentsSettingKey, string(encoded)); err != nil {
		return err
	}
	service.registry.SetSourceAgents(SourceSettings, definitions, service.factory)
	return nil
}

// Catalogs returns what can be chosen for each agent that has options.
func (service *Service) Catalogs() map[string]Catalog {
	catalogs := map[string]Catalog{}
	for _, available := range service.registry.List() {
		provider, err := service.registry.Find(available.Identifier)
		if err != nil {
			continue
		}
		if withCatalog, ok := provider.(CatalogProvider); ok {
			catalog := withCatalog.Catalog()
			_, catalog.AnswersQuestions = provider.(OneShotProvider)
			catalogs[available.Identifier] = catalog
		}
	}
	return catalogs
}

// Options returns the choices of the user for each agent.
func (service *Service) Options() map[string]Options {
	options := map[string]Options{}
	for identifier := range service.Catalogs() {
		options[identifier] = loadOptions(service.settings, identifier)
	}
	return options
}

// SaveOptions stores the choices of the user for an agent, used from its
// next start.
func (service *Service) SaveOptions(identifier string, options Options) error {
	catalog, found := service.Catalogs()[identifier]
	if !found {
		return failures.New(failures.KindInvalidInput, identifier+" has no options")
	}
	options.Model = strings.TrimSpace(options.Model)
	options.ExtraArguments = strings.TrimSpace(options.ExtraArguments)
	if _, err := catalog.Arguments(options, domain.AgentWorkUser); err != nil {
		return err
	}
	encoded, err := json.Marshal(options)
	if err != nil {
		return err
	}
	return service.settings.Set(optionsSettingKeyPrefix+identifier, string(encoded))
}

// LaunchArguments returns the arguments the options of an agent add to its
// command, for a kind of work; none for an agent without options. What is
// chosen for this start wins over the options of the work, as does a mode.
func (service *Service) LaunchArguments(identifier string, work domain.AgentWork, chosen WorkOptions, mode string) []string {
	catalog, found := service.Catalogs()[identifier]
	if !found {
		return nil
	}
	options := loadOptions(service.settings, identifier).choosing(work, chosen)
	options.Mode = catalog.modeOf(options, mode)
	arguments, err := catalog.Arguments(options, work)
	if err != nil {
		return nil
	}
	return arguments
}

// Mode is the mode an agent starts in when one is chosen for it, or none;
// empty for an agent without modes.
func (service *Service) Mode(identifier string, chosen string) string {
	return service.Catalogs()[identifier].modeOf(loadOptions(service.settings, identifier), chosen)
}

// Sandboxed reports whether an agent started with a choice runs in a sandbox.
// It is a package function, so that it does not cross the Wails bridge.
func Sandboxed(service *Service, identifier string, choice domain.SandboxChoice) bool {
	catalog, found := service.Catalogs()[identifier]
	return found && catalog.Sandboxable && choice != domain.SandboxChoiceOff && loadOptions(service.settings, identifier).Sandboxed
}

// Sandbox returns the sandbox of an agent working in a directory, nil when it
// runs free. Nothing is confined unless the options of the agent ask for it;
// the choice for one agent may only leave it out.
func (service *Service) Sandbox(identifier string, workingDirectory string, choice domain.SandboxChoice) *Sandbox {
	if !Sandboxed(service, identifier, choice) {
		return nil
	}
	// Without a home folder, the sandbox only leaves out the package caches.
	homeDirectory, _ := os.UserHomeDir()
	return NewSandbox(workingDirectory, homeDirectory)
}
