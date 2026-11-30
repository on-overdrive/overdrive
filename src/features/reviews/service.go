package reviews

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// ProjectLister gives the projects, whose Jenkins jobs the settings list and
// whose repositories the pull request board links to.
type ProjectLister interface {
	ProjectIDs() []string
	// ProjectFolders maps the ID of each git project to its folder.
	ProjectFolders() map[string]string
}

// Service lets the frontend connect the services, read where branches stand,
// open pull requests and start builds. It also watches the pull request
// board and publishes its changes.
type Service struct {
	store     *credentialStore
	projects  ProjectLister
	client    *http.Client
	publisher eventbus.Publisher
	watcher   *boardWatcher
}

// NewService returns the reviews service.
func NewService(settings SettingsStore, secrets SecretStore, projects ProjectLister, publisher eventbus.Publisher) *Service {
	return &Service{
		store:     &credentialStore{settings: settings, secrets: secrets, cliToken: gitHubCLIToken},
		projects:  projects,
		client:    &http.Client{},
		publisher: publisher,
		watcher:   newBoardWatcher(),
	}
}

// Configuration returns the connections, without the tokens.
func (service *Service) Configuration() Configuration {
	return service.store.configuration(service.projects.ProjectIDs())
}

// Save stores the connection of a service.
func (service *Service) Save(request ConnectionRequest) error {
	if err := service.store.save(request); err != nil {
		return err
	}
	if request.Service == ProviderGitea || request.Service == ProviderGitHub {
		service.watcher.forget()
		service.watcher.wake()
	}
	return nil
}

// Disconnect forgets the connection of a service.
func (service *Service) Disconnect(serviceName string) error {
	if serviceName == ProviderGitea || serviceName == ProviderGitHub {
		service.watcher.forget()
	}
	return service.store.disconnect(serviceName)
}

// SetJenkinsJob sets the Jenkins job of a project; empty removes it.
func (service *Service) SetJenkinsJob(projectID string, job string) error {
	return service.store.settings.Set(jenkinsJobKeyPrefix+projectID, strings.Trim(strings.TrimSpace(job), "/"))
}

// TestConnection returns the account the connection of a service uses.
func (service *Service) TestConnection(serviceName string) (string, error) {
	switch serviceName {
	case ProviderGitHub:
		host := gitHubPublicHost
		if enterprise, err := url.Parse(service.store.setting(gitHubEnterpriseKey)); err == nil && enterprise.Host != "" {
			host = enterprise.Hostname()
		}
		hub, err := service.gitHub(host)
		if err != nil {
			return "", err
		}
		return hub.account()
	case ProviderGitea:
		forge, err := service.gitea()
		if err != nil {
			return "", err
		}
		return forge.account()
	case ProviderJenkins:
		server, err := service.jenkins()
		if err != nil {
			return "", err
		}
		return server.account()
	}
	return "", failures.New(failures.KindInvalidInput, "unknown service "+serviceName)
}

// Review tells where the branch of a workspace stands: its pull request and
// its builds. What cannot be read is listed in Problems.
func (service *Service) Review(request ReviewRequest) (Review, error) {
	review := Review{Builds: []Build{}, Problems: []string{}}
	repository, err := remoteRepository(context.Background(), request.WorktreePath)
	if err == nil {
		repository.Provider = service.providerOf(repository.Host)
		review.Repository = repository
	}
	problem := func(err error) {
		if err != nil && err != errNotFoundResponse {
			review.Problems = append(review.Problems, readableMessage(err))
		}
	}

	switch review.Repository.Provider {
	case ProviderGitHub:
		hub, err := service.gitHub(repository.Host)
		if err != nil {
			problem(err)
			break
		}
		review.CanOpenPullRequest = true
		pull, err := hub.pullRequest(repository, request.Branch)
		problem(err)
		review.PullRequest = pull
		build, err := hub.build(repository, request.Branch)
		problem(err)
		if build != nil {
			review.Builds = append(review.Builds, *build)
		}
	case ProviderGitea:
		forge, err := service.gitea()
		if err != nil {
			problem(err)
			break
		}
		review.CanOpenPullRequest = true
		pull, err := forge.pullRequest(repository, request.Branch)
		problem(err)
		review.PullRequest = pull
	}

	if job := service.store.setting(jenkinsJobKeyPrefix + request.ProjectID); job != "" {
		server, err := service.jenkins()
		if err != nil {
			problem(err)
		} else {
			build, err := server.build(job, request.Branch)
			problem(err)
			if build != nil {
				review.Builds = append(review.Builds, *build)
			}
		}
	}
	return review, nil
}

