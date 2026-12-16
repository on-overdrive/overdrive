package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/reviews"
)

// commandLineReviews reads the pull requests for the command line.
type commandLineReviews struct {
	service *reviews.Service
}

func (adapter commandLineReviews) Board() (any, error) {
	return adapter.service.LatestBoard()
}

func (adapter commandLineReviews) Review(task domain.Task) (any, error) {
	return adapter.service.Review(reviews.ReviewRequest{ProjectID: task.ProjectID, WorktreePath: task.WorktreePath, Branch: task.Branch})
}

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

func (adapter projectIdentifiers) ProjectFolders() map[string]string {
	list, err := adapter.repository.List()
	if err != nil {
		return nil
	}
	folders := map[string]string{}
	for _, project := range list {
		if project.GitRepository {
			folders[project.ID] = project.Path
		}
	}
	return folders
}
