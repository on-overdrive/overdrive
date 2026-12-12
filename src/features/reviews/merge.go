package reviews

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Ways to merge a pull request.
const (
	MergeMethodMerge  = "merge"
	MergeMethodSquash = "squash"
	MergeMethodRebase = "rebase"
)

// Review states as the GitHub API names them.
const (
	gitHubReviewApproved         = "APPROVED"
	gitHubReviewChangesRequested = "CHANGES_REQUESTED"
	gitHubReviewCommented        = "COMMENTED"
	gitHubReviewDismissed        = "DISMISSED"
)

// MergeState is what merging the pull request of a branch depends on.
type MergeState struct {
	// PullRequest is the pull request of the branch, nil without one.
	PullRequest *PullRequest `json:"pullRequest"`
	HeadSHA     string       `json:"headSha"`
	// HasConflicts tells that the forge cannot merge it as it is.
	HasConflicts bool `json:"hasConflicts"`
	// Checks is the combined state of the checks of the latest commit.
	Checks string `json:"checks"`
	// Approvals counts the reviewers whose approval covers the latest
	// commit; ChangesRequested those who ask for changes.
	Approvals        int `json:"approvals"`
	ChangesRequested int `json:"changesRequested"`
}

// MergeRequest merges the pull request of the branch of a worktree.
type MergeRequest struct {
	WorktreePath string
	Branch       string
	Number       int
	// HeadSHA is the commit the decision was made on: the forge refuses the
	// merge if the branch moved since.
	HeadSHA string
	// Method is merge, squash or rebase.
	Method       string
	DeleteBranch bool
}

// ReadMergeState reads what merging the pull request of a branch depends on,
// on GitHub, GitLab or Gitea. It is a function rather than a method so that the
// frontend cannot call it.
func ReadMergeState(service *Service, worktreePath string, branch string) (MergeState, error) {
	repository, err := remoteRepository(context.Background(), worktreePath)
	if err != nil {
		return MergeState{}, err
	}
	switch service.providerOf(repository.Host) {
	case ProviderGitHub:
		hub, err := service.gitHub(repository.Host)
		if err != nil {
			return MergeState{}, err
		}
		return hub.mergeState(repository, branch)
	case ProviderGitLab:
		lab, err := service.gitLab()
		if err != nil {
			return MergeState{}, err
		}
		return lab.mergeState(repository, branch)
	case ProviderGitea:
		forge, err := service.gitea()
		if err != nil {
			return MergeState{}, err
		}
		return forge.mergeState(repository, branch)
	}
	return MergeState{}, unknownForge(repository.Host)
}

// MergePullRequest merges a pull request on GitHub, GitLab or Gitea. It is a
// function rather than a method so that the frontend cannot call it.
func MergePullRequest(service *Service, request MergeRequest) error {
	if request.Method != MergeMethodMerge && request.Method != MergeMethodSquash && request.Method != MergeMethodRebase {
		return failures.New(failures.KindInvalidInput, "unknown merge method")
	}
	repository, err := remoteRepository(context.Background(), request.WorktreePath)
	if err != nil {
		return err
	}
	switch service.providerOf(repository.Host) {
	case ProviderGitHub:
		hub, err := service.gitHub(repository.Host)
		if err != nil {
			return err
		}
		return hub.merge(repository, request)
	case ProviderGitLab:
		lab, err := service.gitLab()
		if err != nil {
			return err
		}
		return lab.merge(repository, request)
	case ProviderGitea:
		forge, err := service.gitea()
		if err != nil {
			return err
		}
		return forge.merge(repository, request)
	}
	return unknownForge(repository.Host)
}

