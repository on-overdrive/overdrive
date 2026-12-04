package tasks

import "regexp"

// The issue key patterns follow those of the new task dialog.
var (
	issueKeyAtStart  = regexp.MustCompile(`^\s*\[?([A-Z][A-Z0-9_]+-\d+)\]?`)
	issueKeyInBranch = regexp.MustCompile(`(?:^|[/_-])([A-Z][A-Z0-9_]+-\d+)(?:$|[/_-])`)
)

// issueKeyOf is the tracker issue a task is about: the key its title starts
// with, such as "ABC-123 Fix the login", or one in its branch, such as
// feature/ABC-123-fix-login. Empty when there is none.
func issueKeyOf(title string, branch string) string {
	if match := issueKeyAtStart.FindStringSubmatch(title); match != nil {
		return match[1]
	}
	if match := issueKeyInBranch.FindStringSubmatch(branch); match != nil {
		return match[1]
	}
	return ""
}
