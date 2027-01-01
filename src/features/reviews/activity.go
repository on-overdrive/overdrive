package reviews

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Activity is what a pull request asks of its author: whether it still
// merges, which checks of its latest commit fail, and what its reviewers
// said. It is what a babysitter reads to keep a pull request going.
type Activity struct {
	// PullRequest is the pull request of the branch, nil without one.
	PullRequest *PullRequest `json:"pullRequest"`
	// HeadSHA is the latest commit of the pull request.
	HeadSHA string `json:"headSha"`
	// HasConflicts tells that the forge cannot merge it as it is.
	HasConflicts bool `json:"hasConflicts"`
	// Checks is the combined state of the checks of the latest commit.
	Checks        string          `json:"checks"`
	FailingChecks []FailingCheck  `json:"failingChecks"`
	Feedback      []FeedbackEntry `json:"feedback"`
}

// FailingCheck is a check of the latest commit that failed.
type FailingCheck struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// FeedbackEntry is a comment or a review of someone else than the account,
// such as a person or an automated reviewer.
type FeedbackEntry struct {
	// ID is unique on the forge, so an entry is acted on once.
	ID     string `json:"id"`
	Author string `json:"author"`
	Body   string `json:"body"`
	// Path and Line place a comment on the code; empty for the conversation.
	Path      string    `json:"path"`
	Line      int       `json:"line"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
}

// HasForge reports whether the repository of a worktree is on a connected
// forge, so that failing to read it is a failure rather than nothing to read.
func HasForge(service *Service, worktreePath string) bool {
	repository, err := remoteRepository(context.Background(), worktreePath)
	return err == nil && service.providerOf(repository.Host) != ""
}

// ReadActivity reads what the pull request of the branch of a worktree asks
// for, on GitHub, GitLab or Gitea. It is a function rather than a method so that the
// frontend cannot call it.
func ReadActivity(service *Service, worktreePath string, branch string) (Activity, error) {
	repository, err := remoteRepository(context.Background(), worktreePath)
	if err != nil {
		return Activity{}, err
	}
	switch service.providerOf(repository.Host) {
	case ProviderGitHub:
		hub, err := service.gitHub(repository.Host)
		if err != nil {
			return Activity{}, err
		}
		return hub.activity(repository, branch)
	case ProviderGitLab:
		lab, err := service.gitLab()
		if err != nil {
			return Activity{}, err
		}
		return lab.activity(repository, branch)
	case ProviderGitea:
		forge, err := service.gitea()
		if err != nil {
			return Activity{}, err
		}
		return forge.activity(repository, branch)
	}
	return Activity{}, unknownForge(repository.Host)
}

func (hub gitHub) activity(repository Repository, branch string) (Activity, error) {
	activity := Activity{Checks: BuildNone, FailingChecks: []FailingCheck{}, Feedback: []FeedbackEntry{}}
	pull, err := hub.pullRequest(repository, branch)
	if err != nil || pull == nil {
		return activity, err
	}
	activity.PullRequest = pull
	if pull.State != PullRequestOpen && pull.State != PullRequestDraft {
		return activity, nil
	}
	path := repositoryPath(repository)
	number := strconv.Itoa(pull.Number)

	var detail struct {
		Mergeable *bool `json:"mergeable"`
		Head      struct {
			Sha string `json:"sha"`
		} `json:"head"`
	}
	if err := hub.call(http.MethodGet, path+"/pulls/"+number, nil, &detail); err != nil {
		return activity, err
	}
	activity.HeadSHA = detail.Head.Sha
	// GitHub computes mergeability in the background: unknown is not a conflict.
	activity.HasConflicts = detail.Mergeable != nil && !*detail.Mergeable

	checks, err := hub.commitChecks(repository, detail.Head.Sha)
	if err != nil {
		return activity, err
	}
	activity.Checks, activity.FailingChecks = checks.state, failingOf(checks.all)

	account, err := hub.account()
	if err != nil {
		return activity, err
	}
	feedback, err := hub.feedback(path, number, account)
	if err != nil {
		return activity, err
	}
	activity.Feedback = feedback
	return activity, nil
}

// checksOfCommit are the checks of a commit, with their sum.
type checksOfCommit struct {
	state string
	all   []namedCheck
}

func (hub gitHub) commitChecks(repository Repository, sha string) (checksOfCommit, error) {
	path := repositoryPath(repository) + "/commits/" + url.PathEscape(sha)
	var runs struct {
		CheckRuns []struct {
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			HTMLURL    string `json:"html_url"`
		} `json:"check_runs"`
	}
	if err := hub.call(http.MethodGet, path+"/check-runs?per_page=100", nil, &runs); err != nil && err != errNotFoundResponse {
		return checksOfCommit{}, err
	}
	var statuses struct {
		Statuses []struct {
			Context   string `json:"context"`
			State     string `json:"state"`
			TargetURL string `json:"target_url"`
		} `json:"statuses"`
	}
	if err := hub.call(http.MethodGet, path+"/status", nil, &statuses); err != nil && err != errNotFoundResponse {
		return checksOfCommit{}, err
	}
	checks := []namedCheck{}
	for _, run := range runs.CheckRuns {
		checks = append(checks, namedCheck{name: run.Name, state: checkRunState(run.Status, run.Conclusion), url: run.HTMLURL})
	}
	for _, status := range statuses.Statuses {
		checks = append(checks, namedCheck{name: status.Context, state: commitStatusState(status.State), url: status.TargetURL})
	}
	return checksOfCommit{state: sumUpChecks(checks, "").state, all: checks}, nil
}

// gitHubComment is a comment of the conversation, a comment on the code or
// the text of a review.
type gitHubComment struct {
	ID      int64  `json:"id"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	// CreatedAt dates comments; SubmittedAt dates reviews.
	CreatedAt   time.Time `json:"created_at"`
	SubmittedAt time.Time `json:"submitted_at"`
	Path        string    `json:"path"`
	Line        int       `json:"line"`
	State       string    `json:"state"`
	User        struct {
		Login string `json:"login"`
	} `json:"user"`
}