func (hub gitHub) mergeState(repository Repository, branch string) (MergeState, error) {
	state := MergeState{Checks: BuildNone}
	pull, err := hub.pullRequest(repository, branch)
	if err != nil || pull == nil {
		return state, err
	}
	state.PullRequest = pull
	if pull.State != PullRequestOpen && pull.State != PullRequestDraft {
		return state, nil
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
		return state, err
	}
	state.HeadSHA = detail.Head.Sha
	state.HasConflicts = detail.Mergeable != nil && !*detail.Mergeable

	checks, err := hub.commitChecks(repository, detail.Head.Sha)
	if err != nil {
		return state, err
	}
	state.Checks = checks.state

	var reviews []struct {
		State    string `json:"state"`
		CommitID string `json:"commit_id"`
		User     struct {
			Login string `json:"login"`
		} `json:"user"`
	}
	if err := hub.call(http.MethodGet, path+"/pulls/"+number+"/reviews?per_page=100", nil, &reviews); err != nil {
		return state, err
	}
	converted := make([]forgeReview, 0, len(reviews))
	for _, review := range reviews {
		var entry forgeReview
		entry.User.Login = review.User.Login
		entry.Stale = review.CommitID != "" && review.CommitID != detail.Head.Sha
		switch review.State {
		case gitHubReviewApproved:
			entry.State = giteaReviewApproved
		case gitHubReviewChangesRequested:
			entry.State = giteaReviewChangesRequested
		case gitHubReviewCommented:
			entry.State = giteaReviewComment
		case gitHubReviewDismissed:
			entry.Dismissed = true
		default:
			continue
		}
		converted = append(converted, entry)
	}
	state.Approvals, state.ChangesRequested = countReviews(pull.Author, converted)
	return state, nil
}

func (forge gitea) mergeState(repository Repository, branch string) (MergeState, error) {
	state := MergeState{Checks: BuildNone}
	pull, err := forge.pullRequest(repository, branch)
	if err != nil || pull == nil {
		return state, err
	}
	state.PullRequest = pull
	if pull.State != PullRequestOpen && pull.State != PullRequestDraft {
		return state, nil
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
		return state, err
	}
	state.HeadSHA = detail.Head.Sha
	state.HasConflicts = !detail.Mergeable

	checks, err := forge.commitChecks(path, detail.Head.Sha)
	if err != nil {
		return state, err
	}
	state.Checks = checks.state

	var reviews []forgeReview
	if err := forge.call(http.MethodGet, path+"/pulls/"+number+"/reviews", nil, &reviews); err != nil {
		return state, err
	}
	state.Approvals, state.ChangesRequested = countReviews(pull.Author, reviews)
	return state, nil
}

// countReviews counts the reviewers who approve the latest commit and those
// who ask for changes, from their latest review: an approval given before
// the latest commit does not count.
func countReviews(author string, reviews []forgeReview) (int, int) {
	var pull BoardPullRequest
	summarizeReviews(&pull, reviewActivity{author: author, reviews: reviews})
	approvals, changesRequested := 0, 0
	for _, reviewer := range pull.Reviewers {
		switch {
		case reviewer.State == ReviewerApproved && !reviewer.Outdated:
			approvals++
		case reviewer.State == ReviewerChangesRequested:
			changesRequested++
		}
	}
	return approvals, changesRequested
}

func (hub gitHub) merge(repository Repository, request MergeRequest) error {
	path := repositoryPath(repository)
	body := map[string]any{"merge_method": request.Method}
	if request.HeadSHA != "" {
		body["sha"] = request.HeadSHA
	}
	if err := hub.call(http.MethodPut, path+"/pulls/"+strconv.Itoa(request.Number)+"/merge", body, nil); err != nil {
		return err
	}
	if request.DeleteBranch {
		// The merge is done: a branch left behind is no failure.
		_ = hub.call(http.MethodDelete, path+"/git/refs/heads/"+escapeSegments(request.Branch), nil, nil)
	}
	return nil
}

func (forge gitea) merge(repository Repository, request MergeRequest) error {
	body := map[string]any{"Do": request.Method, "delete_branch_after_merge": request.DeleteBranch}
	if request.HeadSHA != "" {
		body["head_commit_id"] = request.HeadSHA
	}
	return forge.call(http.MethodPost, "/repos/"+repository.Owner+"/"+repository.Name+"/pulls/"+strconv.Itoa(request.Number)+"/merge", body, nil)
}

// escapeSegments escapes each part of a branch name, keeping its slashes.
func escapeSegments(branch string) string {
	segments := strings.Split(branch, "/")
	for index, segment := range segments {
		segments[index] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}
