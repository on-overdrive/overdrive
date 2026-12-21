package reviews

import (
	"fmt"
	"net/http"
	"net/url"
)

const (
	gitHubPublicHost = "github.com"
	gitHubPublicAPI  = "https://api.github.com"
	gitHubAPIVersion = "2022-11-28"
)

// gitHub talks to github.com or to a GitHub Enterprise server.
type gitHub struct {
	client  *http.Client
	apiBase string
	token   string
}

// gitHubAPIBase is the API of a host: api.github.com, or /api/v3 of an
// Enterprise server.
func gitHubAPIBase(host string) string {
	if host == gitHubPublicHost {
		return gitHubPublicAPI
	}
	return "https://" + host + "/api/v3"
}

func (hub gitHub) call(method string, path string, body any, target any) error {
	return call(hub.client, apiRequest{
		service:       "GitHub",
		method:        method,
		address:       hub.apiBase + path,
		authorization: "Bearer " + hub.token,
		headers:       map[string]string{"Accept": "application/vnd.github+json", "X-GitHub-Api-Version": gitHubAPIVersion},
		body:          body,
	}, target)
}

func (hub gitHub) profile() (accountProfile, error) {
	var user struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := hub.call(http.MethodGet, "/user", nil, &user); err != nil {
		return accountProfile{}, err
	}
	email := user.Email
	// A private address is not given; GitHub links its no-reply one to the account.
	if email == "" && hub.apiBase == gitHubAPIBase(gitHubPublicHost) {
		email = fmt.Sprintf("%d+%s@users.noreply.%s", user.ID, user.Login, gitHubPublicHost)
	}
	return accountProfile{name: user.Name, email: email}, nil
}

func (hub gitHub) account() (string, error) {
	var user struct {
		Login string `json:"login"`
	}
	return user.Login, hub.call(http.MethodGet, "/user", nil, &user)
}

type gitHubPullRequest struct {
	Number   int     `json:"number"`
	Title    string  `json:"title"`
	State    string  `json:"state"`
	Draft    bool    `json:"draft"`
	MergedAt *string `json:"merged_at"`
	HTMLURL  string  `json:"html_url"`
	Base     struct {
		Ref string `json:"ref"`
	} `json:"base"`
	User struct {
		Login string `json:"login"`
	} `json:"user"`
}

func (pull gitHubPullRequest) toPullRequest() PullRequest {
	state := PullRequestOpen
	switch {
	case pull.MergedAt != nil:
		state = PullRequestMerged
	case pull.State == "closed":
		state = PullRequestClosed
	case pull.Draft:
		state = PullRequestDraft
	}
	mergedAt := ""
	if pull.MergedAt != nil {
		mergedAt = *pull.MergedAt
	}
	return PullRequest{Number: pull.Number, Title: pull.Title, State: state, URL: pull.HTMLURL, BaseBranch: pull.Base.Ref, Author: pull.User.Login, MergedAt: mergedAt}
}

// pullRequest is the open pull request of the branch, else its latest one.
func (hub gitHub) pullRequest(repository Repository, branch string) (*PullRequest, error) {
	query := url.Values{"head": {repository.Owner + ":" + branch}, "state": {"all"}, "per_page": {"10"}}
	var pulls []gitHubPullRequest
	if err := hub.call(http.MethodGet, repositoryPath(repository)+"/pulls?"+query.Encode(), nil, &pulls); err != nil {
		return nil, err
	}
	return pickPullRequest(convert(pulls, gitHubPullRequest.toPullRequest)), nil
}

func (hub gitHub) createPullRequest(repository Repository, request PullRequestRequest) (PullRequest, error) {
	body := map[string]any{"title": request.Title, "head": request.Branch, "base": request.BaseBranch, "body": request.Body, "draft": request.Draft}
	var pull gitHubPullRequest
	if err := hub.call(http.MethodPost, repositoryPath(repository)+"/pulls", body, &pull); err != nil {
		return PullRequest{}, err
	}
	return pull.toPullRequest(), nil
}

// build sums up the check runs and the commit statuses of the branch.
func (hub gitHub) build(repository Repository, branch string) (*Build, error) {
	reference := url.PathEscape(branch)
	var checks struct {
		CheckRuns []struct {
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
		} `json:"check_runs"`
	}
	if err := hub.call(http.MethodGet, repositoryPath(repository)+"/commits/"+reference+"/check-runs?per_page=100", nil, &checks); err != nil {
		if err == errNotFoundResponse {
			return nil, nil
		}
		return nil, err
	}
	var statuses struct {
		Statuses []struct {
			State string `json:"state"`
		} `json:"statuses"`
	}
	_ = hub.call(http.MethodGet, repositoryPath(repository)+"/commits/"+reference+"/status", nil, &statuses)

	states := []string{}
	for _, run := range checks.CheckRuns {
		states = append(states, checkRunState(run.Status, run.Conclusion))
	}
	for _, status := range statuses.Statuses {
		states = append(states, commitStatusState(status.State))
	}
	if len(states) == 0 {
		return nil, nil
	}
	status, summary := sumUp(states, "check")
	return &Build{
		Provider: ProviderGitHub,
		Name:     "GitHub checks",
		Status:   status,
		Summary:  summary,
		URL:      repository.URL + "/commits/" + reference,
	}, nil
}

func checkRunState(status string, conclusion string) string {
	if status != "completed" {
		if status == "queued" {
			return BuildPending
		}
		return BuildRunning
	}
	switch conclusion {
	case "success", "neutral", "skipped":
		return BuildPassing
	case "cancelled", "stale":
		return BuildAborted
	default:
		return BuildFailing
	}
}

func commitStatusState(state string) string {
	switch state {
	case "success":
		return BuildPassing
	case "pending":
		return BuildPending
	default:
		return BuildFailing
	}
}

func repositoryPath(repository Repository) string {
	return fmt.Sprintf("/repos/%s/%s", repository.Owner, repository.Name)
}
