package reviews

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// gitLabMaximumNotePages bounds the notes read of one merge request.
	gitLabMaximumNotePages = 4
	// gitLabPipelineName names a failure no job explains, such as one of a
	// child pipeline or of an external status.
	gitLabPipelineName = "GitLab pipeline"
)

// gitLabPipelineFields are the fields of a pipeline and its latest jobs.
const gitLabPipelineFields = `status sha path
  jobs(first: 50, retried: false) { nodes { name status allowFailure webPath } }`

// gitLabNoteFields are the fields of the notes: what people wrote, and what
// GitLab tells of the approvals and the pushes.
const gitLabNoteFields = `pageInfo { hasPreviousPage startCursor }
  nodes {
    id body system createdAt url resolved
    author { username }
    position { newPath oldPath newLine oldLine }
  }`

// gitLabSummaryFields identify a merge request.
const gitLabSummaryFields = `iid title webUrl state draft sourceBranch targetBranch sourceProjectId projectId
  mergedAt author { username }`

// gitLabReviewFields are everything the review of a merge request depends on.
const gitLabReviewFields = gitLabSummaryFields + `
  createdAt updatedAt diffHeadSha conflicts userNotesCount
  project { fullPath webUrl }
  diffStatsSummary { additions deletions fileCount }
  approvedBy(first: 50) { nodes { username } }
  reviewers(first: 50) { nodes { username mergeRequestInteraction { reviewState } } }
  headPipeline { ` + gitLabPipelineFields + ` }
  notes(last: 50) { ` + gitLabNoteFields + ` }`

const gitLabBranchQuery = `query Branch($project: ID!, $branches: [String!], $reference: String) {
  project(fullPath: $project) {
    mergeRequests(sourceBranches: $branches, sort: UPDATED_DESC, first: 50) { nodes { ` + gitLabSummaryFields + ` } }
    pipelines(ref: $reference, first: 1) { nodes { ` + gitLabPipelineFields + ` } }
  }
}`

const gitLabPipelineQuery = `query HeadPipeline($project: ID!, $number: String!) {
  project(fullPath: $project) { mergeRequest(iid: $number) { iid diffHeadSha headPipeline { ` + gitLabPipelineFields + ` } } }
}`

const gitLabReviewQuery = `query Review($project: ID!, $number: String!) {
  project(fullPath: $project) { mergeRequest(iid: $number) { ` + gitLabReviewFields + ` } }
}`

const gitLabNotesQuery = `query Notes($project: ID!, $number: String!, $cursor: String) {
  project(fullPath: $project) { mergeRequest(iid: $number) { iid notes(last: 50, before: $cursor) { ` + gitLabNoteFields + ` } } }
}`

// Statuses of a pipeline or a job, as build states. A skipped pipeline has
// nothing to tell; a manual one waits for someone.
var gitLabStates = map[string]string{
	"SUCCESS":              BuildPassing,
	"FAILED":               BuildFailing,
	"CANCELED":             BuildAborted,
	"RUNNING":              BuildRunning,
	"CANCELING":            BuildRunning,
	"CREATED":              BuildPending,
	"WAITING_FOR_RESOURCE": BuildPending,
	"WAITING_FOR_CALLBACK": BuildPending,
	"PREPARING":            BuildPending,
	"PENDING":              BuildPending,
	"SCHEDULED":            BuildPending,
	"MANUAL":               BuildPending,
	"SKIPPED":              BuildNone,
}

type gitLabUser struct {
	Username string `json:"username"`
}

type gitLabNote struct {
	ID        string      `json:"id"`
	Body      string      `json:"body"`
	System    bool        `json:"system"`
	CreatedAt time.Time   `json:"createdAt"`
	URL       string      `json:"url"`
	Resolved  bool        `json:"resolved"`
	Author    *gitLabUser `json:"author"`
	Position  *struct {
		NewPath string `json:"newPath"`
		OldPath string `json:"oldPath"`
		NewLine int    `json:"newLine"`
		OldLine int    `json:"oldLine"`
	} `json:"position"`
}

