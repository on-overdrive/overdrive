package reviews

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"os/exec"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

const (
	gitLabPublicSite = "https://gitlab.com"
	// gitLabDraftPrefix marks a draft merge request.
	gitLabDraftPrefix = "Draft:"
	// gitLabMergeCommitMethod is the merge method of a project that always
	// merges with a merge commit.
	gitLabMergeCommitMethod = "merge"
)

// gitLab talks to gitlab.com or to a self-managed GitLab site. Its merge
// requests are the pull requests of the other forges.
type gitLab struct {
	client  *http.Client
	siteURL string
	token   string
}

func (lab gitLab) request(method string, path string, body any) apiRequest {
	return apiRequest{
		service: "GitLab",
		method:  method,
		address: lab.siteURL + "/api" + path,
		// Personal access tokens and the OAuth tokens of glab both go there.
		authorization: "Bearer " + lab.token,
		body:          body,
	}
}

func (lab gitLab) call(method string, path string, body any, target any) error {
	return call(lab.client, lab.request(method, "/v4"+path, body), target)
}

func (lab gitLab) graphQL(query string, variables map[string]any, target any) ([]error, error) {
	return callGraphQL(lab.client, lab.request(http.MethodPost, "/graphql", nil), query, variables, target)
}

func (lab gitLab) profile() (accountProfile, error) {
	var user struct {
		Name        string `json:"name"`
		Email       string `json:"email"`
		CommitEmail string `json:"commit_email"`
	}
	err := lab.call(http.MethodGet, "/user", nil, &user)
	return accountProfile{name: user.Name, email: cmp.Or(user.CommitEmail, user.Email)}, err
}

func (lab gitLab) account() (string, error) {
	var user struct {
		Username string `json:"username"`
	}
	err := lab.call(http.MethodGet, "/user", nil, &user)
	return user.Username, err
}

// projectPath is the full path of a project, such as group/subgroup/api. On
// a site served under a path, the remotes over HTTP start with that path.
func (lab gitLab) projectPath(repository Repository) string {
	path := repository.Owner + "/" + repository.Name
	if site, err := url.Parse(lab.siteURL); err == nil {
		if prefix := strings.Trim(site.Path, "/"); prefix != "" {
			path = strings.TrimPrefix(path, prefix+"/")
		}
	}
	return path
}

func (lab gitLab) projectAddress(repository Repository) string {
	return "/projects/" + url.PathEscape(lab.projectPath(repository))
}

// pageURL is the address of a path GitLab gives, such as /acme/api/-/jobs/1,
// which already holds the path of the site.
func (lab gitLab) pageURL(path string) string {
	if path == "" {
		return ""
	}
	site, err := url.Parse(lab.siteURL)
	if err != nil {
		return ""
	}
	return site.Scheme + "://" + site.Host + path
}

func (lab gitLab) createPullRequest(repository Repository, request PullRequestRequest) (PullRequest, error) {
	title := request.Title
	if request.Draft && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(title)), strings.ToLower(gitLabDraftPrefix)) {
		title = gitLabDraftPrefix + " " + title
	}
	body := map[string]any{"title": title, "source_branch": request.Branch, "target_branch": request.BaseBranch, "description": request.Body}
	var created struct {
		Number       int    `json:"iid"`
		Title        string `json:"title"`
		Draft        bool   `json:"draft"`
		State        string `json:"state"`
		WebURL       string `json:"web_url"`
		TargetBranch string `json:"target_branch"`
		Author       struct {
			Username string `json:"username"`
		} `json:"author"`
	}
	if err := lab.call(http.MethodPost, lab.projectAddress(repository)+"/merge_requests", body, &created); err != nil {
		return PullRequest{}, err
	}
	return PullRequest{
		Number:     created.Number,
		Title:      created.Title,
		State:      gitLabPullRequestState(created.State, created.Draft),
		URL:        created.WebURL,
		BaseBranch: created.TargetBranch,
		Author:     created.Author.Username,
	}, nil
}

func gitLabPullRequestState(state string, draft bool) string {
	switch {
	case state == "merged":
		return PullRequestMerged
	case state == "closed":
		return PullRequestClosed
	case draft:
		return PullRequestDraft
	}
	// An open merge request is "locked" while GitLab merges it.
	return PullRequestOpen
}

// merge merges a merge request. GitLab squashes on demand, but the project
// decides between a merge commit and a linear history: asking for a rebase
// where the project makes merge commits is refused rather than ignored.
func (lab gitLab) merge(repository Repository, request MergeRequest) error {
	project := lab.projectAddress(repository)
	if request.Method == MergeMethodRebase {
		var settings struct {
			MergeMethod string `json:"merge_method"`
		}
		if err := lab.call(http.MethodGet, project, nil, &settings); err != nil {
			return err
		}
		if settings.MergeMethod == gitLabMergeCommitMethod {
			return failures.New(failures.KindInvalidInput, "this GitLab project merges with merge commits: choose another merge method, or fast-forward merges in the project settings")
		}
	}
	body := map[string]any{"squash": request.Method == MergeMethodSquash, "should_remove_source_branch": request.DeleteBranch}
	if request.HeadSHA != "" {
		body["sha"] = request.HeadSHA
	}
	address := project + "/merge_requests/" + strconv.Itoa(request.Number)
	err := lab.call(http.MethodPut, address+"/merge", body, nil)
	if !failures.Is(err, failures.KindConflict) {
		return err
	}
	// The refusal says little: the merge status tells what is missing.
	var detail struct {
		MergeStatus string `json:"detailed_merge_status"`
	}
	if lab.call(http.MethodGet, address, nil, &detail) != nil || detail.MergeStatus == "" || detail.MergeStatus == "mergeable" {
		return err
	}
	return failures.Wrap(failures.KindConflict, "GitLab does not merge it yet: "+strings.ReplaceAll(detail.MergeStatus, "_", " "), err)
}

// commitHasParent tells whether a commit was made from another one, as the
// merge commit a merged results pipeline runs on is made from the latest
// commit of the merge request.
func (lab gitLab) commitHasParent(repository Repository, sha string, parent string) (bool, error) {
	var commit struct {
		ParentIDs []string `json:"parent_ids"`
	}
	err := lab.call(http.MethodGet, lab.projectAddress(repository)+"/repository/commits/"+url.PathEscape(sha), nil, &commit)
	if err != nil && err != errNotFoundResponse {
		return false, err
	}
	for _, candidate := range commit.ParentIDs {
		if candidate == parent {
			return true, nil
		}
	}
	return false, nil
}

// gitLabCLIToken is the token the GitLab CLI holds for a site, or empty when
// it is not installed or not logged in there. It is asked as git asks for a
// credential, which renews an expired login.
func gitLabCLIToken(siteURL string) string {
	executable, err := executablelookup.Find("glab")
	if err != nil {
		return ""
	}
	site, err := url.Parse(siteURL)
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "auth", "git-credential", "get")
	command.Stdin = strings.NewReader("protocol=" + site.Scheme + "\nhost=" + site.Host + "\n\n")
	process.HideConsoleWindow(command)
	output, err := command.Output()
	if err != nil {
		return ""
	}
	return credentialPassword(string(output))
}

// credentialPassword reads the password of a git credential, one key=value
// per line.
func credentialPassword(credential string) string {
	for line := range strings.Lines(credential) {
		if password, found := strings.CutPrefix(strings.TrimSpace(line), "password="); found {
			return password
		}
	}
	return ""
}
