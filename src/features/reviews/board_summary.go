package reviews

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

// Review states as the Gitea API names them.
const (
	giteaReviewApproved         = "APPROVED"
	giteaReviewChangesRequested = "REQUEST_CHANGES"
	giteaReviewComment          = "COMMENT"
	giteaReviewRequested        = "REQUEST_REVIEW"
	giteaReviewPending          = "PENDING"
	feedbackComment             = "comment"
)

// claudeMarker finds Claude in a login or a message, such as the signature
// "Generated with Claude Code" or a claude-bot account.
var claudeMarker = regexp.MustCompile(`(?i)\bclaude\b`)

type forgeReview struct {
	User struct {
		Login string `json:"login"`
	} `json:"user"`
	State       string `json:"state"`
	Body        string `json:"body"`
	Stale       bool   `json:"stale"`
	Dismissed   bool   `json:"dismissed"`
	SubmittedAt string `json:"submitted_at"`
}

type forgeComment struct {
	User struct {
		Login string `json:"login"`
	} `json:"user"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

// reviewActivity is what reviewers and commenters said on a pull request.
type reviewActivity struct {
	author             string
	account            string
	requestedReviewers []string
	reviews            []forgeReview
	comments           []forgeComment
}

// summarizeReviews fills the reviewers, the decision, the account's own
// review, the Claude mark and the latest feedback of a pull request.
func summarizeReviews(pull *BoardPullRequest, activity reviewActivity) {
	reviewers := map[string]*Reviewer{}
	order := []string{}
	reviewerOf := func(login string) *Reviewer {
		if reviewer, found := reviewers[login]; found {
			return reviewer
		}
		reviewer := &Reviewer{Login: login, State: ReviewerNone}
		reviewers[login] = reviewer
		order = append(order, login)
		return reviewer
	}

	for _, review := range activity.reviews {
		if claudeMarker.MatchString(review.User.Login) || claudeMarker.MatchString(review.Body) {
			pull.ReviewedByClaude = true
		}
		login := review.User.Login
		if review.Dismissed || review.State == giteaReviewPending || strings.EqualFold(login, activity.author) {
			continue
		}
		reviewer := reviewerOf(login)
		switch review.State {
		case giteaReviewApproved:
			reviewer.State, reviewer.Outdated = ReviewerApproved, review.Stale
		case giteaReviewChangesRequested:
			reviewer.State, reviewer.Outdated = ReviewerChangesRequested, review.Stale
		case giteaReviewComment:
			// A comment does not undo an approval or a change request.
			if reviewer.State == ReviewerNone || reviewer.State == ReviewerRequested {
				reviewer.State, reviewer.Outdated = ReviewerCommented, review.Stale
			}
		case giteaReviewRequested:
			if reviewer.State == ReviewerNone {
				reviewer.State = ReviewerRequested
			}
		}
		if review.State != giteaReviewRequested {
			pull.LatestFeedback = laterFeedback(pull.LatestFeedback, activity.account, login, review.SubmittedAt, review.State)
		}
	}
	for _, login := range activity.requestedReviewers {
		if reviewer := reviewerOf(login); reviewer.State == ReviewerNone {
			reviewer.State = ReviewerRequested
		}
	}
	for _, comment := range activity.comments {
		if claudeMarker.MatchString(comment.User.Login) || claudeMarker.MatchString(comment.Body) {
			pull.ReviewedByClaude = true
		}
		pull.LatestFeedback = laterFeedback(pull.LatestFeedback, activity.account, comment.User.Login, comment.CreatedAt, feedbackComment)
	}

	pull.Reviewers = make([]Reviewer, 0, len(order))
	pull.MyReview = ReviewerNone
	commented := false
	for _, login := range order {
		reviewer := *reviewers[login]
		pull.Reviewers = append(pull.Reviewers, reviewer)
		switch reviewer.State {
		case ReviewerApproved:
			pull.Approvals++
		case ReviewerChangesRequested:
			pull.ChangesRequested++
		case ReviewerCommented:
			commented = true
		}
		if strings.EqualFold(login, activity.account) && reviewer.State != ReviewerRequested {
			pull.MyReview, pull.MyReviewOutdated = reviewer.State, reviewer.Outdated
		}
	}
	switch {
	case pull.ChangesRequested > 0:
		pull.Decision = DecisionChangesRequested
	case pull.Approvals > 0:
		pull.Decision = DecisionApproved
	case commented:
		pull.Decision = DecisionCommented
	default:
		pull.Decision = DecisionWaiting
	}
}

// laterFeedback keeps the latest of the current feedback and a new one, left
// out when it comes from the account itself.
func laterFeedback(current *Feedback, account string, author string, at string, state string) *Feedback {
	if strings.EqualFold(author, account) {
		return current
	}
	moment, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return current
	}
	if current != nil {
		if previous, err := time.Parse(time.RFC3339, current.At); err == nil && !moment.After(previous) {
			return current
		}
	}
	return &Feedback{Author: author, At: at, Kind: feedbackKind(state)}
}

func feedbackKind(state string) string {
	switch state {
	case giteaReviewApproved:
		return ReviewerApproved
	case giteaReviewChangesRequested:
		return ReviewerChangesRequested
	case giteaReviewComment:
		return ReviewerCommented
	}
	return feedbackComment
}

// sortByUpdate puts the latest updated pull requests first.
func sortByUpdate(pulls []BoardPullRequest) {
	slices.SortStableFunc(pulls, func(left BoardPullRequest, right BoardPullRequest) int {
		return strings.Compare(right.UpdatedAt, left.UpdatedAt)
	})
}
