package reviews

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// gitHubBoardPageSize is how many pull requests one search returns at
	// once; each comes with its reviews, comments and checks.
	gitHubBoardPageSize = 25
	// gitHubBoardMaximumPages bounds each search, so a busy account stays quick.
	gitHubBoardMaximumPages = 4
	// gitHubDeletedAuthor is the login GitHub shows for a deleted account.
	gitHubDeletedAuthor = "ghost"
)

// Searches of the GitHub board and the role of the account in their results.
var gitHubBoardSearches = []struct {
	qualifier string
	role      string
}{
	{qualifier: "author:@me", role: RoleAuthor},
	{qualifier: "review-requested:@me", role: RoleReviewer},
	{qualifier: "assignee:@me", role: RoleReviewer},
	{qualifier: "reviewed-by:@me", role: RoleReviewer},
}

// Review states of the GitHub API, as the Gitea ones the summary reads.
var gitHubReviewStates = map[string]string{
	"APPROVED":          giteaReviewApproved,
	"CHANGES_REQUESTED": giteaReviewChangesRequested,
	"COMMENTED":         giteaReviewComment,
	"PENDING":           giteaReviewPending,
}

// Rolled up states of the checks of a commit on GitHub, as build states.
var gitHubRollupStates = map[string]string{
	"SUCCESS":  BuildPassing,
	"PENDING":  BuildPending,
	"EXPECTED": BuildPending,
	"FAILURE":  BuildFailing,
	"ERROR":    BuildFailing,
}

// gitHubBoardQuery reads a page of open pull requests with everything a card
// of the board shows.
const gitHubBoardQuery = `query Board($search: String!, $first: Int!, $cursor: String) {
  search(query: $search, type: ISSUE, first: $first, after: $cursor) {
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on PullRequest {
        number title url isDraft createdAt updatedAt
        author { login }
        repository { name url owner { login } }
        headRefName baseRefName headRefOid
        mergeable additions deletions changedFiles
        reviewRequests(first: 20) {
          nodes { requestedReviewer { ... on User { login } ... on Bot { login } ... on Team { slug } } }
        }
        reviews(last: 50) { nodes { author { login } state body submittedAt commit { oid } } }
        comments(last: 20) { totalCount nodes { author { login } body createdAt } }
        commits(last: 1) {
          nodes { commit { statusCheckRollup {
            state
            contexts(first: 50) { nodes {
              __typename
              ... on CheckRun { name status conclusion detailsUrl }
              ... on StatusContext { context state targetUrl }
            } }
          } } }
        }
      }
    }
  }
}`

type gitHubLogin struct {
	Login string `json:"login"`
}

