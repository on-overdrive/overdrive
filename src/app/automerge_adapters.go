package app

import (
	"github.com/overdrive-app/overdrive/src/features/automerge"
	"github.com/overdrive-app/overdrive/src/features/reviews"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// The adapters below translate between the ports the automatic merge
// declares and the features implementing them.

type mergedTasks struct {
	repository *tasks.Repository
}

func (source mergedTasks) Task(taskID string) (automerge.Task, bool, error) {
	task, err := source.repository.Find(taskID)
	if failures.Is(err, failures.KindNotFound) {
		return automerge.Task{}, false, nil
	}
	if err != nil {
		return automerge.Task{}, false, err
	}
	return automerge.Task{ID: task.ID, ProjectID: task.ProjectID, Title: task.Title, WorktreePath: task.WorktreePath, Branch: task.Branch}, true, nil
}

type mergingForge struct {
	reviews *reviews.Service
}

func (forge mergingForge) PullRequest(projectID string, worktreePath string, branch string) (automerge.PullRequest, error) {
	state, err := reviews.ReadMergeState(forge.reviews, projectID, worktreePath, branch)
	if err != nil || state.PullRequest == nil {
		return automerge.PullRequest{}, err
	}
	return automerge.PullRequest{
		Number:           state.PullRequest.Number,
		URL:              state.PullRequest.URL,
		State:            state.PullRequest.State,
		HeadSHA:          state.HeadSHA,
		HasConflicts:     state.HasConflicts,
		Checks:           checksOf(state.Checks),
		Approvals:        state.Approvals,
		ChangesRequested: state.ChangesRequested,
	}, nil
}

func (forge mergingForge) Merge(request automerge.MergeRequest) error {
	return reviews.MergePullRequest(forge.reviews, reviews.MergeRequest{
		ProjectID:    request.ProjectID,
		WorktreePath: request.WorktreePath,
		Branch:       request.Branch,
		Number:       request.Number,
		HeadSHA:      request.HeadSHA,
		Method:       request.Method,
		DeleteBranch: request.DeleteBranch,
	})
}

// checksOf sums a build state up for the rules: an unstable or aborted
// build does not pass.
func checksOf(build string) string {
	switch build {
	case reviews.BuildPassing:
		return automerge.ChecksPassing
	case reviews.BuildNone:
		return automerge.ChecksNone
	case reviews.BuildRunning, reviews.BuildPending:
		return automerge.ChecksPending
	default:
		return automerge.ChecksFailing
	}
}
