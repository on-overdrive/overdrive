package agents

// Service lets the frontend list the agents a task can use.
type Service struct {
	registry *Registry
}

// NewService returns the frontend facade of the registry.
func NewService(registry *Registry) *Service {
	return &Service{registry: registry}
}

// Providers returns every agent with whether it is installed.
func (service *Service) Providers() []Available {
	return service.registry.List()
}