type gitLabNotes struct {
	PageInfo struct {
		HasPreviousPage bool   `json:"hasPreviousPage"`
		StartCursor     string `json:"startCursor"`
	} `json:"pageInfo"`
	Nodes []gitLabNote `json:"nodes"`
}

type gitLabPipeline struct {
	Status string `json:"status"`
	SHA    string `json:"sha"`
	Path   string `json:"path"`
	Jobs   struct {
		Nodes []struct {
			Name         string `json:"name"`
			Status       string `json:"status"`
			AllowFailure bool   `json:"allowFailure"`
			WebPath      string `json:"webPath"`
		} `json:"nodes"`
	} `json:"jobs"`
}

// gitLabMergeRequest is a merge request; a query fills the fields it asks for.
type gitLabMergeRequest struct {
	Number          string      `json:"iid"`
	Title           string      `json:"title"`
	WebURL          string      `json:"webUrl"`
	State           string      `json:"state"`
	Draft           bool        `json:"draft"`
	SourceBranch    string      `json:"sourceBranch"`
	TargetBranch    string      `json:"targetBranch"`
	SourceProjectID int         `json:"sourceProjectId"`
	ProjectID       int         `json:"projectId"`
	Author          *gitLabUser `json:"author"`
	CreatedAt       string      `json:"createdAt"`
	UpdatedAt       string      `json:"updatedAt"`
	MergedAt        *string     `json:"mergedAt"`
	HeadSHA         string      `json:"diffHeadSha"`
	Conflicts       bool        `json:"conflicts"`
	NoteCount       int         `json:"userNotesCount"`
	Project         struct {
		FullPath string `json:"fullPath"`
		WebURL   string `json:"webUrl"`
	} `json:"project"`
	DiffStats *struct {
		Additions int `json:"additions"`
		Deletions int `json:"deletions"`
		FileCount int `json:"fileCount"`
	} `json:"diffStatsSummary"`
	ApprovedBy struct {
		Nodes []gitLabUser `json:"nodes"`
	} `json:"approvedBy"`
	Reviewers struct {
		Nodes []struct {
			Username    string `json:"username"`
			Interaction *struct {
				ReviewState string `json:"reviewState"`
			} `json:"mergeRequestInteraction"`
		} `json:"nodes"`
	} `json:"reviewers"`
	HeadPipeline *gitLabPipeline `json:"headPipeline"`
	Notes        gitLabNotes     `json:"notes"`
}

func (request gitLabMergeRequest) number() int {
	number, _ := strconv.Atoi(request.Number)
	return number
}

func (request gitLabMergeRequest) toPullRequest() PullRequest {
	return PullRequest{
		Number:     request.number(),
		Title:      request.Title,
		State:      gitLabPullRequestState(request.State, request.Draft),
		URL:        request.WebURL,
		BaseBranch: request.TargetBranch,
		Author:     gitLabLogin(request.Author),
		MergedAt:   valueOrEmpty(request.MergedAt),
	}
}

// valueOrEmpty is the text a field holds, or nothing when it is null.
func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// gitLabLogin is the name of a user, or the one GitLab gives to the work of
// a deleted account.
func gitLabLogin(user *gitLabUser) string {
	if user == nil || user.Username == "" {
		return gitHubDeletedAuthor
	}
	return user.Username
}

// branch reads the merge request of a branch, the open one else the latest,
// and the latest pipeline of the branch itself.
func (lab gitLab) branch(repository Repository, branch string) (*PullRequest, *gitLabPipeline, error) {
	var answer struct {
		Project *struct {
			MergeRequests struct {
				Nodes []gitLabMergeRequest `json:"nodes"`
			} `json:"mergeRequests"`
			Pipelines *struct {
				Nodes []gitLabPipeline `json:"nodes"`
			} `json:"pipelines"`
		} `json:"project"`
	}
	variables := map[string]any{"project": lab.projectPath(repository), "branches": []string{branch}, "reference": branch}
	if _, err := lab.graphQL(gitLabBranchQuery, variables, &answer); err != nil {
		return nil, nil, err
	}
	if answer.Project == nil {
		return nil, nil, errNotFoundResponse
	}
	ofBranch := []PullRequest{}
	for _, request := range answer.Project.MergeRequests.Nodes {
		// The branch of a fork may have the same name.
		if request.SourceProjectID == request.ProjectID {
			ofBranch = append(ofBranch, request.toPullRequest())
		}
	}
	var pipeline *gitLabPipeline
	if pipelines := answer.Project.Pipelines; pipelines != nil && len(pipelines.Nodes) > 0 {
		pipeline = &pipelines.Nodes[0]
	}
	return pickPullRequest(ofBranch), pipeline, nil
}

