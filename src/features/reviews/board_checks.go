package reviews

import (
	"fmt"
	"strings"
)

// namedCheck is one check of a commit, such as a workflow job or a status.
type namedCheck struct {
	name  string
	state string
	// url is the page of the check, such as the log of a job.
	url string
}

// boardChecks is where the checks of the latest commit of a pull request
// stand.
type boardChecks struct {
	state   string
	summary string
	failing []string
	url     string
}

// noChecks is a commit without checks.
var noChecks = boardChecks{state: BuildNone, failing: []string{}}

// sumUpChecks gives the worst state of the checks, how many passed and
// which failed. The page of the first failing check is preferred, so that
// a click lands on what broke.
func sumUpChecks(checks []namedCheck, listURL string) boardChecks {
	if len(checks) == 0 {
		return noChecks
	}
	states := make([]string, 0, len(checks))
	result := boardChecks{failing: []string{}, url: listURL}
	for _, check := range checks {
		states = append(states, check.state)
		if check.state == BuildFailing {
			if len(result.failing) == 0 && check.url != "" {
				result.url = check.url
			}
			result.failing = append(result.failing, check.name)
		}
	}
	result.state, result.summary = sumUp(states, "check")
	return result
}

// applyTo writes the checks on a pull request of the board.
func (checks boardChecks) applyTo(pull *BoardPullRequest) {
	pull.Checks, pull.ChecksSummary, pull.FailingChecks, pull.ChecksURL = checks.state, checks.summary, checks.failing, checks.url
	if pull.FailingChecks == nil {
		pull.FailingChecks = []string{}
	}
}

// failingChecksSentence says which checks fail, such as "Checks are
// failing: lint, test".
func failingChecksSentence(failing []string) string {
	const shownChecks = 3
	switch {
	case len(failing) == 0:
		return "Checks are failing"
	case len(failing) <= shownChecks:
		return "Checks are failing: " + strings.Join(failing, ", ")
	}
	return fmt.Sprintf("Checks are failing: %s and %d more", strings.Join(failing[:shownChecks], ", "), len(failing)-shownChecks)
}
