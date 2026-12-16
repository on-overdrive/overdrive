package reviews

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

func review(login string, state string, submittedAt string) forgeReview {
	var result forgeReview
	result.User.Login, result.State, result.SubmittedAt = login, state, submittedAt
	return result
}

func TestSummarizeReviews(t *testing.T) {
	stale := review("bob", giteaReviewApproved, "2026-11-02T10:00:00Z")
	stale.Stale = true
	dismissed := review("bob", giteaReviewChangesRequested, "2026-11-02T10:00:00Z")
	dismissed.Dismissed = true
	claude := review("me", giteaReviewComment, "2026-11-02T10:00:00Z")
	claude.Body = "Review generated with Claude Code"

	cases := []struct {
		name             string
		activity         reviewActivity
		decision         string
		approvals        int
		myReview         string
		myReviewOutdated bool
		claude           bool
		feedbackAuthor   string
	}{
		{
			name:     "no review",
			activity: reviewActivity{author: "alice", account: "me", requestedReviewers: []string{"me"}},
			decision: DecisionWaiting, myReview: ReviewerNone,
		},
		{
			name: "a change request wins over an approval",
			activity: reviewActivity{author: "alice", account: "me", reviews: []forgeReview{
				review("bob", giteaReviewApproved, "2026-11-01T10:00:00Z"),
				review("carol", giteaReviewChangesRequested, "2026-11-02T10:00:00Z"),
			}},
			decision: DecisionChangesRequested, approvals: 1, myReview: ReviewerNone, feedbackAuthor: "carol",
		},
		{
			name: "a later approval replaces a change request",
			activity: reviewActivity{author: "alice", account: "me", reviews: []forgeReview{
				review("bob", giteaReviewChangesRequested, "2026-11-01T10:00:00Z"),
				review("bob", giteaReviewApproved, "2026-11-02T10:00:00Z"),
			}},
			decision: DecisionApproved, approvals: 1, myReview: ReviewerNone, feedbackAuthor: "bob",
		},
		{
			name: "a comment keeps the approval",
			activity: reviewActivity{author: "alice", account: "me", reviews: []forgeReview{
				review("me", giteaReviewApproved, "2026-11-01T10:00:00Z"),
				review("me", giteaReviewComment, "2026-11-02T10:00:00Z"),
			}},
			decision: DecisionApproved, approvals: 1, myReview: ReviewerApproved,
		},
		{
			name:     "an outdated review of the account",
			activity: reviewActivity{author: "alice", account: "bob", reviews: []forgeReview{stale}},
			decision: DecisionApproved, approvals: 1, myReview: ReviewerApproved, myReviewOutdated: true,
		},
		{
			name:     "a dismissed review is ignored",
			activity: reviewActivity{author: "alice", account: "me", reviews: []forgeReview{dismissed}},
			decision: DecisionWaiting, myReview: ReviewerNone,
		},
		{
			name:     "a review signed by Claude",
			activity: reviewActivity{author: "alice", account: "me", reviews: []forgeReview{claude}},
			decision: DecisionCommented, myReview: ReviewerCommented, claude: true,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			pull := BoardPullRequest{}
			summarizeReviews(&pull, testCase.activity)
			if pull.Decision != testCase.decision || pull.Approvals != testCase.approvals {
				t.Errorf("decision %s with %d approvals; want %s with %d", pull.Decision, pull.Approvals, testCase.decision, testCase.approvals)
			}
			if pull.MyReview != testCase.myReview || pull.MyReviewOutdated != testCase.myReviewOutdated {
				t.Errorf("my review %s (outdated %v); want %s (%v)", pull.MyReview, pull.MyReviewOutdated, testCase.myReview, testCase.myReviewOutdated)
			}
			if pull.ReviewedByClaude != testCase.claude {
				t.Errorf("reviewed by Claude %v; want %v", pull.ReviewedByClaude, testCase.claude)
			}
			author := ""
			if pull.LatestFeedback != nil {
				author = pull.LatestFeedback.Author
			}
			if author != testCase.feedbackAuthor {
				t.Errorf("latest feedback from %q; want %q", author, testCase.feedbackAuthor)
			}
		})
	}
}