// gitHubBoardNode is a pull request found by a search of the board.
type gitHubBoardNode struct {
	Number     int          `json:"number"`
	Title      string       `json:"title"`
	URL        string       `json:"url"`
	IsDraft    bool         `json:"isDraft"`
	CreatedAt  string       `json:"createdAt"`
	UpdatedAt  string       `json:"updatedAt"`
	Author     *gitHubLogin `json:"author"`
	Repository struct {
		Name  string      `json:"name"`
		URL   string      `json:"url"`
		Owner gitHubLogin `json:"owner"`
	} `json:"repository"`
	HeadRefName    string `json:"headRefName"`
	BaseRefName    string `json:"baseRefName"`
	HeadRefOid     string `json:"headRefOid"`
	Mergeable      string `json:"mergeable"`
	Additions      int    `json:"additions"`
	Deletions      int    `json:"deletions"`
	ChangedFiles   int    `json:"changedFiles"`
	ReviewRequests struct {
		Nodes []struct {
			RequestedReviewer *struct {
				Login string `json:"login"`
				Slug  string `json:"slug"`
			} `json:"requestedReviewer"`
		} `json:"nodes"`
	} `json:"reviewRequests"`
	Reviews struct {
		Nodes []struct {
			Author      *gitHubLogin `json:"author"`
			State       string       `json:"state"`
			Body        string       `json:"body"`
			SubmittedAt string       `json:"submittedAt"`
			Commit      *struct {
				Oid string `json:"oid"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"reviews"`
	Comments struct {
		TotalCount int `json:"totalCount"`
		Nodes      []struct {
			Author    *gitHubLogin `json:"author"`
			Body      string       `json:"body"`
			CreatedAt string       `json:"createdAt"`
		} `json:"nodes"`
	} `json:"comments"`
	Commits struct {
		Nodes []struct {
			Commit struct {
				StatusCheckRollup *gitHubCheckRollup `json:"statusCheckRollup"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"commits"`
}

type gitHubCheckRollup struct {
	State    string `json:"state"`
	Contexts struct {
		Nodes []struct {
			Typename string `json:"__typename"`
			// A check run, such as a job of a workflow.
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			DetailsURL string `json:"detailsUrl"`
			// A commit status, as an external build server sets it.
			Context   string `json:"context"`
			State     string `json:"state"`
			TargetURL string `json:"targetUrl"`
		} `json:"nodes"`
	} `json:"contexts"`
}

type gitHubBoardPage struct {
	Search struct {
		PageInfo struct {
			HasNextPage bool   `json:"hasNextPage"`
			EndCursor   string `json:"endCursor"`
		} `json:"pageInfo"`
		// Nodes are null where GitHub hides a pull request, such as one of
		// an organization asking for a SAML login.
		Nodes []*gitHubBoardNode `json:"nodes"`
	} `json:"search"`
}

// graphQLAddress is the GraphQL endpoint next to the REST API: /graphql of
// api.github.com, /api/graphql of an Enterprise server.
func (hub gitHub) graphQLAddress() string {
	if base, enterprise := strings.CutSuffix(hub.apiBase, "/api/v3"); enterprise {
		return base + "/api/graphql"
	}
	return hub.apiBase + "/graphql"
}

// graphQL runs a query. Errors GitHub reports next to partial data are
// returned as problems; without any data, the first one is the failure.
func (hub gitHub) graphQL(query string, variables map[string]any, target any) ([]error, error) {
	var answer struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	err := call(hub.client, apiRequest{
		service:       "GitHub",
		method:        http.MethodPost,
		address:       hub.graphQLAddress(),
		authorization: "Bearer " + hub.token,
		headers:       map[string]string{"X-GitHub-Api-Version": gitHubAPIVersion},
		body:          map[string]any{"query": query, "variables": variables},
	}, &answer)
	if err != nil {
		return nil, err
	}
	problems := []error{}
	for _, graphQLError := range answer.Errors {
		problems = append(problems, failures.New(failures.KindConflict, "GitHub: "+graphQLError.Message))
	}
	if len(answer.Data) == 0 || string(answer.Data) == "null" {
		if len(problems) > 0 {
			return nil, problems[0]
		}
		return nil, failures.New(failures.KindConflict, "GitHub sent an unexpected answer")
	}
	if err := json.Unmarshal(answer.Data, target); err != nil {
		return problems, failures.Wrap(failures.KindConflict, "GitHub sent an unexpected answer", err)
	}
	return problems, nil
}

// searchBoard lists the open pull requests matching a qualifier, such as
// author:@me, page after page.
func (hub gitHub) searchBoard(qualifier string) ([]gitHubBoardNode, []error) {
	found := []gitHubBoardNode{}
	problems := []error{}
	variables := map[string]any{"search": "is:pr is:open archived:false " + qualifier, "first": gitHubBoardPageSize}
	for range gitHubBoardMaximumPages {
		var page gitHubBoardPage
		pageProblems, err := hub.graphQL(gitHubBoardQuery, variables, &page)
		problems = append(problems, pageProblems...)
		if err != nil {
			return found, append(problems, err)
		}
		for _, node := range page.Search.Nodes {
			if node != nil && node.Number > 0 {
				found = append(found, *node)
			}
		}
		if !page.Search.PageInfo.HasNextPage {
			break
		}
		variables["cursor"] = page.Search.PageInfo.EndCursor
	}
	return found, problems
}

// board reads every open pull request of the account on GitHub: the ones it
// wrote first, then the ones it reviews, each kept once.
func (hub gitHub) board(account string, host string) ([]BoardPullRequest, []string, []error) {
	pulls, roles := []BoardPullRequest{}, []string{}
	problems := []error{}
	seen := map[string]bool{}
	for _, search := range gitHubBoardSearches {
		nodes, searchProblems := hub.searchBoard(search.qualifier)
		problems = append(problems, searchProblems...)
		for _, node := range nodes {
			pull := node.toBoardPullRequest(account, host)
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

// toBoardPullRequest sums up a pull request found by a search.
func (node gitHubBoardNode) toBoardPullRequest(account string, host string) BoardPullRequest {
	pull := BoardPullRequest{
		Repository: Repository{
			Provider: ProviderGitHub,
			Host:     host,
			Owner:    node.Repository.Owner.Login,
			Name:     node.Repository.Name,
			URL:      node.Repository.URL,
		},
		Number:       node.Number,
		Title:        node.Title,
		URL:          node.URL,
		Author:       loginOf(node.Author),
		Branch:       node.HeadRefName,
		BaseBranch:   node.BaseRefName,
		Draft:        node.IsDraft || hasDraftPrefix(node.Title),
		HasConflicts: node.Mergeable == "CONFLICTING",
		CreatedAt:    node.CreatedAt,
		UpdatedAt:    node.UpdatedAt,
		Comments:     node.Comments.TotalCount,
		Additions:    node.Additions,
		Deletions:    node.Deletions,
		ChangedFiles: node.ChangedFiles,
	}
	summarizeReviews(&pull, node.reviewActivity(account))
	node.checks().applyTo(&pull)
	return pull
}

// reviewActivity gives the reviews and comments as the summary reads them;
// a review made on an older commit is outdated.
func (node gitHubBoardNode) reviewActivity(account string) reviewActivity {
	activity := reviewActivity{author: loginOf(node.Author), account: account}
	for _, request := range node.ReviewRequests.Nodes {
		if reviewer := request.RequestedReviewer; reviewer != nil {
			activity.requestedReviewers = append(activity.requestedReviewers, firstNonEmpty(reviewer.Login, reviewer.Slug))
		}
	}
	for _, gitHubReview := range node.Reviews.Nodes {
		review := forgeReview{State: gitHubReviewStates[gitHubReview.State], Body: gitHubReview.Body, SubmittedAt: gitHubReview.SubmittedAt}
		review.User.Login = loginOf(gitHubReview.Author)
		review.Dismissed = gitHubReview.State == "DISMISSED"
		review.Stale = gitHubReview.Commit != nil && node.HeadRefOid != "" && gitHubReview.Commit.Oid != node.HeadRefOid
		activity.reviews = append(activity.reviews, review)
	}
	for _, gitHubComment := range node.Comments.Nodes {
		comment := forgeComment{Body: gitHubComment.Body, CreatedAt: gitHubComment.CreatedAt}
		comment.User.Login = loginOf(gitHubComment.Author)
		activity.comments = append(activity.comments, comment)
	}
	return activity
}

// checks sums up the check runs and the commit statuses of the latest
// commit. A failure GitHub rolls up wins, even past the checks read.
func (node gitHubBoardNode) checks() boardChecks {
	if len(node.Commits.Nodes) == 0 || node.Commits.Nodes[0].Commit.StatusCheckRollup == nil {
		return noChecks
	}
	rollup := node.Commits.Nodes[0].Commit.StatusCheckRollup
	checks := []namedCheck{}
	for _, context := range rollup.Contexts.Nodes {
		switch context.Typename {
		case "CheckRun":
			checks = append(checks, namedCheck{
				name:  context.Name,
				state: checkRunState(strings.ToLower(context.Status), strings.ToLower(context.Conclusion)),
				url:   context.DetailsURL,
			})
		case "StatusContext":
			checks = append(checks, namedCheck{name: context.Context, state: gitHubStatusState(context.State), url: context.TargetURL})
		}
	}
	result := sumUpChecks(checks, node.URL+"/checks")
	rolledUp, known := gitHubRollupStates[rollup.State]
	switch {
	case len(checks) == 0 && known:
		result = boardChecks{state: rolledUp, failing: []string{}, url: node.URL + "/checks"}
	case rolledUp == BuildFailing:
		result.state = BuildFailing
	}
	return result
}

// gitHubStatusState is the build state of a commit status; an expected one
// has not been reported yet.
func gitHubStatusState(state string) string {
	if state == "EXPECTED" {
		return BuildPending
	}
	return commitStatusState(strings.ToLower(state))
}

func loginOf(author *gitHubLogin) string {
	if author == nil || author.Login == "" {
		return gitHubDeletedAuthor
	}
	return author.Login
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