func (hub gitHub) feedback(path string, number string, account string) ([]FeedbackEntry, error) {
	sources := []struct {
		kind    string
		address string
	}{
		{"comment", path + "/issues/" + number + "/comments?per_page=100"},
		{"code", path + "/pulls/" + number + "/comments?per_page=100"},
		{"review", path + "/pulls/" + number + "/reviews?per_page=100"},
	}
	entries := []FeedbackEntry{}
	for _, source := range sources {
		var comments []gitHubComment
		if err := hub.call(http.MethodGet, source.address, nil, &comments); err != nil {
			return nil, err
		}
		for _, comment := range comments {
			created := comment.CreatedAt
			if source.kind == "review" {
				// An approval says nothing to change, and a review without
				// text has its comments on the code.
				if comment.State == "APPROVED" || comment.State == "PENDING" {
					continue
				}
				created = comment.SubmittedAt
			}
			entries = appendFeedback(entries, account, FeedbackEntry{
				ID:        source.kind + ":" + strconv.FormatInt(comment.ID, 10),
				Author:    comment.User.Login,
				Body:      comment.Body,
				Path:      comment.Path,
				Line:      comment.Line,
				URL:       comment.HTMLURL,
				CreatedAt: created,
			})
		}
	}
	return sortedFeedback(entries), nil
}

func (forge gitea) activity(repository Repository, branch string) (Activity, error) {
	activity := Activity{Checks: BuildNone, FailingChecks: []FailingCheck{}, Feedback: []FeedbackEntry{}}
	pull, err := forge.pullRequest(repository, branch)
	if err != nil || pull == nil {
		return activity, err
	}
	activity.PullRequest = pull
	if pull.State != PullRequestOpen && pull.State != PullRequestDraft {
		return activity, nil
	}
	path := "/repos/" + repository.Owner + "/" + repository.Name
	number := strconv.Itoa(pull.Number)

	var detail struct {
		Mergeable bool `json:"mergeable"`
		Head      struct {
			Sha string `json:"sha"`
		} `json:"head"`
	}
	if err := forge.call(http.MethodGet, path+"/pulls/"+number, nil, &detail); err != nil {
		return activity, err
	}
	activity.HeadSHA = detail.Head.Sha
	activity.HasConflicts = !detail.Mergeable

	checks, err := forge.commitChecks(path, detail.Head.Sha)
	if err != nil {
		return activity, err
	}
	activity.Checks, activity.FailingChecks = checks.state, failingOf(checks.all)

	account, err := forge.account()
	if err != nil {
		return activity, err
	}
	feedback, err := forge.feedback(path, number, account)
	if err != nil {
		return activity, err
	}
	activity.Feedback = feedback
	return activity, nil
}

