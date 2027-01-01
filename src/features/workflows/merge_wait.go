package workflows

import "github.com/overdrive-app/overdrive/src/domain"

// endsOnMerge reports whether a stage ends the tasks whose pull request is
// merged, and so those alone when an agent takes them there.
func (stage Stage) endsOnMerge() bool {
	return stage.Final && stage.Entry == EntryPullRequestMerged
}

// mustMerge reports whether an agent cannot take a task to a stage yet: its
// pull request is not known to be merged.
func (service *Service) mustMerge(taskID string, target Stage) (bool, error) {
	if !target.endsOnMerge() {
		return false, nil
	}
	state, _, err := service.repository.pullRequestState(taskID)
	return err == nil && state != pullRequestMerged, err
}

// waitForMerge keeps in its stage a task whose agent is done, and gives it to
// the user, who merges: the task of a user neither stalls nor has its agent
// asked to go on. The merge then moves it to the end.
func (service *Service) waitForMerge(current place, target Stage, added step) (domain.WorkflowStanding, error) {
	current.owner = OwnerHuman
	waiting, err := service.moveTo(current, current.stage, added)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	service.announce(waiting, "")
	standing := waiting.standing()
	standing.Advice = "The work of the stage “" + waiting.stage.Name + "” is done, but the pull request of the task is not known to be merged, " +
		"so the task stays there and is now for the user. They review and merge it, and the merge moves the task to “" + target.Name + "”. " +
		"Do not merge it yourself unless the user asks. Nothing is left for its agent to do: if that is you, end your turn with a short summary " +
		"of what you did, which tells the user when there is no pull request yet."
	return standing, nil
}

// waitsForMerge reports whether a line of the history gave its task to the
// user for them to merge: nothing else an agent does leaves it where it is.
func (move TaskMove) waitsForMerge() bool {
	return !move.arrives() && move.MovedBy == MoverAgent
}

// waitsForMerge reports whether a task is with the user since its agent was
// done, for them to merge.
func (service *Service) waitsForMerge(current place) (bool, error) {
	if !current.forUser() {
		return false, nil
	}
	history, err := service.repository.moves(current.taskID)
	return len(history) > 0 && history[len(history)-1].waitsForMerge(), err
}
