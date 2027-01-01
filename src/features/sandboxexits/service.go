package sandboxexits

// Service gives the interface the requests to answer and the grants to revoke.
type Service struct {
	gatekeeper *Gatekeeper
	repository *Repository
	projects   Projects
}

// NewService returns the service of the interface.
func NewService(gatekeeper *Gatekeeper, repository *Repository, projects Projects) *Service {
	return &Service{gatekeeper: gatekeeper, repository: repository, projects: projects}
}

// PendingExits returns the commands waiting for an answer, the oldest first.
func (service *Service) PendingExits() []Exit {
	return service.gatekeeper.Pending()
}

// Decide answers the request of an agent.
func (service *Service) Decide(exitID string, decision Decision) error {
	return service.gatekeeper.Decide(exitID, decision)
}

// Grants returns the commands allowed for a project, each with its name.
func (service *Service) Grants() ([]Grant, error) {
	grants, err := service.repository.Grants()
	if err != nil {
		return nil, err
	}
	for index, grant := range grants {
		grants[index].ProjectName = grant.ProjectID
		if name, err := service.projects.Name(grant.ProjectID); err == nil {
			grants[index].ProjectName = name
		}
	}
	return grants, nil
}

// RevokeGrant makes agents ask again.
func (service *Service) RevokeGrant(grantID string) error {
	return service.repository.DeleteGrant(grantID)
}
