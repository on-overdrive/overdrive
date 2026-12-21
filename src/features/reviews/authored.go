package reviews

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// authoredPageSize is how many pull requests a page holds: with only
	// their dates, they come many at once.
	authoredPageSize = 100
	// authoredMaximumPages bounds a reading; GitHub gives no more than a
	// thousand results to a search anyway.
	authoredMaximumPages = 10
	// authoredFirstAccountKeyPrefix keeps the first account read on a forge.
	authoredFirstAccountKeyPrefix = "reviews.authored.firstAccount."
)

// gitHubAuthoredQuery reads only when pull requests were opened and merged.
const gitHubAuthoredQuery = `query Authored($search: String!, $first: Int!, $cursor: String) {
  search(query: $search, type: ISSUE, first: $first, after: $cursor) {
    pageInfo { hasNextPage endCursor }
    nodes { ... on PullRequest { createdAt mergedAt } }
  }
}`

// gitLabAuthoredQuery reads only when merge requests were opened and merged.
const gitLabAuthoredQuery = `query Authored($since: Time!, $first: Int!, $cursor: String) {
  currentUser {
    authoredMergeRequests(updatedAfter: $since, sort: UPDATED_DESC, first: $first, after: $cursor) {
      pageInfo { hasNextPage endCursor }
      nodes { createdAt mergedAt }
    }
  }
}`

// AuthoredPullRequest tells when a pull request of the account was opened
// and merged; MergedAt is zero when it was not.
type AuthoredPullRequest struct {
	CreatedAt time.Time `json:"createdAt"`
	MergedAt  time.Time `json:"mergedAt"`
}

// AuthoredReading is what one forge told of the pull requests of the account.
type AuthoredReading struct {
	// Forge names the forge, such as github:github.com, followed by the login
	// when another account was read there first.
	Forge        string
	PullRequests []AuthoredPullRequest
	// Err is set when the forge could not be read whole.
	Err error
}

// authoredPage is a page of pull requests, as GitHub and GitLab answer it.
type authoredPage struct {
	PageInfo struct {
		HasNextPage bool   `json:"hasNextPage"`
		EndCursor   string `json:"endCursor"`
	} `json:"pageInfo"`
	// Nodes are null where the forge hides a pull request.
	Nodes []*AuthoredPullRequest `json:"nodes"`
}

// ReadAuthored reads the pull requests each account wrote on its forge, in any
// state, updated since a moment that depends on the forge and the account.
func ReadAuthored(service *Service, since func(forge string) time.Time) []AuthoredReading {
	accounts, err := service.store.connections("")
	if err != nil {
		return []AuthoredReading{{Err: err}}
	}
	readings := []AuthoredReading{}
	for _, account := range service.signIn(accounts) {
		reading := AuthoredReading{Forge: account.Provider + ":" + account.host(), Err: account.err}
		if account.err == nil {
			reading.Forge, reading.Err = service.authoredName(reading.Forge, account.login)
		}
		if reading.Err == nil {
			var client forgeClient
			if client, reading.Err = service.clientOf(account.connection); reading.Err == nil {
				reading.PullRequests, reading.Err = client.authored(since(reading.Forge))
			}
		}
		readings = append(readings, reading)
	}
	return readings
}

// authoredName names an account for what is counted from it. The first
// account read on a forge keeps the name of the forge alone, under which its
// pull requests were counted when a forge had only one; the others add their
// login, so that each account is counted once and apart.
func (service *Service) authoredName(forge string, login string) (string, error) {
	first := service.store.setting(authoredFirstAccountKeyPrefix + forge)
	if first == "" {
		return forge, service.store.settings.Set(authoredFirstAccountKeyPrefix+forge, login)
	}
	if strings.EqualFold(first, login) {
		return forge, nil
	}
	return forge + ":" + strings.ToLower(login), nil
}

func (hub gitHub) authored(since time.Time) ([]AuthoredPullRequest, error) {
	variables := map[string]any{
		"search": "is:pr author:@me sort:updated-desc updated:>=" + since.UTC().Format(time.RFC3339),
		"first":  authoredPageSize,
	}
	return authoredPages(variables, func() (authoredPage, error) {
		var answer struct {
			Search authoredPage `json:"search"`
		}
		// The problems are the pull requests GitHub hides, left out.
		_, err := hub.graphQL(gitHubAuthoredQuery, variables, &answer)
		return answer.Search, err
	})
}

func (lab gitLab) authored(since time.Time) ([]AuthoredPullRequest, error) {
	variables := map[string]any{"since": since.UTC().Format(time.RFC3339), "first": authoredPageSize}
	return authoredPages(variables, func() (authoredPage, error) {
		var answer struct {
			CurrentUser *struct {
				Authored authoredPage `json:"authoredMergeRequests"`
			} `json:"currentUser"`
		}
		if _, err := lab.graphQL(gitLabAuthoredQuery, variables, &answer); err != nil {
			return authoredPage{}, err
		}
		if answer.CurrentUser == nil {
			return authoredPage{}, failures.New(failures.KindInvalidInput, "GitLab denied access with this token")
		}
		return answer.CurrentUser.Authored, nil
	})
}

// authoredPages reads page after page, moving the cursor of the variables.
func authoredPages(variables map[string]any, read func() (authoredPage, error)) ([]AuthoredPullRequest, error) {
	found := []AuthoredPullRequest{}
	for range authoredMaximumPages {
		page, err := read()
		if err != nil {
			return found, err
		}
		for _, node := range page.Nodes {
			if node != nil {
				found = append(found, *node)
			}
		}
		if !page.PageInfo.HasNextPage {
			break
		}
		variables["cursor"] = page.PageInfo.EndCursor
	}
	return found, nil
}

func (forge gitea) authored(since time.Time) ([]AuthoredPullRequest, error) {
	found := []AuthoredPullRequest{}
	for page := 1; page <= authoredMaximumPages; page++ {
		query := url.Values{
			"type":    {"pulls"},
			"state":   {"all"},
			"created": {"true"},
			"since":   {since.UTC().Format(time.RFC3339)},
			"limit":   {fmt.Sprint(boardPageSize)},
			"page":    {fmt.Sprint(page)},
		}
		var issues []struct {
			CreatedAt   time.Time `json:"created_at"`
			PullRequest *struct {
				MergedAt time.Time `json:"merged_at"`
			} `json:"pull_request"`
		}
		if err := forge.call(http.MethodGet, "/repos/issues/search?"+query.Encode(), nil, &issues); err != nil {
			return found, err
		}
		for _, issue := range issues {
			if issue.PullRequest != nil {
				found = append(found, AuthoredPullRequest{CreatedAt: issue.CreatedAt, MergedAt: issue.PullRequest.MergedAt})
			}
		}
		if len(issues) < boardPageSize {
			break
		}
	}
	return found, nil
}
