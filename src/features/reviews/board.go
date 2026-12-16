package reviews

import (
	"context"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Board reads the open pull requests of the accounts on GitHub, GitLab
// and Gitea again: the ones they wrote and the ones they review, each linked to the
// project of its repository. The reading is kept and its changes announced.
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

// forgeReading is what one account gave to the board.
type forgeReading struct {
	// login names the account in its problems, when its server has several.
	login    string
	pulls    []BoardPullRequest
	roles    []string
	problems []error
}

// readBoard reads every connected account. An account that cannot be read at
// all becomes a problem of the board, unless none could be read.
func (service *Service) readBoard() (PullRequestBoard, error) {
	board := PullRequestBoard{Accounts: []BoardAccount{}, Authored: []BoardPullRequest{}, ToReview: []BoardPullRequest{}, Problems: []string{}}
	connections, err := service.store.connections("")
	if err != nil {
		return board, err
	}
	caches, generation := service.watcher.cached()
	nextCaches := map[string]boardCache{}
	readings := []forgeReading{}
	failed := []error{}
	accounts := service.signIn(connections)
	accountsOnHost := map[string]int{}
	for _, account := range accounts {
		accountsOnHost[account.host()]++
	}
	for _, account := range accounts {
		client, err := service.clientOf(account.connection)
		if err == nil {
			err = account.err
		}
		if err != nil {
			failed = append(failed, err)
			continue
		}
		board.Accounts = append(board.Accounts, BoardAccount{Provider: account.Provider, Host: account.host(), Login: account.login})
		var reading forgeReading
		switch forge := client.(type) {
		case gitHub:
			reading.pulls, reading.roles, reading.problems = forge.board(account.login, account.host())
		case gitLab:
			reading.pulls, reading.roles, reading.problems = forge.board(account.login)
		case gitea:
			reading.pulls, reading.roles, nextCaches[account.ID], reading.problems = forge.board(account.login, caches[account.ID])
		}
		if accountsOnHost[account.host()] > 1 {
			reading.login = account.login
		}
		readings = append(readings, reading)
	}

	if len(readings) == 0 {
		if len(failed) > 0 {
			return board, failed[0]
		}
		return board, failures.New(failures.KindInvalidInput, "connect GitHub, GitLab or Gitea in the settings")
	}
	service.watcher.keep(generation, nextCaches)

	seenProblems := map[string]bool{}
	addProblem := func(login string, problem error) {
		if problem == errNotFoundResponse {
			return
		}
		message := readableMessage(problem)
		if login != "" {
			message = login + ": " + message
		}
		if !seenProblems[message] {
			seenProblems[message] = true
			board.Problems = append(board.Problems, message)
		}
	}
	for _, problem := range failed {
		addProblem("", problem)
	}
	for _, reading := range readings {
		for _, problem := range reading.problems {
			addProblem(reading.login, problem)
		}
	}
	projectOf := service.projectsByRepository()
	// Two accounts may see the same pull request: it is shown once, to its
	// author rather than to a reviewer.
	shown := map[string]bool{}
	pullsAs := func(wanted func(role string) bool) []BoardPullRequest {
		pulls := []BoardPullRequest{}
		for _, reading := range readings {
			for position, pull := range reading.pulls {
				key := pullRequestKey(pull)
				if !wanted(reading.roles[position]) || shown[key] {
					continue
				}
				shown[key] = true
				pull.ProjectID = projectOf[hostedRepositoryKey(pull.Repository)]
				pulls = append(pulls, pull)
			}
		}
		return pulls
	}
	board.Authored = pullsAs(func(role string) bool { return role == RoleAuthor })
	board.ToReview = pullsAs(func(role string) bool { return role != RoleAuthor })
	sortByUpdate(board.Authored)
	sortByUpdate(board.ToReview)
	return board, nil
}

// projectsByRepository maps the repository of each project on a known forge
// to its ID.
func (service *Service) projectsByRepository() map[string]string {
	projectOf := map[string]string{}
	// The caller read the accounts already: they can be read.
	accounts, _ := service.store.connections("")
	hosts := map[string]bool{}
	for _, account := range accounts {
		hosts[account.host()] = true
	}
	ctx := context.Background()
	for projectID, folder := range service.projects.ProjectFolders() {
		repository, err := remoteRepository(ctx, folder)
		if err != nil || !hosts[repository.Host] {
			continue
		}
		projectOf[hostedRepositoryKey(repository)] = projectID
	}
	return projectOf
}

func repositoryKey(owner string, name string) string {
	return strings.ToLower(owner + "/" + name)
}

// hostedRepositoryKey names a repository on its forge, such as
// github.com/acme/api.
func hostedRepositoryKey(repository Repository) string {
	return strings.ToLower(repository.Host) + "/" + repositoryKey(repository.Owner, repository.Name)
}