func TestBoardSortsThePullRequestsOfTheAccount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case request.URL.Path == "/api/v1/user":
			writeJSON(writer, map[string]string{"login": "me"})
		case request.URL.Path == "/api/v1/repos/issues/search":
			issue := func(number int, author string) map[string]any {
				return map[string]any{
					"number": number, "title": "Change", "comments": 0, "updated_at": "2026-11-0" + string(rune('0'+number)) + "T10:00:00Z",
					"user":         map[string]string{"login": author},
					"repository":   map[string]string{"owner": "acme", "name": "api"},
					"pull_request": map[string]bool{"draft": false},
				}
			}
			query := request.URL.Query()
			switch {
			case query.Get("created") == "true":
				writeJSON(writer, []any{issue(1, "me")})
			case query.Get("review_requested") == "true":
				writeJSON(writer, []any{issue(2, "alice"), issue(1, "me")})
			default:
				writeJSON(writer, []any{})
			}
		case strings.HasSuffix(request.URL.Path, "/reviews"):
			if strings.Contains(request.URL.Path, "/pulls/1/") {
				writeJSON(writer, []forgeReview{review("alice", giteaReviewChangesRequested, "2026-11-03T10:00:00Z")})
				return
			}
			writeJSON(writer, []any{})
		case strings.Contains(request.URL.Path, "/pulls/"):
			writeJSON(writer, map[string]any{"mergeable": true, "head": map[string]string{"ref": "feature", "sha": "abc"}, "base": map[string]string{"ref": "main"}})
		case strings.Contains(request.URL.Path, "/commits/abc/status"):
			writeJSON(writer, map[string]any{"state": "failure", "total_count": 2})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	settings := newMemoryStore()
	secrets := newMemoryStore()
	settings.values[giteaSiteKey] = server.URL
	secrets.values[accountTokenName(ProviderGitea)] = "secret"
	board, err := newTestService(settings, secrets, projects{}, eventbus.New()).Board()
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Accounts) != 1 || board.Accounts[0].Login != "me" || board.Accounts[0].Provider != ProviderGitea || len(board.Authored) != 1 || len(board.ToReview) != 1 {
		t.Fatalf("board = %+v", board)
	}
	mine := board.Authored[0]
	if mine.Number != 1 || mine.Decision != DecisionChangesRequested || mine.Checks != BuildFailing || mine.Branch != "feature" {
		t.Errorf("authored pull request = %+v", mine)
	}
	if mine.LatestFeedback == nil || mine.LatestFeedback.Author != "alice" {
		t.Errorf("latest feedback = %+v", mine.LatestFeedback)
	}
	if board.ToReview[0].Number != 2 || board.ToReview[0].Decision != DecisionWaiting {
		t.Errorf("pull request to review = %+v", board.ToReview[0])
	}
	if len(board.Problems) != 0 {
		t.Errorf("problems = %v", board.Problems)
	}
}

func boardPull(number int, fields func(pull *BoardPullRequest)) BoardPullRequest {
	pull := BoardPullRequest{
		Repository: Repository{Host: "gitea.acme.io", Owner: "acme", Name: "api"},
		Number:     number, Title: "Change", Author: "alice", BaseBranch: "main",
		MyReview: ReviewerNone, Checks: BuildNone, Decision: DecisionWaiting,
	}
	if fields != nil {
		fields(&pull)
	}
	return pull
}

