package reviews

import (
	"context"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Board reads the open pull requests of the Gitea account again: the ones
// it wrote and the ones it reviews, each linked to the project of its
// repository. The reading is kept and its changes announced.
func (service *Service) Board() (PullRequestBoard, error) {
	if !service.BoardSettings().Enabled {
		return PullRequestBoard{}, failures.New(failures.KindInvalidInput, "turn the pull request board on in the settings")
	}
	service.watcher.reading.Lock()
	defer service.watcher.reading.Unlock()
	board, err := service.readBoard()
	if err != nil {
		return board, err
	}
	service.recordBoard(board)
	return board, nil
}

func (service *Service) readBoard() (PullRequestBoard, error) {
	board := PullRequestBoard{Authored: []BoardPullRequest{}, ToReview: []BoardPullRequest{}, Problems: []string{}}
	forge, err := service.gitea()
	if err != nil {
		return board, err
	}
	account, cache, generation := service.watcher.cached()
	if account == "" {
		if account, err = forge.account(); err != nil {
			return board, err
		}
	}
	board.Account = account

	pulls, roles, nextCache, problems := forge.board(account, cache)
	service.watcher.keep(generation, account, nextCache)
	seenProblems := map[string]bool{}
	for _, problem := range problems {
		message := readableMessage(problem)
		if problem != errNotFoundResponse && !seenProblems[message] {
			seenProblems[message] = true
			board.Problems = append(board.Problems, message)
		}
	}

	projectOf := service.projectsByRepository()
	for position, pull := range pulls {
		pull.ProjectID = projectOf[repositoryKey(pull.Repository.Owner, pull.Repository.Name)]
		if roles[position] == RoleAuthor {
			board.Authored = append(board.Authored, pull)
		} else {
			board.ToReview = append(board.ToReview, pull)
		}
	}
	sortByUpdate(board.Authored)
	sortByUpdate(board.ToReview)
	return board, nil
}

// projectsByRepository maps the Gitea repository of each project to its ID.
func (service *Service) projectsByRepository() map[string]string {
	projectOf := map[string]string{}
	ctx := context.Background()
	for projectID, folder := range service.projects.ProjectFolders() {
		repository, err := remoteRepository(ctx, folder)
		if err != nil || !service.store.isGiteaHost(repository.Host) {
			continue
		}
		projectOf[repositoryKey(repository.Owner, repository.Name)] = projectID
	}
	return projectOf
}

func repositoryKey(owner string, name string) string {
	return strings.ToLower(owner + "/" + name)
}