// mergeRequest reads a merge request with one of the queries above.
func (lab gitLab) mergeRequest(query string, repository Repository, number int, cursor string) (gitLabMergeRequest, error) {
	var answer struct {
		Project *struct {
			MergeRequest *gitLabMergeRequest `json:"mergeRequest"`
		} `json:"project"`
	}
	variables := map[string]any{"project": lab.projectPath(repository), "number": strconv.Itoa(number)}
	if cursor != "" {
		variables["cursor"] = cursor
	}
	problems, err := lab.graphQL(query, variables, &answer)
	switch {
	case err != nil:
		return gitLabMergeRequest{}, err
	case len(problems) > 0:
		// A decision is never made on a part of the merge request.
		return gitLabMergeRequest{}, problems[0]
	case answer.Project == nil || answer.Project.MergeRequest == nil:
		return gitLabMergeRequest{}, errNotFoundResponse
	}
	return *answer.Project.MergeRequest, nil
}

// reviewedMergeRequest reads everything about a merge request, with its
// older notes.
func (lab gitLab) reviewedMergeRequest(repository Repository, number int) (gitLabMergeRequest, error) {
	request, err := lab.mergeRequest(gitLabReviewQuery, repository, number, "")
	if err != nil {
		return request, err
	}
	for page := 1; page < gitLabMaximumNotePages && request.Notes.PageInfo.HasPreviousPage; page++ {
		older, err := lab.mergeRequest(gitLabNotesQuery, repository, number, request.Notes.PageInfo.StartCursor)
		if err != nil {
			return request, err
		}
		request.Notes.PageInfo = older.Notes.PageInfo
		request.Notes.Nodes = append(older.Notes.Nodes, request.Notes.Nodes...)
	}
	return request, nil
}

// build is the pipeline of the branch: the one of its open merge request,
// else the latest one of the branch.
func (lab gitLab) build(repository Repository, pull *PullRequest, pipeline *gitLabPipeline) (*Build, error) {
	if number := openPullRequestNumber(pull); number > 0 {
		request, err := lab.mergeRequest(gitLabPipelineQuery, repository, number, "")
		if err != nil {
			return nil, err
		}
		if request.HeadPipeline != nil {
			current, err := lab.coversHead(repository, request)
			if err != nil {
				return nil, err
			}
			if !current {
				return &Build{Provider: ProviderGitLab, Name: gitLabPipelineName, Status: BuildPending, Summary: "waiting for the latest commit", URL: lab.pageURL(request.HeadPipeline.Path)}, nil
			}
			pipeline = request.HeadPipeline
		}
	}
	if pipeline == nil {
		return nil, nil
	}
	checks, _ := lab.pipelineChecks(*pipeline)
	if checks.state == BuildNone {
		return nil, nil
	}
	return &Build{Provider: ProviderGitLab, Name: gitLabPipelineName, Status: checks.state, Summary: checks.summary, URL: lab.pageURL(pipeline.Path)}, nil
}

// coversHead tells whether the head pipeline ran on the latest commit: just
// after a push, GitLab still gives the pipeline of the previous one. A
// merged results pipeline runs on a merge commit made from the latest commit.
func (lab gitLab) coversHead(repository Repository, request gitLabMergeRequest) (bool, error) {
	if request.HeadPipeline.SHA == request.HeadSHA {
		return true, nil
	}
	return lab.commitHasParent(repository, request.HeadPipeline.SHA, request.HeadSHA)
}

