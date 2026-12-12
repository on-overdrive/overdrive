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

// forgeReading is what one forge gave to the board.
type forgeReading struct {
	pulls    []BoardPullRequest
	roles    []string
	problems []error
}

// readBoard reads every connected forge. A forge that cannot be read at all
// becomes a problem of the board, unless no forge could be read.
func (service *Service) readBoard() (PullRequestBoard, error) {
	board := PullRequestBoard{Accounts: []BoardAccount{}, Authored: []BoardPullRequest{}, ToReview: []BoardPullRequest{}, Problems: []string{}}
	accounts, cache, generation := service.watcher.cached()
	nextAccounts := map[string]string{}
	var nextCache boardCache
	readings := []forgeReading{}
	failed := []error{}

	// login is the cached account of a forge, else the one its token gives.
	login := func(provider string, host string, read func() (string, error)) (string, bool) {
		key := provider + ":" + host
		account := accounts[key]
		if account == "" {
			var err error
			if account, err = read(); err != nil {
				failed = append(failed, err)
				return "", false
			}
		}
		nextAccounts[key] = account
		board.Accounts = append(board.Accounts, BoardAccount{Provider: provider, Host: host, Login: account})
		return account, true
	}

	if service.giteaConnected() {
		forge, err := service.gitea()
		if err != nil {
			return board, err
		}
		if account, ok := login(ProviderGitea, forge.host(), forge.account); ok {
			pulls, roles, giteaCache, problems := forge.board(account, cache)
			nextCache = giteaCache
			readings = append(readings, forgeReading{pulls: pulls, roles: roles, problems: problems})
		}
	}
	for _, host := range service.gitHubBoardHosts() {
		hub, err := service.gitHub(host)
		if err != nil {
			continue
		}
		if account, ok := login(ProviderGitHub, host, hub.account); ok {
			pulls, roles, problems := hub.board(account, host)
			readings = append(readings, forgeReading{pulls: pulls, roles: roles, problems: problems})
		}
	}

	if service.gitLabConnected() {
		lab, err := service.gitLab()
		if err != nil {
			return board, err
		}
		if account, ok := login(ProviderGitLab, hostNameOf(lab.siteURL), lab.account); ok {
			pulls, roles, problems := lab.board(account)
			readings = append(readings, forgeReading{pulls: pulls, roles: roles, problems: problems})
		}
	}

	if len(readings) == 0 {
		if len(failed) > 0 {
			return board, failed[0]
		}
		return board, failures.New(failures.KindInvalidInput, "connect GitHub, GitLab or Gitea in the settings")
	}
	service.watcher.keep(generation, nextAccounts, nextCache)

	seenProblems := map[string]bool{}
	addProblem := func(problem error) {
		message := readableMessage(problem)
		if problem != errNotFoundResponse && !seenProblems[message] {
			seenProblems[message] = true
			board.Problems = append(board.Problems, message)
		}
	}
	for _, problem := range failed {
		addProblem(problem)
	}
	projectOf := service.projectsByRepository()
	for _, reading := range readings {
		for _, problem := range reading.problems {
			addProblem(problem)
		}
		for position, pull := range reading.pulls {
			pull.ProjectID = projectOf[hostedRepositoryKey(pull.Repository)]
			if reading.roles[position] == RoleAuthor {
				board.Authored = append(board.Authored, pull)
			} else {
				board.ToReview = append(board.ToReview, pull)
			}
		}
	}
	sortByUpdate(board.Authored)
	sortByUpdate(board.ToReview)
	return board, nil
}

// gitHubBoardHosts is the GitHub host the board reads: the Enterprise server
// when one is set, as the connection test does, else github.com. A host
// without a token, saved or lent by the GitHub CLI, is left out.
func (service *Service) gitHubBoardHosts() []string {
	host := gitHubPublicHost
	if enterprise := service.store.setting(gitHubEnterpriseKey); enterprise != "" {
		if hostName := hostNameOf(enterprise); hostName != "" {
			host = hostName
		}
	}
	if service.store.gitHubToken(host) == "" {
		return nil
	}
	return []string{host}
}

// projectsByRepository maps the repository of each project on a known forge
// to its ID.
func (service *Service) projectsByRepository() map[string]string {
	projectOf := map[string]string{}
	ctx := context.Background()
	for projectID, folder := range service.projects.ProjectFolders() {
		repository, err := remoteRepository(ctx, folder)
		if err != nil || service.providerOf(repository.Host) == "" {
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
