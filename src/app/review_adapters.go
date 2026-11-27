package app

import "github.com/overdrive-app/overdrive/src/features/projects"

// projectIdentifiers lists the projects whose Jenkins jobs the settings show.
type projectIdentifiers struct {
	repository *projects.Repository
}

func (adapter projectIdentifiers) ProjectIDs() []string {
	list, err := adapter.repository.List()
	if err != nil {
		return nil
	}
	identifiers := make([]string, 0, len(list))
	for _, project := range list {
		identifiers = append(identifiers, project.ID)
	}
	return identifiers
}