// currentChecks are the checks of the latest commit of a merge request,
// pending as long as its pipeline is not there.
func (lab gitLab) currentChecks(repository Repository, request gitLabMergeRequest) (checksOfCommit, error) {
	if request.HeadPipeline == nil {
		return checksOfCommit{state: BuildNone}, nil
	}
	current, err := lab.coversHead(repository, request)
	if err != nil {
		return checksOfCommit{}, err
	}
	if !current {
		return checksOfCommit{state: BuildPending}, nil
	}
	checks, all := lab.pipelineChecks(*request.HeadPipeline)
	return checksOfCommit{state: checks.state, all: all}, nil
}

// pipelineChecks sums up the jobs of a pipeline, whose status tells the
// state: it knows the jobs that may fail, and those past the ones read. A
// failed job tells the failure before the pipeline ends.
func (lab gitLab) pipelineChecks(pipeline gitLabPipeline) (boardChecks, []namedCheck) {
	state, known := gitLabStates[pipeline.Status]
	if !known {
		state = BuildPending
	}
	if state == BuildNone {
		return noChecks, nil
	}
	pipelineURL := lab.pageURL(pipeline.Path)
	checks := []namedCheck{}
	failed := false
	for _, job := range pipeline.Jobs.Nodes {
		jobState, known := gitLabStates[job.Status]
		// Skipped jobs and those someone may start by hand are not checks.
		if !known || jobState == BuildNone || job.Status == "MANUAL" {
			continue
		}
		if jobState == BuildFailing {
			if job.AllowFailure {
				jobState = BuildUnstable
			} else {
				failed = true
			}
		}
		checks = append(checks, namedCheck{name: job.Name, state: jobState, url: lab.pageURL(job.WebPath)})
	}
	if state == BuildFailing && !failed {
		checks = append(checks, namedCheck{name: gitLabPipelineName, state: BuildFailing, url: pipelineURL})
	}
	result := sumUpChecks(checks, pipelineURL)
	result.state, result.url = state, firstNonEmpty(result.url, pipelineURL)
	if failed {
		result.state = BuildFailing
	}
	return result, checks
}

func (lab gitLab) mergeState(repository Repository, branch string) (MergeState, error) {
	state := MergeState{Checks: BuildNone}
	pull, _, err := lab.branch(repository, branch)
	if err != nil || pull == nil {
		return state, err
	}
	state.PullRequest = pull
	if openPullRequestNumber(pull) == 0 {
		return state, nil
	}
	request, err := lab.reviewedMergeRequest(repository, pull.Number)
	if err != nil {
		return state, err
	}
	state.HeadSHA, state.HasConflicts = request.HeadSHA, request.Conflicts
	checks, err := lab.currentChecks(repository, request)
	if err != nil {
		return state, err
	}
	state.Checks = checks.state
	// Merging needs to know when each approval was given: one whose note is
	// past the ones read may be older than the latest commit.
	reviews := request.reviewActivity("", request.Notes.PageInfo.HasPreviousPage).reviews
	state.Approvals, state.ChangesRequested = countReviews(pull.Author, reviews)
	return state, nil
}

func (lab gitLab) activity(repository Repository, branch string) (Activity, error) {
	activity := Activity{Checks: BuildNone, FailingChecks: []FailingCheck{}, Feedback: []FeedbackEntry{}}
	pull, _, err := lab.branch(repository, branch)
	if err != nil || pull == nil {
		return activity, err
	}
	activity.PullRequest = pull
	if openPullRequestNumber(pull) == 0 {
		return activity, nil
	}
	request, err := lab.reviewedMergeRequest(repository, pull.Number)
	if err != nil {
		return activity, err
	}
	activity.HeadSHA, activity.HasConflicts = request.HeadSHA, request.Conflicts
	checks, err := lab.currentChecks(repository, request)
	if err != nil {
		return activity, err
	}
	activity.Checks, activity.FailingChecks = checks.state, failingOf(checks.all)
	account, err := lab.account()
	if err != nil {
		return activity, err
	}
	activity.Feedback = request.feedback(account)
	return activity, nil
}

