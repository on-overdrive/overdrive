package automerge

import "slices"

// blockersOf lists the rules a pull request does not meet; none means it
// can merge.
func blockersOf(rules Rules, pull PullRequest) []Blocker {
	if pull.Number == 0 {
		return []Blocker{{Code: BlockerNoPullRequest}}
	}
	blockers := []Blocker{}
	if pull.State == PullRequestDraft {
		blockers = append(blockers, Blocker{Code: BlockerDraft})
	}
	if pull.HasConflicts {
		blockers = append(blockers, Blocker{Code: BlockerConflicts})
	}
	if pull.Approvals < rules.MinimumApprovals {
		blockers = append(blockers, Blocker{Code: BlockerApprovals, Count: pull.Approvals, Required: rules.MinimumApprovals})
	}
	if rules.BlockOnChangesRequested && pull.ChangesRequested > 0 {
		blockers = append(blockers, Blocker{Code: BlockerChangesRequested, Count: pull.ChangesRequested})
	}
	if rules.RequirePassingChecks {
		switch pull.Checks {
		case ChecksPassing:
		case ChecksNone:
			if !rules.AllowWithoutChecks {
				blockers = append(blockers, Blocker{Code: BlockerNoChecks})
			}
		case ChecksPending:
			blockers = append(blockers, Blocker{Code: BlockerChecksPending})
		default:
			blockers = append(blockers, Blocker{Code: BlockerChecksFailing})
		}
	}
	return blockers
}

// normalized keeps the rules within their bounds.
func (rules Rules) normalized() Rules {
	rules.MinimumApprovals = min(max(rules.MinimumApprovals, 0), maximumApprovals)
	if !slices.Contains(methods, rules.Method) {
		rules.Method = defaultMethod
	}
	return rules
}
