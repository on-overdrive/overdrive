package babysitter

import (
	"fmt"
	"strings"
)

const (
	// feedbackBodyLimit cuts a long comment, such as a full automated review.
	feedbackBodyLimit = 4000
	// promptLimit keeps the whole instruction within what a prompt takes in.
	promptLimit   = 20000
	promptHeading = "[Overdrive is babysitting pull request #%d: %s]"
)

// conflictRequest asks the agent to rebase and resolve the conflicts.
func conflictRequest(base string, files []string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "## Conflicts with %s\n\n", base)
	fmt.Fprintf(&builder, "Rebasing this branch onto `%s/%s` stops on conflicts", originRemote, base)
	if len(files) > 0 {
		builder.WriteString(" in:\n\n")
		for _, file := range files {
			fmt.Fprintf(&builder, "- `%s`\n", file)
		}
	} else {
		builder.WriteString(".\n")
	}
	fmt.Fprintf(&builder, "\nRun `git fetch %s` and `git rebase %s/%s`, resolve each conflict keeping the intent of both sides, run the tests the conflicting code touches, then push with `git push --force-with-lease`.\n", originRemote, originRemote, base)
	return builder.String()
}

// checksRequest asks the agent to fix the failing checks.
func checksRequest(headSHA string, checks []Check) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "## Failing checks\n\nThese checks fail on the latest commit, `%s`:\n\n", shortSHA(headSHA))
	for _, check := range checks {
		if check.URL != "" {
			fmt.Fprintf(&builder, "- %s: %s\n", check.Name, check.URL)
		} else {
			fmt.Fprintf(&builder, "- %s\n", check.Name)
		}
	}
	builder.WriteString("\nRead their logs to find the cause (with `gh`, `glab` or `tea` when installed, else the links), fix it, run the failing checks locally when you can, then commit and push.\n")
	return builder.String()
}

// feedbackRequest asks the agent to answer the review feedback.
func feedbackRequest(entries []Feedback) string {
	var builder strings.Builder
	builder.WriteString("## Review feedback\n\n")
	for _, entry := range entries {
		place := ""
		if entry.Path != "" {
			place = " on `" + entry.Path
			if entry.Line > 0 {
				place += fmt.Sprintf(":%d", entry.Line)
			}
			place += "`"
		}
		fmt.Fprintf(&builder, "### %s%s\n\n", entry.Author, place)
		body := strings.TrimSpace(entry.Body)
		if len(body) > feedbackBodyLimit {
			body = body[:feedbackBodyLimit] + "…"
		}
		builder.WriteString(quote(body) + "\n")
		if entry.URL != "" {
			builder.WriteString("\n" + entry.URL + "\n")
		}
		builder.WriteString("\n")
	}
	builder.WriteString("Weigh each point: make the changes that are right, then commit and push. Leave the ones that are wrong or out of scope, and tell me why. Do not reply on the pull request.\n")
	return builder.String()
}

// prompt puts the requests together under a heading naming the pull request.
func prompt(number int, url string, requests []string) string {
	text := fmt.Sprintf(promptHeading, number, url) + "\n\n" + strings.Join(requests, "\n")
	if len(text) > promptLimit {
		text = text[:promptLimit] + "\n\n[cut: read the rest on the pull request]"
	}
	return text
}

func quote(text string) string {
	return "> " + strings.ReplaceAll(text, "\n", "\n> ")
}

func shortSHA(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}
