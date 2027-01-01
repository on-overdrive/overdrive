package reviews

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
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
	// builds tells when a build of a task ends.
	builds *buildFinishWatch
	// jenkinsJobs keeps the jobs of the Jenkins server, to detect the job of
	// each project.
	jenkinsJobs *jenkinsJobList
	// environment reads a variable of the environment, where a Jenkins server
	// may be named.
	environment func(name string) string
	// merges notes the pull requests the tasks merged; nil notes none.
	merges       MergeRecorder
	pullRequests PullRequestObserver
}

// NewService returns the reviews service.
func NewService(settings SettingsStore, secrets SecretStore, projects ProjectLister, publisher eventbus.Publisher) *Service {
	return &Service{
		store:     &credentialStore{settings: settings, secrets: secrets, cliToken: gitHubCLIToken, gitLabCLIToken: gitLabCLIToken},
		projects:  projects,
		client:    &http.Client{},
		publisher: publisher,
		watcher:   newBoardWatcher(),
		builds:    newBuildFinishWatch(),

		jenkinsJobs: &jenkinsJobList{},
		environment: os.Getenv,
	}
}

// Configuration returns the connections, without the tokens.
func (service *Service) Configuration() Configuration {
	return service.store.configuration(service.projects.ProjectIDs(), service.projects.ProjectFolders(), detectJenkins(service.environment))
}

// Save stores the connection of a service.
func (service *Service) Save(request ConnectionRequest) error {
	if err := service.store.save(request); err != nil {
		return err
	}
	if request.Service == ProviderJenkins {
		service.jenkinsJobs.forget()
	}
	if isForge(request.Service) {
		service.watcher.forget()
		service.watcher.wake()
	}
	return nil
}

// Disconnect forgets the connection of a service.
func (service *Service) Disconnect(serviceName string) error {
	if isForge(serviceName) {
		service.watcher.forget()
	}
	return service.store.disconnect(serviceName)
}

// SetJenkinsJob sets the Jenkins job of a project; empty removes it.
func (service *Service) SetJenkinsJob(projectID string, job string) error {
	return service.store.settings.Set(jenkinsJobKeyPrefix+projectID, strings.Trim(strings.TrimSpace(job), "/"))
}

// SetJenkinsEnabled reads the builds of a project, or stops reading them.
func (service *Service) SetJenkinsEnabled(projectID string, enabled bool) error {
	value := "true"
	if enabled {
		value = ""
	}
	return service.store.settings.Set(jenkinsDisabledKeyPrefix+projectID, value)
}

// UseDetectedJenkins connects the Jenkins server the environment names.
func (service *Service) UseDetectedJenkins() error {
	request := detectedJenkinsRequest(service.environment)
	if request.SiteURL == "" {
		return failures.New(failures.KindNotFound, "no Jenkins server is set in the environment")
	}
	return service.Save(request)
}

// DetectJenkinsJobs finds on the Jenkins server the job of each project
// without a chosen one, by the name of its repository. A project whose job
// is not found is left out.
func (service *Service) DetectJenkinsJobs() map[string]string {
	detected := map[string]string{}
	server, err := service.jenkins()
	if err != nil {
		return detected
	}
	ctx := context.Background()
	for projectID, folder := range service.projects.ProjectFolders() {
		if service.store.jenkinsDisabled(projectID) || service.store.setting(jenkinsJobKeyPrefix+projectID) != "" {
			continue
		}
		repository, err := remoteRepository(ctx, folder)
		if err != nil {
			continue
		}
		if job := matchJob(service.jenkinsJobs.read(server), repository); job != "" {
			detected[projectID] = job
		}
	}
	return detected
}

// jenkinsJobOf is the job of a project: the chosen one, else the one detected
// for its repository. It is empty when Jenkins is off for the project, or when
// no job is chosen and Jenkins is not connected.
func (service *Service) jenkinsJobOf(projectID string, repository Repository) string {
	if service.store.jenkinsDisabled(projectID) {
		return ""
	}
	if job := service.store.setting(jenkinsJobKeyPrefix + projectID); job != "" {
		return job
	}
	server, err := service.jenkins()
	if err != nil || repository.Name == "" {
		return ""
	}
	return matchJob(service.jenkinsJobs.read(server), repository)
}

