package codereview

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

const triageContext = `You help a human review the changes of a git branch in Overdrive, a desktop application. The diff below holds every change of the branch since it left its base; lines starting with + are in the worktree, lines starting with - were removed. You are in the worktree: read its files when the diff is not enough to judge a change. Do not edit any file and do not run anything: only answer.`

const triageRules = `Help the reviewer spend their attention where it matters:

1. summary: two to four sentences on what the changes do and where their risk lies.
2. files: every changed file, with an importance and a reason of at most fifteen words.
   - critical: business rules, security, data, concurrency or public contracts, to read line by line;
   - high: real logic whose mistakes would be costly;
   - medium: ordinary logic;
   - low: simple or mechanical changes;
   - trivial: formatting, renames, generated code, lock files or typos, safe to skim.
3. findings: at most twelve points worth the reviewer's attention, the most pressing first: likely bugs, risky edge cases, missing tests, unclear intent. No remark on style. Anchor each one on a line of the file as it is in the worktree, the new line number of the diff, or line 0 for a remark on the whole file. Severity is bug, risk, question or suggestion.

Answer with exactly one JSON object and nothing else, shaped like this:
{"summary": "…", "files": [{"path": "src/a.go", "importance": "high", "reason": "…"}], "findings": [{"path": "src/a.go", "line": 42, "severity": "bug", "title": "…", "detail": "…"}]}`

// buildTriagePrompt asks the agent where the reviewer should look first, in
// the language of the interface.
func buildTriagePrompt(changes []domain.FileChange, language string) string {
	parts := []string{triageContext, triageRules}
	if language = strings.TrimSpace(language); language != "" {
		parts = append(parts, "Write the summary, the reasons, the titles and the details in the language whose ISO 639-1 code is "+language+".")
	}
	parts = append(parts, "Diff:\n"+writeDiff(changes))
	return strings.Join(parts, "\n\n")
}
