package app

import (
	"errors"
	"github.com/overdrive-app/overdrive/src/features/babysitter"
	"github.com/overdrive-app/overdrive/src/features/reviews"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// The adapters below translate between the ports the babysitter declares and
// the features implementing them.

type babysatTasks struct {
	repository *tasks.Repository
}

func (source babysatTasks) Task(taskID string) (babysitter.Task, bool, error) {
	task, err := source.repository.Find(taskID)
	if failures.Is(err, failures.KindNotFound) {
		return babysitter.Task{}, false, nil
	}
	if err != nil {
		return babysitter.Task{}, false, err
	}
	return babysitter.Task{ID: task.ID, ProjectID: task.ProjectID, Title: task.Title, WorktreePath: task.WorktreePath, Branch: task.Branch}, true, nil
}

type babysatForge struct {
	reviews *reviews.Service
}

func (forge babysatForge) Activity(projectID string, worktreePath string, branch string) (babysitter.Activity, error) {
	read, err := reviews.ReadActivity(forge.reviews, projectID, worktreePath, branch)
	if err != nil || read.PullRequest == nil {
		return babysitter.Activity{}, err
	}
	activity := babysitter.Activity{
		Number:        read.PullRequest.Number,
		URL:           read.PullRequest.URL,
		State:         read.PullRequest.State,
		BaseBranch:    read.PullRequest.BaseBranch,
		HeadSHA:       read.HeadSHA,
		HasConflicts:  read.HasConflicts,
		ChecksFailing: read.Checks == reviews.BuildFailing,
		ChecksPending: read.Checks == reviews.BuildRunning || read.Checks == reviews.BuildPending,
	}
	for _, check := range read.FailingChecks {
		activity.FailingChecks = append(activity.FailingChecks, babysitter.Check{Name: check.Name, URL: check.URL})
	}
	for _, entry := range read.Feedback {
		activity.Feedback = append(activity.Feedback, babysitter.Feedback{
			ID: entry.ID, Author: entry.Author, Body: entry.Body, Path: entry.Path,
			Line: entry.Line, URL: entry.URL, CreatedAt: entry.CreatedAt,
		})
	}
	return activity, nil
}

type babysatAgents struct {
	orchestrator *tasks.Orchestrator
	tasks        *tasks.Repository
	gate         automaticWorkGate
}

func (agents babysatAgents) Busy(taskID string) bool {
	return agents.orchestrator.AgentBusy(taskID)
}

// SendPrompt holds the instruction back while the work gate is shut: the
// babysitter keeps it and tries again later.
func (agents babysatAgents) SendPrompt(taskID string, prompt string) (bool, error) {
	if task, err := agents.tasks.Find(taskID); err == nil {
		if reason, paused := agents.gate.Paused(task.ProviderIdentifier); paused {
			return false, errors.New("held back while " + reason)
		}
	}
	return agents.orchestrator.SendPrompt(taskID, prompt)
}