func TestBoardChanges(t *testing.T) {
	feedback := &Feedback{Author: "bob", At: "2026-11-02T10:00:00Z", Kind: ReviewerChangesRequested}
	cases := []struct {
		name     string
		previous PullRequestBoard
		next     PullRequestBoard
		want     []string
	}{
		{
			name: "a new review request",
			next: PullRequestBoard{ToReview: []BoardPullRequest{boardPull(1, nil)}},
			want: []string{"Review requested by alice"},
		},
		{
			name: "a pull request already reviewed appearing is not announced",
			next: PullRequestBoard{ToReview: []BoardPullRequest{boardPull(1, func(pull *BoardPullRequest) { pull.MyReview = ReviewerApproved })}},
			want: []string{},
		},
		{
			name:     "commits after the review",
			previous: PullRequestBoard{ToReview: []BoardPullRequest{boardPull(1, func(pull *BoardPullRequest) { pull.MyReview = ReviewerApproved })}},
			next: PullRequestBoard{ToReview: []BoardPullRequest{boardPull(1, func(pull *BoardPullRequest) {
				pull.MyReview, pull.MyReviewOutdated = ReviewerApproved, true
			})}},
			want: []string{"New commits since your review"},
		},
		{
			name:     "feedback, failing checks and conflicts on an authored pull request",
			previous: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, nil)}},
			next: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) {
				pull.LatestFeedback, pull.Checks, pull.HasConflicts = feedback, BuildFailing, true
			})}},
			want: []string{"bob requested changes\nChecks are failing\nConflicts with main"},
		},
		{
			name:     "the failing checks are named",
			previous: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) { pull.Checks = BuildRunning })}},
			next: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) {
				pull.Checks, pull.FailingChecks = BuildFailing, []string{"lint", "test", "build", "e2e"}
			})}},
			want: []string{"Checks are failing: lint, test, build and 1 more"},
		},
		{
			name:     "checks passing once they ran",
			previous: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) { pull.Checks = BuildRunning })}},
			next:     PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) { pull.Checks = BuildPassing })}},
			want:     []string{"Checks passed"},
		},
		{
			name:     "checks appearing already passed are not announced",
			previous: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, nil)}},
			next:     PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) { pull.Checks = BuildPassing })}},
			want:     []string{},
		},
		{
			name:     "the same feedback is not announced twice",
			previous: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) { pull.LatestFeedback = feedback })}},
			next: PullRequestBoard{Authored: []BoardPullRequest{boardPull(2, func(pull *BoardPullRequest) {
				copied := *feedback
				pull.LatestFeedback = &copied
			})}},
			want: []string{},
		},
		{
			name: "a new authored pull request is not announced",
			next: PullRequestBoard{Authored: []BoardPullRequest{boardPull(3, nil)}},
			want: []string{},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			bodies := []string{}
			for _, change := range boardChanges(testCase.previous, testCase.next) {
				bodies = append(bodies, change.Body)
			}
			if strings.Join(bodies, "|") != strings.Join(testCase.want, "|") {
				t.Errorf("changes = %q; want %q", bodies, testCase.want)
			}
		})
	}
}

var myAccounts = []BoardAccount{{Provider: ProviderGitea, Host: "gitea.acme.io", Login: "me"}}

