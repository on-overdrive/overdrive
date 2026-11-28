package reviews

import (
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// feedbackSentences say who gave the latest feedback and how.
var feedbackSentences = map[string]string{
	ReviewerApproved:         "%s approved",
	ReviewerChangesRequested: "%s requested changes",
	ReviewerCommented:        "%s reviewed",
	feedbackComment:          "%s commented",
}

// boardChanges tells what changed between two readings of the board that
// deserves a notification: a new review request, new feedback, commits after
// the account's review, checks that fail or pass again, or new conflicts.
func boardChanges(previous PullRequestBoard, next PullRequestBoard) []domain.PullRequestChangedEvent {
	changes := []domain.PullRequestChangedEvent{}
	previousToReview, previousAuthored := byKey(previous.ToReview), byKey(previous.Authored)

	for _, pull := range next.ToReview {
		reasons := []string{}
		old, found := previousToReview[pullRequestKey(pull)]
		switch {
		case !found && pull.MyReview == ReviewerNone:
			reasons = append(reasons, "Review requested by "+pull.Author)
		case found:
			if pull.MyReviewOutdated && !old.MyReviewOutdated {
				reasons = append(reasons, "New commits since your review")
			}
			if sentence, changed := newFeedback(old, pull); changed {
				reasons = append(reasons, sentence)
			}
		}
		changes = appendChange(changes, pull, reasons)
	}

	for _, pull := range next.Authored {
		old, found := previousAuthored[pullRequestKey(pull)]
		if !found {
			continue
		}
		reasons := []string{}
		if sentence, changed := newFeedback(old, pull); changed {
			reasons = append(reasons, sentence)
		}
		if sentence, changed := checksChange(old, pull); changed {
			reasons = append(reasons, sentence)
		}
		if pull.HasConflicts && !old.HasConflicts {
			reasons = append(reasons, "Conflicts with "+pull.BaseBranch)
		}
		changes = appendChange(changes, pull, reasons)
	}
	return changes
}

// checksChange tells that the checks of a pull request of the account
// started failing, or passed once they had run.
func checksChange(old BoardPullRequest, pull BoardPullRequest) (string, bool) {
	switch {
	case pull.Checks == BuildFailing && old.Checks != BuildFailing:
		return failingChecksSentence(pull.FailingChecks), true
	case pull.Checks == BuildPassing && (old.Checks == BuildRunning || old.Checks == BuildPending || old.Checks == BuildFailing):
		return "Checks passed", true
	}
	return "", false
}

// newFeedback is the sentence of the latest feedback when it is new.
func newFeedback(old BoardPullRequest, pull BoardPullRequest) (string, bool) {
	feedback := pull.LatestFeedback
	if feedback == nil || (old.LatestFeedback != nil && *old.LatestFeedback == *feedback) {
		return "", false
	}
	sentence, known := feedbackSentences[feedback.Kind]
	if !known {
		sentence = feedbackSentences[feedbackComment]
	}
	return fmt.Sprintf(sentence, feedback.Author), true
}

func appendChange(changes []domain.PullRequestChangedEvent, pull BoardPullRequest, reasons []string) []domain.PullRequestChangedEvent {
	if len(reasons) == 0 {
		return changes
	}
	return append(changes, domain.PullRequestChangedEvent{
		Key:   pullRequestKey(pull),
		Title: fmt.Sprintf("%s #%d · %s", pull.Repository.Name, pull.Number, pull.Title),
		Body:  strings.Join(reasons, "\n"),
		URL:   pull.URL,
	})
}

func byKey(pulls []BoardPullRequest) map[string]BoardPullRequest {
	indexed := make(map[string]BoardPullRequest, len(pulls))
	for _, pull := range pulls {
		indexed[pullRequestKey(pull)] = pull
	}
	return indexed
}

// pullRequestKey names a pull request on its forge, such as
// github.com/acme/api#12: two forges may hold the same repository name.
func pullRequestKey(pull BoardPullRequest) string {
	return fmt.Sprintf("%s#%d", hostedRepositoryKey(pull.Repository), pull.Number)
}
