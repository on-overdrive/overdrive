package workflows

import "strings"

// BaseResult tells what bringing the latest base into the branch of a task
// gave.
type BaseResult string

// Base results.
const (
	BaseUpToDate BaseResult = "upToDate"
	BaseMerged   BaseResult = "merged"
	// BaseConflicts tells that the merge met conflicts and was undone.
	BaseConflicts BaseResult = "conflicts"
	// BaseBlocked tells that uncommitted changes, or a merge or a rebase under
	// way, kept it out.
	BaseBlocked BaseResult = "blocked"
	// BaseUnknown tells that the target of the pull request could not be read:
	// another base must not come into its branch.
	BaseUnknown BaseResult = "unknown"
)

// BaseStep is what bringing in the latest base gave.
type BaseStep struct {
	Result BaseResult `json:"result"`
	// Branch is the base, such as origin/main; empty when it was not looked for.
	Branch string `json:"branch"`
	// Stale tells that its remote could not be reached: it may be older.
	Stale bool `json:"stale"`
	// Files are those in conflict.
	Files []string `json:"files"`
	// Unpushed tells that the merge is not on the remote of the branch.
	Unpushed bool `json:"unpushed"`
	// Unconfirmed tells that the remote did not answer whether it has the merge.
	Unconfirmed bool `json:"unconfirmed"`
}

// stops reports whether the agent has something to do before the task moves.
func (base *BaseStep) stops() bool {
	return base != nil && (base.Result == BaseConflicts || base.Result == BaseBlocked || base.Result == BaseUnknown)
}

// withBase tells the next agent of the commit it did not make.
func withBase(message string, base *BaseStep) string {
	if base == nil || base.Result != BaseMerged {
		return message
	}
	message += "\n\nOverdrive merged the latest “" + base.Branch + "” into the branch"
	switch {
	case base.Unconfirmed:
		return message + ". The remote did not answer whether it has that merge: push it when you push."
	case base.Unpushed:
		return message + ", and did not push that merge: push it when you push."
	default:
		return message + ", and pushed that merge."
	}
}

// quoted is a name to add to a sentence, when it is known.
func quoted(name string) string {
	if name == "" {
		return ""
	}
	return " “" + name + "”"
}

// returnBase gives back to its agent a task whose branch cannot take the
// latest base.
func (service *Service) returnBase(current place, stopped step) {
	stopped.by, stopped.checks = MoverChecks, ""
	base := stopped.base
	message := "The latest base has to come into the branch before the task leaves the stage “" + current.stage.Name + "”. "
	switch base.Result {
	case BaseConflicts:
		message += "Merging it met conflicts, so the merge was undone. Merge “" + base.Branch + "” yourself, resolve the conflicts, " +
			"check the result, then finish this stage again. The files in conflict:\n\n- " + strings.Join(base.Files, "\n- ")
	case BaseUnknown:
		message += "The target of its pull request" + quoted(base.Branch) + " could not be read, so nothing was merged. " +
			"Finish this stage again in a moment. If that goes on, tell the user that the forge or the remote does not give it, and end your turn."
	default:
		message += "Files are changed and not committed, or a merge or a rebase is under way. " +
			"Commit your work, or end what is under way, then finish this stage again."
	}
	service.stay(current, stopped, message)
}
