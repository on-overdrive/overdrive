package agents

import (
	"sort"
	"sync"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Registry holds the known providers: the built-in ones and those declared
// by the user or plugins.
type Registry struct {
	mutex     sync.RWMutex
	providers map[string]Provider
}

// NewRegistry returns a registry holding the given providers.
func NewRegistry(providers ...Provider) *Registry {
	registry := &Registry{providers: map[string]Provider{}}
	for _, provider := range providers {
		registry.Register(provider)
	}
	return registry
}

// Register adds or replaces a provider.
func (registry *Registry) Register(provider Provider) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	registry.providers[provider.Descriptor().Identifier] = provider
}

// RemoveSource removes every provider declared by the source, before the
// source declares them again.
func (registry *Registry) RemoveSource(source string) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	for identifier, provider := range registry.providers {
		if provider.Descriptor().Source == source {
			delete(registry.providers, identifier)
		}
	}
}

// Find returns the provider with the identifier.
func (registry *Registry) Find(identifier string) (Provider, error) {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()
	provider, found := registry.providers[identifier]
	if !found {
		return nil, failures.New(failures.KindNotFound, "unknown agent "+identifier)
	}
	return provider, nil
}

// Available is a provider descriptor with its installation state.
type Available struct {
	Descriptor
	Installed      bool   `json:"installed"`
	ExecutablePath string `json:"executablePath"`
	// Disabled tells an agent the user turned off: kept, but not offered.
	Disabled bool `json:"disabled"`
}

// List returns every provider, built-in ones first, with whether its
// executable is installed.
func (registry *Registry) List() []Available {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	providers := make([]Available, 0, len(registry.providers))
	for _, provider := range registry.providers {
		descriptor := provider.Descriptor()
		path, err := executablelookup.Find(descriptor.Executable)
		providers = append(providers, Available{Descriptor: descriptor, Installed: err == nil, ExecutablePath: path})
	}
	sort.Slice(providers, func(first int, second int) bool {
		if (providers[first].Source == SourceBuiltIn) != (providers[second].Source == SourceBuiltIn) {
			return providers[first].Source == SourceBuiltIn
		}
		return providers[first].DisplayName < providers[second].DisplayName
	})
	return providers
}

// Provider sources.
const (
	SourceBuiltIn  = "builtIn"
	SourceSettings = "settings"
)
