package reviews

import (
	"net/http"
	"strings"
)

// gitea talks to a Gitea or Forgejo site.
type gitea struct {
	client  *http.Client
	siteURL string
	token   string
}

// draftPrefixes mark a work in progress pull request on Gitea.
var draftPrefixes = []string{"WIP:", "[WIP]"}

func (forge gitea) call(method string, path string, body any, target any) error {
	return call(forge.client, apiRequest{
		service:       "Gitea",
		method:        method,
		address:       forge.siteURL + "/api/v1" + path,
		authorization: "token " + forge.token,
		body:          body,
	}, target)
}

func (forge gitea) profile() (accountProfile, error) {
	var user struct {
		Login    string `json:"login"`
		FullName string `json:"full_name"`
		Email    string `json:"email"`
	}
	err := forge.call(http.MethodGet, "/user", nil, &user)
	return accountProfile{name: user.FullName, email: user.Email}, err
}

func (forge gitea) account() (string, error) {
	var user struct {
		Login string `json:"login"`
	}
	return user.Login, forge.call(http.MethodGet, "/user", nil, &user)
}

type giteaPullRequest struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Merged bool   `json:"merged"`
	// MergedAt is empty, or null, for a pull request not merged.
	MergedAt *string `json:"merged_at"`
	HTMLURL  string  `json:"html_url"`
	Base     struct {
		Ref string `json:"ref"`
	} `json:"base"`
	Head struct {
		Ref string `json:"ref"`
	} `json:"head"`
	User struct {
		Login string `json:"login"`
	} `json:"user"`
}

func (pull giteaPullRequest) toPullRequest() PullRequest {
	state := PullRequestOpen
	switch {
	case pull.Merged:
		state = PullRequestMerged
	case pull.State == "closed":
		state = PullRequestClosed
	case hasDraftPrefix(pull.Title):
		state = PullRequestDraft
	}
	mergedAt := ""
	if pull.Merged && pull.MergedAt != nil {
		mergedAt = *pull.MergedAt
	}
	return PullRequest{Number: pull.Number, Title: pull.Title, State: state, URL: pull.HTMLURL, BaseBranch: pull.Base.Ref, Author: pull.User.Login, MergedAt: mergedAt}
}

// pullRequest is the open pull request of the branch, else its latest one.
// Gitea cannot filter by head branch, so recent pull requests are scanned.
func (forge gitea) pullRequest(repository Repository, branch string) (*PullRequest, error) {
	var pulls []giteaPullRequest
	path := "/repos/" + repository.Owner + "/" + repository.Name + "/pulls?state=all&sort=recentupdate&limit=50"
	if err := forge.call(http.MethodGet, path, nil, &pulls); err != nil {
		return nil, err
	}
	ofBranch := []PullRequest{}
	for _, pull := range pulls {
		if pull.Head.Ref == branch {
			ofBranch = append(ofBranch, pull.toPullRequest())
		}
	}
	return pickPullRequest(ofBranch), nil
}

func (forge gitea) createPullRequest(repository Repository, request PullRequestRequest) (PullRequest, error) {
	title := request.Title
	if request.Draft && !hasDraftPrefix(title) {
		title = draftPrefixes[0] + " " + title
	}
	body := map[string]any{"title": title, "head": request.Branch, "base": request.BaseBranch, "body": request.Body}
	var pull giteaPullRequest
	if err := forge.call(http.MethodPost, "/repos/"+repository.Owner+"/"+repository.Name+"/pulls", body, &pull); err != nil {
		return PullRequest{}, err
	}
	return pull.toPullRequest(), nil
}

func hasDraftPrefix(title string) bool {
	for _, prefix := range draftPrefixes {
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(title)), prefix) {
			return true
		}
	}
	return false
}