func TestRecordBoardAnnouncesOnlyAgainstAReadingWithoutProblems(t *testing.T) {
	bus := eventbus.New()
	announced := []string{}
	bus.Subscribe(domain.EventPullRequestChanged, func(event eventbus.Event) {
		announced = append(announced, event.Payload.(domain.PullRequestChangedEvent).Key)
	})
	service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, bus)

	service.recordBoard(PullRequestBoard{Accounts: myAccounts})
	// A failed search hides the pull request: nothing is announced, and the
	// clean reading stays the reference.
	service.recordBoard(PullRequestBoard{Accounts: myAccounts, ToReview: []BoardPullRequest{boardPull(1, nil)}, Problems: []string{"Gitea answered 500"}})
	service.recordBoard(PullRequestBoard{Accounts: myAccounts, ToReview: []BoardPullRequest{boardPull(1, nil)}})
	service.recordBoard(PullRequestBoard{Accounts: myAccounts, ToReview: []BoardPullRequest{boardPull(1, nil)}})
	if strings.Join(announced, ",") != "gitea.acme.io/acme/api#1" {
		t.Errorf("announced = %v", announced)
	}

	if err := service.SetBoardSettings(BoardSettings{Enabled: true, IntervalMinutes: 5, Notify: false}); err != nil {
		t.Fatal(err)
	}
	service.recordBoard(PullRequestBoard{Accounts: myAccounts, ToReview: []BoardPullRequest{boardPull(1, nil), boardPull(2, nil)}})
	if len(announced) != 1 {
		t.Errorf("announced with notifications off: %v", announced)
	}
	if watch := service.BoardSettings(); !watch.Enabled || watch.IntervalMinutes != 5 || watch.Notify {
		t.Errorf("watch = %+v", watch)
	}
}

func TestBoardRereadsOnlyThePullRequestsThatChanged(t *testing.T) {
	updatedAt := "2026-11-01T10:00:00Z"
	counts := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		path := request.URL.Path
		switch {
		case path == "/api/v1/user":
			counts["user"]++
			writeJSON(writer, map[string]string{"login": "me"})
		case path == "/api/v1/repos/issues/search":
			if request.URL.Query().Get("review_requested") != "true" {
				writeJSON(writer, []any{})
				return
			}
			writeJSON(writer, []any{map[string]any{
				"number": 7, "title": "Change", "comments": 0, "updated_at": updatedAt,
				"user":         map[string]string{"login": "alice"},
				"repository":   map[string]string{"owner": "acme", "name": "api"},
				"pull_request": map[string]bool{"draft": false},
			}})
		case strings.HasSuffix(path, "/reviews"):
			counts["reviews"]++
			writeJSON(writer, []any{})
		case strings.HasSuffix(path, "/status"):
			counts["status"]++
			writeJSON(writer, map[string]any{"state": "success", "total_count": 1})
		case strings.Contains(path, "/pulls/"):
			counts["detail"]++
			writeJSON(writer, map[string]any{"mergeable": true, "head": map[string]string{"ref": "feature", "sha": "abc"}, "base": map[string]string{"ref": "main"}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	settings, secrets := newMemoryStore(), newMemoryStore()
	settings.values[giteaSiteKey] = server.URL
	secrets.values[accountTokenName(ProviderGitea)] = "secret"
	service := newTestService(settings, secrets, projects{}, eventbus.New())
	read := func() PullRequestBoard {
		t.Helper()
		board, err := service.Board()
		if err != nil {
			t.Fatal(err)
		}
		return board
	}

	read()
	board := read()
	if counts["user"] != 1 || counts["detail"] != 1 || counts["reviews"] != 1 || counts["status"] != 2 {
		t.Errorf("requests after an unchanged reading = %v", counts)
	}
	if pull := board.ToReview[0]; pull.Branch != "feature" || pull.Checks != BuildPassing {
		t.Errorf("cached pull request = %+v", pull)
	}

	updatedAt = "2026-11-02T10:00:00Z"
	read()
	if counts["detail"] != 2 || counts["reviews"] != 2 {
		t.Errorf("requests after an update = %v", counts)
	}
}

func TestADisabledBoardIsNotRead(t *testing.T) {
	settings, secrets := newMemoryStore(), newMemoryStore()
	settings.values[giteaSiteKey] = "http://127.0.0.1:1"
	secrets.values[accountTokenName(ProviderGitea)] = "secret"
	service := newTestService(settings, secrets, projects{}, eventbus.New())
	if err := service.SetBoardSettings(BoardSettings{Enabled: false, IntervalMinutes: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Board(); err == nil || !strings.Contains(err.Error(), "turn the pull request board on") {
		t.Errorf("a disabled board was read: %v", err)
	}
}
