package reviews

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

const (
	// boardPageSize is the most pull requests Gitea returns at once.
	boardPageSize = 50
	// boardMaximumPages bounds each search, so a busy site stays quick.
	boardMaximumPages = 4
	// boardParallelReadings is how many pull requests are detailed at once.
	boardParallelReadings = 4
)

// Searches of the board and the role of the account in their results.
var boardSearches = []struct {
	filter string
	role   string
}{
	{filter: "created", role: RoleAuthor},
	{filter: "review_requested", role: RoleReviewer},
	{filter: "assigned", role: RoleReviewer},
	{filter: "reviewed", role: RoleReviewer},
}

// Combined commit states of Gitea, as build states.
var giteaCommitStates = map[string]string{
	"success": BuildPassing,
	"pending": BuildPending,
	"warning": BuildUnstable,
	"failure": BuildFailing,
	"error":   BuildFailing,
}

type giteaIssue struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	HTMLURL   string `json:"html_url"`
	Comments  int    `json:"comments"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
	Repository struct {
		Name  string `json:"name"`
		Owner string `json:"owner"`
	} `json:"repository"`
	PullRequest *struct {
		Draft bool `json:"draft"`
	} `json:"pull_request"`
}

type giteaPullRequestDetail struct {
	Mergeable          bool `json:"mergeable"`
	Draft              bool `json:"draft"`
	Additions          int  `json:"additions"`
	Deletions          int  `json:"deletions"`
	ChangedFiles       int  `json:"changed_files"`
	RequestedReviewers []struct {
		Login string `json:"login"`
	} `json:"requested_reviewers"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
	Head struct {
		Ref string `json:"ref"`
		Sha string `json:"sha"`
	} `json:"head"`
}

// boardEntry is a pull request found by a search, before its details.
type boardEntry struct {
	issue giteaIssue
	role  string
}

// host is the host name of the site, which the remotes of its repositories
// point to.
func (forge gitea) host() string {
	site, err := url.Parse(forge.siteURL)
	if err != nil {
		return ""
	}
	return strings.ToLower(site.Hostname())
}

// searchPullRequests lists the open pull requests matching a filter of the
// account, such as created or review_requested.
func (forge gitea) searchPullRequests(filter string) ([]giteaIssue, error) {
	found := []giteaIssue{}
	for page := 1; page <= boardMaximumPages; page++ {
		query := url.Values{
			"type":  {"pulls"},
			"state": {"open"},
			filter:  {"true"},
			"limit": {fmt.Sprint(boardPageSize)},
			"page":  {fmt.Sprint(page)},
		}
		var issues []giteaIssue
		if err := forge.call(http.MethodGet, "/repos/issues/search?"+query.Encode(), nil, &issues); err != nil {
			return found, err
		}
		found = append(found, issues...)
		if len(issues) < boardPageSize {
			break
		}
	}
	return found, nil
}

// boardEntries runs every search and keeps each pull request once; one the
// account wrote stays with the authored ones.
func (forge gitea) boardEntries() ([]boardEntry, []error) {
	entries := []boardEntry{}
	positions := map[string]int{}
	problems := []error{}
	for _, search := range boardSearches {
		issues, err := forge.searchPullRequests(search.filter)
		if err != nil {
			problems = append(problems, err)
		}
		for _, issue := range issues {
			if issue.PullRequest == nil {
				continue
			}
			key := strings.ToLower(issue.Repository.Owner + "/" + issue.Repository.Name + "#" + fmt.Sprint(issue.Number))
			if _, seen := positions[key]; seen {
				continue
			}
			positions[key] = len(entries)
			entries = append(entries, boardEntry{issue: issue, role: search.role})
		}
	}
	return entries, problems
}

// cachedPullRequest is the review state of a pull request at one moment:
// it stays true as long as Gitea reports the same update time and the same
// number of comments. Only the checks are read again, since a commit status
// does not change the update time of the pull request.
type cachedPullRequest struct {
	updatedAt string
	comments  int
	pull      BoardPullRequest
	headSha   string
}

// boardCache maps the key of a pull request, such as acme/api#12, to its
// latest review state.
type boardCache map[string]cachedPullRequest

func (cached cachedPullRequest) matches(issue giteaIssue) bool {
	return cached.updatedAt == issue.UpdatedAt && cached.comments == issue.Comments
}

func issueKey(issue giteaIssue) string {
	return fmt.Sprintf("%s#%d", repositoryKey(issue.Repository.Owner, issue.Repository.Name), issue.Number)
}

func issueRepositoryPath(issue giteaIssue) string {
	return "/repos/" + url.PathEscape(issue.Repository.Owner) + "/" + url.PathEscape(issue.Repository.Name)
}

// boardPullRequest gives the review state and the checks of a pull request,
// reading its details, reviews and comments only when the cache is out of
// date. The new cache entry is nil when something could not be read.
func (forge gitea) boardPullRequest(issue giteaIssue, account string, cached *cachedPullRequest) (BoardPullRequest, *cachedPullRequest, []error) {
	var pull BoardPullRequest
	var headSha string
	problems := []error{}
	if cached != nil && cached.matches(issue) {
		pull, headSha = cached.pull, cached.headSha
	} else {
		pull, headSha, problems = forge.reviewState(issue, account)
	}
	// The title and the draft mark come from the search, always fresh.
	pull.Title, pull.Draft = issue.Title, pull.Draft || issue.PullRequest.Draft || hasDraftPrefix(issue.Title)

	var entry *cachedPullRequest
	if len(problems) == 0 {
		entry = &cachedPullRequest{updatedAt: issue.UpdatedAt, comments: issue.Comments, pull: pull, headSha: headSha}
	}
	checks := noChecks
	if headSha != "" {
		read, err := forge.checks(issueRepositoryPath(issue), headSha)
		if err != nil {
			problems = append(problems, err)
		}
		checks = read
	}
	checks.applyTo(&pull)
	return pull, entry, problems
}