func (forge gitea) commitChecks(repositoryPath string, sha string) (checksOfCommit, error) {
	// The combined status holds the latest status of each context.
	var combined struct {
		State    string `json:"state"`
		Statuses []struct {
			Status    string `json:"status"`
			Context   string `json:"context"`
			TargetURL string `json:"target_url"`
		} `json:"statuses"`
	}
	err := forge.call(http.MethodGet, repositoryPath+"/commits/"+sha+"/status", nil, &combined)
	if err == errNotFoundResponse {
		return checksOfCommit{state: BuildNone}, nil
	}
	if err != nil {
		return checksOfCommit{}, err
	}
	checks := []namedCheck{}
	for _, status := range combined.Statuses {
		checks = append(checks, namedCheck{name: status.Context, state: giteaCommitStates[status.Status], url: status.TargetURL})
	}
	return checksOfCommit{state: sumUpChecks(checks, "").state, all: checks}, nil
}

// giteaComment is a comment of the conversation, a review or a comment of a
// review on the code.
type giteaComment struct {
	ID          int64     `json:"id"`
	Body        string    `json:"body"`
	HTMLURL     string    `json:"html_url"`
	CreatedAt   time.Time `json:"created_at"`
	SubmittedAt time.Time `json:"submitted_at"`
	State       string    `json:"state"`
	Path        string    `json:"path"`
	Position    int       `json:"position"`
	// Resolver is set once a comment on the code was resolved.
	Resolver *struct {
		Login string `json:"login"`
	} `json:"resolver"`
	User struct {
		Login string `json:"login"`
	} `json:"user"`
}

func (forge gitea) feedback(path string, number string, account string) ([]FeedbackEntry, error) {
	entries := []FeedbackEntry{}
	var comments []giteaComment
	if err := forge.call(http.MethodGet, path+"/issues/"+number+"/comments", nil, &comments); err != nil {
		return nil, err
	}
	for _, comment := range comments {
		entries = appendFeedback(entries, account, FeedbackEntry{
			ID: "comment:" + strconv.FormatInt(comment.ID, 10), Author: comment.User.Login,
			Body: comment.Body, URL: comment.HTMLURL, CreatedAt: comment.CreatedAt,
		})
	}
	var reviews []giteaComment
	if err := forge.call(http.MethodGet, path+"/pulls/"+number+"/reviews", nil, &reviews); err != nil {
		return nil, err
	}
	for _, review := range reviews {
		if review.State == "APPROVED" || review.State == "PENDING" || review.State == "REQUEST_REVIEW" {
			continue
		}
		entries = appendFeedback(entries, account, FeedbackEntry{
			ID: "review:" + strconv.FormatInt(review.ID, 10), Author: review.User.Login,
			Body: review.Body, URL: review.HTMLURL, CreatedAt: review.SubmittedAt,
		})
		var codeComments []giteaComment
		reviewPath := fmt.Sprintf("%s/pulls/%s/reviews/%d/comments", path, number, review.ID)
		if err := forge.call(http.MethodGet, reviewPath, nil, &codeComments); err != nil {
			return nil, err
		}
		for _, comment := range codeComments {
			if comment.Resolver != nil {
				continue
			}
			entries = appendFeedback(entries, account, FeedbackEntry{
				ID: "code:" + strconv.FormatInt(comment.ID, 10), Author: comment.User.Login,
				Body: comment.Body, Path: comment.Path, Line: comment.Position,
				URL: comment.HTMLURL, CreatedAt: comment.CreatedAt,
			})
		}
	}
	return sortedFeedback(entries), nil
}

// appendFeedback keeps an entry with something to say, from someone else
// than the account: its own comments, such as those an agent posts in its
// name, are not feedback.
func appendFeedback(entries []FeedbackEntry, account string, entry FeedbackEntry) []FeedbackEntry {
	if strings.TrimSpace(entry.Body) == "" || strings.EqualFold(entry.Author, account) {
		return entries
	}
	return append(entries, entry)
}

func sortedFeedback(entries []FeedbackEntry) []FeedbackEntry {
	sort.SliceStable(entries, func(left, right int) bool {
		return entries[left].CreatedAt.Before(entries[right].CreatedAt)
	})
	return entries
}

func failingOf(checks []namedCheck) []FailingCheck {
	failing := []FailingCheck{}
	for _, check := range checks {
		if check.state == BuildFailing {
			failing = append(failing, FailingCheck{Name: check.name, URL: check.url})
		}
	}
	return failing
}
