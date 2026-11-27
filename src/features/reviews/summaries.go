package reviews

import "fmt"

// statusRank orders build states from the worst.
var statusRank = map[string]int{
	BuildFailing: 0, BuildRunning: 1, BuildPending: 2, BuildUnstable: 3, BuildAborted: 4, BuildPassing: 5, BuildNone: 6,
}

// sumUp gives the worst state of several, and how many passed.
func sumUp(states []string, noun string) (string, string) {
	worst, passed := BuildNone, 0
	for _, state := range states {
		if statusRank[state] < statusRank[worst] {
			worst = state
		}
		if state == BuildPassing {
			passed++
		}
	}
	return worst, fmt.Sprintf("%d of %d %ss passed", passed, len(states), noun)
}

// pickPullRequest prefers an open pull request, then the latest one.
func pickPullRequest(pulls []PullRequest) *PullRequest {
	for _, pull := range pulls {
		if pull.State == PullRequestOpen || pull.State == PullRequestDraft {
			return &pull
		}
	}
	if len(pulls) > 0 {
		return &pulls[0]
	}
	return nil
}

func convert[From any, To any](values []From, transform func(From) To) []To {
	converted := make([]To, 0, len(values))
	for _, value := range values {
		converted = append(converted, transform(value))
	}
	return converted
}