// SetSonarProject sets the Sonar project of a project; empty goes back to
// the one its build files name.
func (service *Service) SetSonarProject(projectID string, projectKey string) error {
	return service.store.settings.Set(sonarProjectKeyPrefix+projectID, strings.TrimSpace(projectKey))
}

// sonarProjectOf is the Sonar project of a project: the chosen key, else the
// one the build files of the worktree name, else those of the project
// folder. The folder Sonar reads from is that of the build files.
func (service *Service) sonarProjectOf(projectID string, worktreePath string) sonarProject {
	detected := detectSonarProject(worktreePath)
	if detected.key == "" {
		detected = detectSonarProject(service.projects.ProjectFolders()[projectID])
	}
	if key := service.store.setting(sonarProjectKeyPrefix + projectID); key != "" {
		detected.key = key
	}
	return detected
}

// SonarIssues reads the open issues Sonar found on the pull request of a
// branch, or the new ones of the branch without a pull request.
func (service *Service) SonarIssues(request SonarIssuesRequest) (SonarIssues, error) {
	project := service.sonarProjectOf(request.ProjectID, request.WorktreePath)
	if project.key == "" {
		return SonarIssues{Issues: []SonarIssue{}}, nil
	}
	server, err := service.sonar()
	if err != nil {
		return SonarIssues{}, err
	}
	return server.issues(sonarTarget{projectKey: project.key, branch: request.Branch, pullRequest: request.PullRequestNumber, folder: project.folder})
}

// repositoryOfProject is the repository of the folder of a project, or none.
func (service *Service) repositoryOfProject(projectID string) Repository {
	folder, found := service.projects.ProjectFolders()[projectID]
	if !found {
		return Repository{}
	}
	repository, err := remoteRepository(context.Background(), folder)
	if err != nil {
		return Repository{}
	}
	return repository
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
	case ProviderGitLab:
		lab, err := service.gitLab()
		if err != nil {
			return "", err
		}
		return lab.account()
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
	case ProviderSonar:
		server, err := service.sonar()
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

	// A reading that failed tells nothing of the pull request. That of the builds
	// does not count: the pull request may be merged all the same.
	pullRequestRead := false
	readPullRequest := func(pull *PullRequest, err error) {
		problem(err)
		review.PullRequest = pull
		pullRequestRead = err == nil || err == errNotFoundResponse
	}

	switch review.Repository.Provider {
	case ProviderGitHub:
		hub, err := service.gitHub(repository.Host)
		if err != nil {
			problem(err)
			break
		}
		review.CanOpenPullRequest = true
		readPullRequest(hub.pullRequest(repository, request.Branch))
		build, err := hub.build(repository, request.Branch)
		problem(err)
		if build != nil {
			review.Builds = append(review.Builds, *build)
		}
	case ProviderGitLab:
		lab, err := service.gitLab()
		if err != nil {
			problem(err)
			break
		}
		review.CanOpenPullRequest = true
		pull, pipeline, err := lab.branch(repository, request.Branch)
		readPullRequest(pull, err)
		if err != nil {
			break
		}
		build, err := lab.build(repository, pull, pipeline)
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
		readPullRequest(forge.pullRequest(repository, request.Branch))
	}

	if job := service.jenkinsJobOf(request.ProjectID, repository); job != "" {
		server, err := service.jenkins()
		if err != nil {
			problem(err)
		} else {
			build, err := server.build(job, request.Branch, openPullRequestNumber(review.PullRequest))
			problem(err)
			if build != nil {
				review.Builds = append(review.Builds, *build)
			}
		}
	}
	if server, err := service.sonar(); err == nil {
		project := service.sonarProjectOf(request.ProjectID, request.WorktreePath)
		if project.key == "" {
			review.Builds = append(review.Builds, sonarWithoutProject())
		} else {
			gate, err := server.gate(sonarTarget{projectKey: project.key, branch: request.Branch, pullRequest: openPullRequestNumber(review.PullRequest)})
			problem(err)
			if gate != nil {
				review.Builds = append(review.Builds, *gate)
			}
		}
	}
	if request.TaskID != "" && service.publisher != nil {
		for _, finished := range service.builds.observe(request.TaskID, request.Branch, review.Builds) {
			service.publisher.Publish(domain.EventBuildFinished, finished)
		}
	}
	if pull := review.PullRequest; pull != nil && pull.State == PullRequestMerged && request.TaskID != "" && service.merges != nil {
		if err := service.merges.RecordMerge(request.TaskID, *pull); err != nil {
			slog.Error("recording a merged pull request", "error", err)
		}
	}
	if request.TaskID != "" && service.pullRequests != nil && pullRequestRead {
		state := ""
		if review.PullRequest != nil {
			state = review.PullRequest.State
		}
		service.pullRequests.ObservePullRequest(request.TaskID, state)
	}
	return review, nil
}