// reviewState reads the details, reviews and comments of a pull request.
// What cannot be read is returned while the rest is kept.
func (forge gitea) reviewState(issue giteaIssue, account string) (BoardPullRequest, string, []error) {
	repositoryPath := issueRepositoryPath(issue)
	number := fmt.Sprint(issue.Number)
	pull := BoardPullRequest{
		Number:    issue.Number,
		Title:     issue.Title,
		URL:       issue.HTMLURL,
		Author:    issue.User.Login,
		CreatedAt: issue.CreatedAt,
		UpdatedAt: issue.UpdatedAt,
		Comments:  issue.Comments,
	}
	problems := []error{}

	var detail giteaPullRequestDetail
	if err := forge.call(http.MethodGet, repositoryPath+"/pulls/"+number, nil, &detail); err != nil {
		problems = append(problems, err)
	} else {
		pull.Branch, pull.BaseBranch = detail.Head.Ref, detail.Base.Ref
		pull.Draft = detail.Draft
		pull.HasConflicts = !detail.Mergeable
		pull.Additions, pull.Deletions, pull.ChangedFiles = detail.Additions, detail.Deletions, detail.ChangedFiles
	}

	activity := reviewActivity{author: issue.User.Login, account: account}
	for _, reviewer := range detail.RequestedReviewers {
		activity.requestedReviewers = append(activity.requestedReviewers, reviewer.Login)
	}
	if err := forge.call(http.MethodGet, repositoryPath+"/pulls/"+number+"/reviews", nil, &activity.reviews); err != nil {
		problems = append(problems, err)
	}
	if issue.Comments > 0 {
		if err := forge.call(http.MethodGet, repositoryPath+"/issues/"+number+"/comments", nil, &activity.comments); err != nil {
			problems = append(problems, err)
		}
	}
	summarizeReviews(&pull, activity)
	return pull, detail.Head.Sha, problems
}

// checks reads the combined status of a commit: its state, and each status
// for the summary and the failing ones.
func (forge gitea) checks(repositoryPath string, sha string) (boardChecks, error) {
	var status struct {
		State      string `json:"state"`
		TotalCount int    `json:"total_count"`
		Statuses   []struct {
			Status    string `json:"status"`
			Context   string `json:"context"`
			TargetURL string `json:"target_url"`
		} `json:"statuses"`
	}
	err := forge.call(http.MethodGet, repositoryPath+"/commits/"+sha+"/status", nil, &status)
	if err == errNotFoundResponse {
		return noChecks, nil
	}
	if err != nil {
		return noChecks, err
	}
	state, known := giteaCommitStates[status.State]
	if !known || status.TotalCount == 0 {
		return noChecks, nil
	}
	checks := make([]namedCheck, 0, len(status.Statuses))
	for _, commitStatus := range status.Statuses {
		checks = append(checks, namedCheck{name: commitStatus.Context, state: giteaCommitStates[commitStatus.Status], url: commitStatus.TargetURL})
	}
	result := sumUpChecks(checks, "")
	// The combined state is the reference: the list may be cut short.
	result.state = state
	return result, nil
}

// board reads every pull request of the account, a few at a time, reusing
// the cache of the previous reading. It returns the new cache.
func (forge gitea) board(account string, cache boardCache) ([]BoardPullRequest, []string, boardCache, []error) {
	entries, problems := forge.boardEntries()
	pulls := make([]BoardPullRequest, len(entries))
	cacheEntries := make([]*cachedPullRequest, len(entries))
	var lock sync.Mutex
	var workers sync.WaitGroup
	queue := make(chan int)
	for range boardParallelReadings {
		workers.Go(func() {
			for position := range queue {
				issue := entries[position].issue
				var cached *cachedPullRequest
				if entry, found := cache[issueKey(issue)]; found {
					cached = &entry
				}
				pull, entry, readingProblems := forge.boardPullRequest(issue, account, cached)
				pulls[position], cacheEntries[position] = pull, entry
				lock.Lock()
				problems = append(problems, readingProblems...)
				lock.Unlock()
			}
		})
	}
	for position := range entries {
		queue <- position
	}
	close(queue)
	workers.Wait()

	roles := make([]string, len(entries))
	nextCache := boardCache{}
	for position, entry := range entries {
		roles[position] = entry.role
		if cacheEntries[position] != nil {
			nextCache[issueKey(entry.issue)] = *cacheEntries[position]
		}
		owner, name := entry.issue.Repository.Owner, entry.issue.Repository.Name
		pulls[position].Repository = Repository{
			Provider: ProviderGitea,
			Host:     forge.host(),
			Owner:    owner,
			Name:     name,
			URL:      strings.TrimSuffix(forge.siteURL, "/") + "/" + owner + "/" + name,
		}
	}
	return pulls, roles, nextCache, problems
}
