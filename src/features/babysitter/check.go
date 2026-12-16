package babysitter

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// examine checks the pull request of a watch and acts on it: it rebases the
// branch when the base moved, and asks the agent for what the branch needs.
// It reports false once the babysitting ends, the task or its pull request
// being gone.
func (service *Service) examine(current *watch, forced bool) bool {
	now := service.now()
	task, found, err := service.tasks.Task(current.TaskID)
	if err != nil {
		current.problem(now, "Could not read the task: "+err.Error())
		return true
	}
	if !found {
		return false
	}

	// An instruction waiting for the agent goes before anything new, and
	// once given, leaves the agent to it.
	if current.PendingPrompt != "" {
		service.deliver(current, task.ID, current.PendingPrompt, current.PendingSummary)
		return true
	}
	interval := time.Duration(service.Settings().IntervalMinutes) * time.Minute
	if !forced && now.Sub(current.CheckedAt) < interval {
		return true
	}
	// Nothing changes under an agent at work, nor one only just told
	// something and about to start.
	if service.agents.Busy(task.ID) {
		current.State = "Waiting for the agent to finish"
		return true
	}
	if now.Sub(current.PromptedAt) < promptCooldown {
		current.State = "Giving the agent time to start"
		return true
	}

	current.CheckedAt = now
	activity, err := service.forge.Activity(task.ProjectID, task.WorktreePath, task.Branch)
	if err != nil {
		current.problem(now, "Could not read the pull request: "+err.Error())
		return true
	}
	switch activity.State {
	case "":
		current.State = "Waiting for a pull request"
		return true
	case PullRequestMerged, PullRequestClosed:
		current.record(now, EntryInfo, fmt.Sprintf("Pull request #%d was %s: babysitting stopped", activity.Number, activity.State))
		return false
	}
	if !current.Primed {
		service.prime(current, task, activity)
	}

	var requests, asks []string
	result, err := service.rebase(task.WorktreePath, task.Branch, activity.BaseBranch)
	switch {
	case err != nil:
		current.problem(now, "Could not rebase onto "+activity.BaseBranch+": "+err.Error())
	case result.outcome == rebaseDone:
		current.record(now, EntryAction, "Rebased onto "+originRemote+"/"+activity.BaseBranch+" and pushed")
	case result.outcome == rebaseConflicts:
		if key := activity.HeadSHA + ":" + result.baseSHA; key != current.HandledConflict {
			current.HandledConflict = key
			requests = append(requests, conflictRequest(activity.BaseBranch, result.files))
			asks = append(asks, "resolve the conflicts with "+activity.BaseBranch)
		}
	case result.outcome == rebaseSkipped:
		current.problem(now, "Did not rebase onto "+activity.BaseBranch+": "+result.reason)
	}

	// A rebased branch has a new commit, whose checks start again.
	rebased := err == nil && result.outcome == rebaseDone
	if !rebased && activity.ChecksFailing && len(activity.FailingChecks) > 0 {
		names := make([]string, len(activity.FailingChecks))
		for index, check := range activity.FailingChecks {
			names[index] = check.Name
		}
		if key := activity.HeadSHA + ":" + strings.Join(names, ","); key != current.HandledChecks {
			current.HandledChecks = key
			requests = append(requests, checksRequest(activity.HeadSHA, activity.FailingChecks))
			asks = append(asks, countOf(len(names), "failing check", "failing checks", "fix"))
		}
	}
	// Until the feedback already there is sorted, none is new.
	fresh := []Feedback{}
	for _, entry := range activity.Feedback {
		if current.Primed && !current.handled(entry.ID) {
			fresh = append(fresh, entry)
			current.HandledFeedback = append(current.HandledFeedback, entry.ID)
		}
	}
	if len(fresh) > 0 {
		requests = append(requests, feedbackRequest(fresh))
		asks = append(asks, countOf(len(fresh), "review comment", "review comments", "answer"))
	}

	current.State = stateOf(activity, result, rebased)
	if len(requests) > 0 {
		text := prompt(activity.Number, activity.URL, requests)
		summary := strings.Join(asks, " and ")
		service.deliver(current, task.ID, text, summary)
	}
	return true
}

// prime sets aside the feedback older than the latest commit when the
// babysitting starts: that commit came after it, so it was answered.
// When the time of that commit cannot be read, it tries again next time.
func (service *Service) prime(current *watch, task Task, activity Activity) {
	headTime, err := service.headTime(task.WorktreePath, activity.HeadSHA)
	if err != nil {
		current.problem(service.now(), "Could not read the latest commit: "+err.Error())
		return
	}
	current.Primed = true
	for _, entry := range activity.Feedback {
		if entry.CreatedAt.Before(headTime) && !current.handled(entry.ID) {
			current.HandledFeedback = append(current.HandledFeedback, entry.ID)
		}
	}
}

// deliver gives the agent an instruction, or keeps it for when the agent is
// free. It reports whether the agent got it.
func (service *Service) deliver(current *watch, taskID string, text string, summary string) bool {
	now := service.now()
	delivered, err := service.agents.SendPrompt(taskID, text)
	if err != nil || !delivered {
		if current.PendingPrompt == "" {
			current.record(now, EntryInfo, "Will ask the agent to "+summary+" once it is free")
		}
		current.PendingPrompt, current.PendingSummary = text, summary
		if err != nil {
			current.problem(now, "Could not reach the agent: "+err.Error())
		}
		return false
	}
	current.PendingPrompt, current.PendingSummary = "", ""
	current.PromptedAt = now
	current.record(now, EntryAction, "Asked the agent to "+summary)
	current.State = "The agent works on it"
	return true
}

// problem records a problem, once while it lasts.
func (current *watch) problem(at time.Time, message string) {
	current.State = message
	if count := len(current.Entries); count > 0 && current.Entries[count-1].Message == message {
		return
	}
	current.record(at, EntryProblem, message)
}

func stateOf(activity Activity, result rebaseResult, rebased bool) string {
	switch {
	case rebased:
		return "Rebased: the checks start again"
	case result.outcome == rebaseConflicts:
		return "Conflicts with " + activity.BaseBranch
	case result.outcome == rebaseSkipped:
		return "Behind " + activity.BaseBranch + ": " + result.reason
	case activity.ChecksFailing:
		return "Checks failing"
	case activity.ChecksPending:
		return "Checks running"
	}
	return "Up to date, checks passing"
}

func countOf(count int, singular string, plural string, verb string) string {
	if count == 1 {
		return verb + " 1 " + singular
	}
	return verb + " " + strconv.Itoa(count) + " " + plural
}
