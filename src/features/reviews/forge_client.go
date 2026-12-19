package reviews

import (
	"context"
	"net/http"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// forgeClient is an account on GitHub, GitLab or Gitea.
type forgeClient interface {
	// account returns the login the token belongs to.
	account() (string, error)
	// profile returns the name and email the account gives.
	profile() (accountProfile, error)
	// access tells what the account may do with a repository.
	access(repository Repository) (repositoryAccess, error)
	createPullRequest(repository Repository, request PullRequestRequest) (PullRequest, error)
	activity(repository Repository, branch string) (Activity, error)
	mergeState(repository Repository, branch string) (MergeState, error)
	merge(repository Repository, request MergeRequest) error
	authored(since time.Time) ([]AuthoredPullRequest, error)
}

// accountProfile is the name and email of an account, either may be empty.
type accountProfile struct {
	name  string
	email string
}

// repositoryAccess is what an account may do with a repository, least first.
type repositoryAccess int

const (
	accessNone repositoryAccess = iota
	accessRead
	accessWrite
)

// gitLabDeveloperAccess is the level from which a member may push.
const gitLabDeveloperAccess = 30

// clientOf opens an account.
func (service *Service) clientOf(account connection) (forgeClient, error) {
	if account.token == "" {
		return nil, failures.New(failures.KindInvalidInput, "connect "+forgeName(account.Provider)+" in the settings")
	}
	switch account.Provider {
	case ProviderGitHub:
		apiBase := gitHubAPIBase(account.host())
		if account.SiteURL != "" {
			apiBase = account.SiteURL + "/api/v3"
		}
		return gitHub{client: service.client, apiBase: apiBase, token: account.token}, nil
	case ProviderGitLab:
		return gitLab{client: service.client, siteURL: account.address(), token: account.token}, nil
	case ProviderGitea:
		return gitea{client: service.client, siteURL: account.SiteURL, token: account.token}, nil
	}
	return nil, failures.New(failures.KindInvalidInput, "unknown service "+account.Provider)
}

// forgeName is how a provider is written.
func forgeName(provider string) string {
	switch provider {
	case ProviderGitHub:
		return "GitHub"
	case ProviderGitLab:
		return "GitLab"
	}
	return "Gitea"
}

// clientOfWorktree opens the account to use for the repository of a worktree.
func (service *Service) clientOfWorktree(projectID string, worktreePath string) (forgeClient, Repository, error) {
	repository, err := remoteRepository(context.Background(), worktreePath)
	if err != nil {
		return nil, Repository{}, err
	}
	choice, err := service.accountFor(projectID, repository)
	if err != nil {
		return nil, Repository{}, err
	}
	if choice == nil {
		return nil, Repository{}, unknownForge(repository.Host)
	}
	client, err := service.clientOf(choice.connection)
	return client, repository, err
}

// permissionsAnswer is how GitHub and Gitea tell what the account may do
// with a repository it can read.
type permissionsAnswer struct {
	Permissions struct {
		Push bool `json:"push"`
	} `json:"permissions"`
}

func (answer permissionsAnswer) access(err error) (repositoryAccess, error) {
	switch {
	case err == errNotFoundResponse:
		return accessNone, nil
	case err != nil:
		return accessNone, err
	case answer.Permissions.Push:
		return accessWrite, nil
	}
	return accessRead, nil
}

func (hub gitHub) access(repository Repository) (repositoryAccess, error) {
	var answer permissionsAnswer
	err := hub.call(http.MethodGet, repositoryPath(repository), nil, &answer)
	return answer.access(err)
}

func (forge gitea) access(repository Repository) (repositoryAccess, error) {
	var answer permissionsAnswer
	err := forge.call(http.MethodGet, repositoryPath(repository), nil, &answer)
	return answer.access(err)
}

func (lab gitLab) access(repository Repository) (repositoryAccess, error) {
	type membership struct {
		AccessLevel int `json:"access_level"`
	}
	var answer struct {
		Permissions struct {
			Project *membership `json:"project_access"`
			Group   *membership `json:"group_access"`
		} `json:"permissions"`
	}
	err := lab.call(http.MethodGet, lab.projectAddress(repository), nil, &answer)
	var members permissionsAnswer
	for _, member := range []*membership{answer.Permissions.Project, answer.Permissions.Group} {
		if member != nil && member.AccessLevel >= gitLabDeveloperAccess {
			members.Permissions.Push = true
		}
	}
	return members.access(err)
}