// OpenPullRequest opens a pull request for the branch of a workspace, which
// must be pushed first.
func (service *Service) OpenPullRequest(request PullRequestRequest) (PullRequest, error) {
	if strings.TrimSpace(request.Title) == "" {
		return PullRequest{}, failures.New(failures.KindInvalidInput, "give the pull request a title")
	}
	ctx := context.Background()
	repository, err := remoteRepository(ctx, request.WorktreePath)
	if err != nil {
		return PullRequest{}, err
	}
	if _, err := gitcommand.NewRunner(request.WorktreePath).Run(ctx, "show-ref", "--verify", "--quiet", "refs/remotes/"+originRemote+"/"+request.Branch); err != nil {
		return PullRequest{}, failures.New(failures.KindConflict, "push the branch before opening a pull request")
	}
	switch service.providerOf(repository.Host) {
	case ProviderGitHub:
		hub, err := service.gitHub(repository.Host)
		if err != nil {
			return PullRequest{}, err
		}
		return hub.createPullRequest(repository, request)
	case ProviderGitea:
		forge, err := service.gitea()
		if err != nil {
			return PullRequest{}, err
		}
		return forge.createPullRequest(repository, request)
	}
	return PullRequest{}, failures.New(failures.KindInvalidInput, repository.Host+" is neither GitHub nor the connected Gitea")
}

// StartBuild starts the Jenkins job of a project for a branch.
func (service *Service) StartBuild(request BuildRequest) error {
	job := service.store.setting(jenkinsJobKeyPrefix + request.ProjectID)
	if job == "" {
		return failures.New(failures.KindInvalidInput, "choose the Jenkins job of the project in the settings")
	}
	server, err := service.jenkins()
	if err != nil {
		return err
	}
	return server.trigger(job, request.Branch)
}

// providerOf is the connected forge hosting the repository; a GitHub host
// without a token counts as none, so the review card stays hidden.
func (service *Service) providerOf(host string) string {
	switch {
	case service.store.isGitHubHost(host) && service.store.gitHubToken(host) != "":
		return ProviderGitHub
	case service.store.isGiteaHost(host):
		return ProviderGitea
	}
	return ""
}

func (service *Service) gitHub(host string) (gitHub, error) {
	token := service.store.gitHubToken(host)
	if token == "" {
		return gitHub{}, failures.New(failures.KindInvalidInput, "connect GitHub in the settings, or log in with gh auth login")
	}
	return gitHub{client: service.client, apiBase: service.gitHubAPIBase(host), token: token}, nil
}

// gitHubAPIBase is the API of the host; an Enterprise server is reached at
// its configured address.
func (service *Service) gitHubAPIBase(host string) string {
	if enterprise := service.store.setting(gitHubEnterpriseKey); host != gitHubPublicHost && enterprise != "" {
		return enterprise + "/api/v3"
	}
	return gitHubAPIBase(host)
}

func (service *Service) gitea() (gitea, error) {
	site, token := service.store.setting(giteaSiteKey), service.store.secret(giteaTokenName)
	if site == "" || token == "" {
		return gitea{}, failures.New(failures.KindInvalidInput, "connect Gitea in the settings")
	}
	return gitea{client: service.client, siteURL: site, token: token}, nil
}

func (service *Service) jenkins() (jenkins, error) {
	site, token := service.store.setting(jenkinsSiteKey), service.store.secret(jenkinsTokenName)
	if site == "" || token == "" {
		return jenkins{}, failures.New(failures.KindInvalidInput, "connect Jenkins in the settings")
	}
	return jenkins{client: service.client, siteURL: site, user: service.store.setting(jenkinsUserKey), token: token}, nil
}

// readableMessage is the message of a failure, without its JSON envelope.
func readableMessage(err error) string {
	if failure, ok := err.(*failures.Failure); ok {
		return failure.Message
	}
	return err.Error()
}
