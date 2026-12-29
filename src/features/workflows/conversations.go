package workflows

import "strings"

// Session is a conversation of the agent of a task.
type Session struct {
	ID string
	// ProviderIdentifier is its agent; empty when it cannot be resumed.
	ProviderIdentifier string
}

// conversation is the one a stage works in, when it is not the one of the
// agent as it is: a new one, or an earlier one to go back to.
type conversation struct {
	fresh     bool
	sessionID string
}

func (wanted conversation) isOther() bool {
	return wanted.fresh || wanted.sessionID != ""
}

func (wanted conversation) in(instruction Instruction) Instruction {
	instruction.StartFresh = instruction.StartFresh || wanted.fresh
	instruction.SessionID = wanted.sessionID
	return instruction
}

// conversationAt returns the conversation a task has to change to where it
// is, given its history and the conversation it is in.
//
// A stage with a conversation of its own starts one for each arrival. The
// others share the one of the task: they go back to it after such a stage.
func (current place) conversationAt(history []TaskMove, latest Session, providerIdentifier string) conversation {
	if current.forUser() || current.stage.Final || latest.ID == "" {
		return conversation{}
	}
	arrival, found := lastArrival(history)
	if !found || arrival.session.ID != latest.ID {
		// The conversation changed since the task arrived.
		return conversation{}
	}
	if current.stage.FreshSession {
		return conversation{fresh: true}
	}
	apart := current.workflow.conversationsApart(history)
	if !apart[latest.ID] {
		return conversation{}
	}
	for index := len(history) - 1; index >= 0; index-- {
		move, session := history[index], history[index].session
		if !current.workflow.leftByWork(move) || session.ID == "" {
			continue
		}
		if !apart[session.ID] && session.ProviderIdentifier == providerIdentifier {
			return conversation{sessionID: session.ID}
		}
	}
	return conversation{}
}

func lastArrival(history []TaskMove) (TaskMove, bool) {
	for index := len(history) - 1; index >= 0; index-- {
		if history[index].arrives() {
			return history[index], true
		}
	}
	return TaskMove{}, false
}

// leftByWork reports whether a line of the history tells of a conversation the
// work went on in: not one whose checks failed, nor one a finished task kept.
func (workflow Workflow) leftByWork(move TaskMove) bool {
	stage, _ := workflow.stage(move.FromStageID)
	return move.arrives() && !stage.Final
}

// conversationsApart holds the conversations agents worked in, and whether
// only stages that start their own did. No agent works in a stage of the user,
// whichever conversation the task leaves it with.
func (workflow Workflow) conversationsApart(history []TaskMove) map[string]bool {
	apart := map[string]bool{}
	for _, move := range history {
		stage, found := workflow.stage(move.FromStageID)
		if move.session.ID == "" || !workflow.leftByWork(move) || !found || stage.Owner == OwnerHuman {
			continue
		}
		alone, seen := apart[move.session.ID]
		apart[move.session.ID] = stage.FreshSession && (alone || !seen)
	}
	return apart
}

// conversationIn is conversationAt for a task where it is or where it goes,
// once left is where it was, with the conversation it left there.
func (service *Service) conversationIn(arrived place, left *place, session Session) (conversation, error) {
	history, err := service.repository.moves(arrived.taskID)
	if err != nil {
		return conversation{}, err
	}
	if left != nil {
		history = append(history, TaskMove{FromStageID: left.stage.ID, ToStageID: arrived.stage.ID, session: session})
	}
	agent, err := service.agentOf(arrived.taskID)
	if err != nil {
		return conversation{}, err
	}
	return arrived.conversationAt(history, session, arrived.agentOver(agent).ProviderIdentifier), nil
}

// departure is an agent leaving its stage for another one.
type departure struct {
	target       Stage
	step         step
	conversation conversation
}

// leave prepares the departure of a task: an agent that goes on in another
// conversation knows nothing but what the previous one reports.
func (service *Service) leave(current place, target Stage, report string) (departure, error) {
	leaving := step{by: MoverAgent, report: strings.TrimSpace(report), session: service.sessionOf(current.taskID)}
	arrived := current
	arrived.stage, arrived.owner = target, target.Owner
	wanted, err := service.conversationIn(arrived, &current, leaving.session)
	if err != nil {
		return departure{}, err
	}
	if wanted.isOther() && leaving.report == "" {
		return departure{}, invalid("the stage " + target.Name + " goes on in another conversation: " +
			"give a report of what you did, what you found and what is left, which is all its agent gets")
	}
	return departure{target: target, step: leaving, conversation: wanted}, nil
}