// PullRequestObserver learns the state of the pull request of a task each time
// it is read; it is empty without one.
type PullRequestObserver interface {
	ObservePullRequest(taskID string, state string)
}

// UsePullRequestObserver tells the observer of the pull requests read.
func UsePullRequestObserver(service *Service, observer PullRequestObserver) {
	service.pullRequests = observer
}

// MergeRecorder notes the pull request a task merged, each time it is read.
type MergeRecorder interface {
	RecordMerge(taskID string, pullRequest PullRequest) error
}

// UseMergeRecorder tells the recorder of the merged pull requests.
func UseMergeRecorder(service *Service, recorder MergeRecorder) {
	service.merges = recorder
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
	case ProviderGitLab:
		lab, err := service.gitLab()
		if err != nil {
			return PullRequest{}, err
		}
		return lab.createPullRequest(repository, request)
	case ProviderGitea:
		forge, err := service.gitea()
		if err != nil {
			return PullRequest{}, err
		}
		return forge.createPullRequest(repository, request)
	}
	return PullRequest{}, unknownForge(repository.Host)
}

// StartBuild starts the Jenkins job of a project for a branch.
func (service *Service) StartBuild(request BuildRequest) error {
	if service.store.jenkinsDisabled(request.ProjectID) {
		return failures.New(failures.KindInvalidInput, "Jenkins is turned off for this project in the settings")
	}
	job := service.jenkinsJobOf(request.ProjectID, service.repositoryOfProject(request.ProjectID))
	if job == "" {
		return failures.New(failures.KindInvalidInput, "choose the Jenkins job of the project in the settings")
	}
	server, err := service.jenkins()
	if err != nil {
		return err
	}
	return server.trigger(job, request.Branch, request.PullRequestNumber)
}

// isForge tells the services that host repositories from the build servers.
func isForge(serviceName string) bool {
	return serviceName == ProviderGitHub || serviceName == ProviderGitLab || serviceName == ProviderGitea
}

func unknownForge(host string) error {
	return failures.New(failures.KindInvalidInput, host+" is not a connected GitHub, GitLab or Gitea")
}

// openPullRequestNumber is the number of a pull request still open, or 0.
func openPullRequestNumber(pull *PullRequest) int {
	if pull == nil || (pull.State != PullRequestOpen && pull.State != PullRequestDraft) {
		return 0
	}
	return pull.Number
}

// providerOf is the connected forge hosting the repository; a GitHub or
// GitLab host without a token counts as none, so the review card stays hidden.
func (service *Service) providerOf(host string) string {
	switch {
	case service.store.isGitHubHost(host) && service.store.gitHubToken(host) != "":
		return ProviderGitHub
	case service.store.isGitLabHost(host) && service.store.gitLabToken() != "":
		return ProviderGitLab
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

func (service *Service) gitLab() (gitLab, error) {
	token := service.store.gitLabToken()
	if token == "" {
		return gitLab{}, failures.New(failures.KindInvalidInput, "connect GitLab in the settings, or log in with glab auth login")
	}
	return gitLab{client: service.client, siteURL: service.store.gitLabSite(), token: token}, nil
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

func (service *Service) sonar() (sonar, error) {
	token := service.store.secret(sonarTokenName)
	if token == "" {
		return sonar{}, failures.New(failures.KindInvalidInput, "connect Sonar in the settings")
	}
	site := service.store.setting(sonarSiteKey)
	if site == "" {
		site = sonarCloudSite
	}
	return sonar{client: service.client, siteURL: site, token: token}, nil
}

// readableMessage is the message of a failure, without its JSON envelope.
func readableMessage(err error) string {
	if failure, ok := err.(*failures.Failure); ok {
		return failure.Message
	}
	return err.Error()
}
