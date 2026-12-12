package reviews

import (
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// gitLabBoardPageSize is how many merge requests one search returns at
	// once; GitLab refuses queries that cost too much.
	gitLabBoardPageSize = 20
	// gitLabBoardMaximumPages bounds each search, so a busy account stays quick.
	gitLabBoardMaximumPages = 5
)

// Searches of the GitLab board and the role of the account in their results.
// A reviewer stays one after the review, so no search is needed for those.
var gitLabBoardSearches = []struct {
	field string
	role  string
}{
	{field: "authoredMergeRequests", role: RoleAuthor},
	{field: "reviewRequestedMergeRequests", role: RoleReviewer},
	{field: "assignedMergeRequests", role: RoleReviewer},
}

// gitLabBoardQuery reads a page of the open merge requests of a field of the
// account.
const gitLabBoardQuery = `query Board($first: Int!, $cursor: String) {
  currentUser {
    found: %s(state: opened, sort: UPDATED_DESC, first: $first, after: $cursor) {
      pageInfo { hasNextPage endCursor }
      nodes { ` + gitLabReviewFields + ` }
    }
  }
}`

// searchBoard lists the open merge requests of a field, page after page.
func (lab gitLab) searchBoard(field string) ([]gitLabMergeRequest, []error) {
	found := []gitLabMergeRequest{}
	problems := []error{}
	variables := map[string]any{"first": gitLabBoardPageSize}
	for range gitLabBoardMaximumPages {
		var page struct {
			CurrentUser *struct {
				Found struct {
					PageInfo struct {
						HasNextPage bool   `json:"hasNextPage"`
						EndCursor   string `json:"endCursor"`
					} `json:"pageInfo"`
					Nodes []*gitLabMergeRequest `json:"nodes"`
				} `json:"found"`
			} `json:"currentUser"`
		}
		pageProblems, err := lab.graphQL(fmt.Sprintf(gitLabBoardQuery, field), variables, &page)
		problems = append(problems, pageProblems...)
		if err != nil {
			return found, append(problems, err)
		}
		if page.CurrentUser == nil {
			return found, append(problems, failures.New(failures.KindInvalidInput, "GitLab denied access with this token"))
		}
		for _, request := range page.CurrentUser.Found.Nodes {
			if request != nil {
				found = append(found, *request)
			}
		}
		if !page.CurrentUser.Found.PageInfo.HasNextPage {
			break
		}
		variables["cursor"] = page.CurrentUser.Found.PageInfo.EndCursor
	}
	return found, problems
}

// board reads every open merge request of the account: the ones it wrote
// first, then the ones it reviews, each kept once.
func (lab gitLab) board(account string) ([]BoardPullRequest, []string, []error) {
	pulls, roles := []BoardPullRequest{}, []string{}
	problems := []error{}
	seen := map[string]bool{}
	for _, search := range gitLabBoardSearches {
		requests, searchProblems := lab.searchBoard(search.field)
		problems = append(problems, searchProblems...)
		for _, request := range requests {
			pull := lab.toBoardPullRequest(request, account)
			key := pullRequestKey(pull)
			if seen[key] {
				continue
			}
			seen[key] = true
			pulls, roles = append(pulls, pull), append(roles, search.role)
		}
	}
	return pulls, roles, problems
}

// toBoardPullRequest sums up a merge request found by a search.
func (lab gitLab) toBoardPullRequest(request gitLabMergeRequest, account string) BoardPullRequest {
	slash := strings.LastIndex(request.Project.FullPath, "/")
	pull := BoardPullRequest{
		Repository: Repository{
			Provider: ProviderGitLab,
			Host:     hostNameOf(lab.siteURL),
			Owner:    request.Project.FullPath[:max(slash, 0)],
			Name:     request.Project.FullPath[slash+1:],
			URL:      request.Project.WebURL,
		},
		Number:       request.number(),
		Title:        request.Title,
		URL:          request.WebURL,
		Author:       gitLabLogin(request.Author),
		Branch:       request.SourceBranch,
		BaseBranch:   request.TargetBranch,
		Draft:        request.Draft,
		HasConflicts: request.Conflicts,
		CreatedAt:    request.CreatedAt,
		UpdatedAt:    request.UpdatedAt,
		Comments:     request.NoteCount,
	}
	if stats := request.DiffStats; stats != nil {
		pull.Additions, pull.Deletions, pull.ChangedFiles = stats.Additions, stats.Deletions, stats.FileCount
	}
	summarizeReviews(&pull, request.reviewActivity(account, false))
	checks := noChecks
	if request.HeadPipeline != nil {
		checks, _ = lab.pipelineChecks(*request.HeadPipeline)
	}
	checks.applyTo(&pull)
	return pull
}