// feedback is what others wrote, without the threads already resolved.
func (request gitLabMergeRequest) feedback(account string) []FeedbackEntry {
	entries := []FeedbackEntry{}
	for _, note := range request.Notes.Nodes {
		if note.System || note.Resolved {
			continue
		}
		entry := FeedbackEntry{
			ID:        "note:" + note.ID[strings.LastIndex(note.ID, "/")+1:],
			Author:    gitLabLogin(note.Author),
			Body:      note.Body,
			URL:       note.URL,
			CreatedAt: note.CreatedAt,
		}
		if position := note.Position; position != nil {
			entry.Path, entry.Line = firstNonEmpty(position.NewPath, position.OldPath), position.NewLine
			if entry.Line == 0 {
				entry.Line = position.OldLine
			}
		}
		entries = appendFeedback(entries, account, entry)
	}
	return sortedFeedback(entries)
}

// gitLabHistory is when reviewers spoke and when commits came, which GitLab
// only tells in its own notes.
type gitLabHistory struct {
	pushed           time.Time
	approved         map[string]time.Time
	changesRequested map[string]time.Time
	commented        map[string]time.Time
}

func (request gitLabMergeRequest) history() gitLabHistory {
	history := gitLabHistory{approved: map[string]time.Time{}, changesRequested: map[string]time.Time{}, commented: map[string]time.Time{}}
	for _, note := range request.Notes.Nodes {
		login := gitLabLogin(note.Author)
		switch {
		case !note.System:
			keepLatest(history.commented, login, note.CreatedAt)
		case strings.HasPrefix(note.Body, "approved this merge request"):
			keepLatest(history.approved, login, note.CreatedAt)
		case strings.HasPrefix(note.Body, "requested changes"):
			keepLatest(history.changesRequested, login, note.CreatedAt)
		case isPushNote(note.Body) && note.CreatedAt.After(history.pushed):
			history.pushed = note.CreatedAt
		}
	}
	return history
}

func keepLatest(moments map[string]time.Time, login string, moment time.Time) {
	if moment.After(moments[login]) {
		moments[login] = moment
	}
}

// isPushNote recognizes the note GitLab leaves after a push, such as
// "added 2 commits".
func isPushNote(body string) bool {
	var count int
	var noun string
	scanned, _ := fmt.Sscanf(body, "added %d %s", &count, &noun)
	return scanned == 2 && strings.HasPrefix(noun, "commit")
}

// reviewActivity gives the reviews and comments as the summary reads them.
// Who approves and who asks for changes comes from GitLab, which may take an
// approval back; the notes tell when. A review without a note counts as
// older than the latest push, and as outdated too with unknownIsOutdated.
func (request gitLabMergeRequest) reviewActivity(account string, unknownIsOutdated bool) reviewActivity {
	activity := reviewActivity{author: gitLabLogin(request.Author), account: account}
	history := request.history()
	add := func(login string, state string, moment time.Time) {
		review := forgeReview{State: state}
		review.User.Login = login
		if moment.IsZero() {
			review.Stale = unknownIsOutdated || !history.pushed.IsZero()
		} else {
			review.Stale = !history.pushed.IsZero() && !moment.After(history.pushed)
			review.SubmittedAt = moment.Format(time.RFC3339)
		}
		activity.reviews = append(activity.reviews, review)
	}

	approved := map[string]bool{}
	for _, approver := range request.ApprovedBy.Nodes {
		approved[approver.Username] = true
		add(approver.Username, giteaReviewApproved, history.approved[approver.Username])
	}
	for _, reviewer := range request.Reviewers.Nodes {
		state := ""
		if reviewer.Interaction != nil {
			state = reviewer.Interaction.ReviewState
		}
		switch {
		case state == "REQUESTED_CHANGES":
			add(reviewer.Username, giteaReviewChangesRequested, history.changesRequested[reviewer.Username])
		case approved[reviewer.Username]:
		case state == "REVIEWED":
			add(reviewer.Username, giteaReviewComment, history.commented[reviewer.Username])
		default:
			activity.requestedReviewers = append(activity.requestedReviewers, reviewer.Username)
		}
	}
	for _, note := range request.Notes.Nodes {
		if note.System {
			continue
		}
		comment := forgeComment{Body: note.Body, CreatedAt: note.CreatedAt.Format(time.RFC3339)}
		comment.User.Login = gitLabLogin(note.Author)
		activity.comments = append(activity.comments, comment)
	}
	return activity
}
