package reviews

import "testing"

func TestCountReviewsKeepsTheLatestReviewOfEachReviewer(t *testing.T) {
	review := func(login string, state string, stale bool) forgeReview {
		var entry forgeReview
		entry.User.Login, entry.State, entry.Stale = login, state, stale
		return entry
	}
	approvals, changesRequested := countReviews("author", []forgeReview{
		review("ana", giteaReviewChangesRequested, false),
		review("ana", giteaReviewApproved, false),
		review("bob", giteaReviewApproved, true),
		review("carl", giteaReviewChangesRequested, false),
		review("author", giteaReviewApproved, false),
	})
	if approvals != 1 || changesRequested != 1 {
		t.Fatalf("approvals = %d, changes requested = %d, want 1 and 1", approvals, changesRequested)
	}
}

func TestEscapeSegmentsKeepsTheSlashesOfABranch(t *testing.T) {
	if escaped := escapeSegments("feature/a b"); escaped != "feature/a%20b" {
		t.Fatalf("escapeSegments() = %q", escaped)
	}
}
