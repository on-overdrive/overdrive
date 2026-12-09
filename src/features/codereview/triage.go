package codereview

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Importance tells how carefully a changed file deserves to be read.
type Importance string

// Importances, from the file to read first to the one to skim.
const (
	ImportanceCritical Importance = "critical"
	ImportanceHigh     Importance = "high"
	ImportanceMedium   Importance = "medium"
	ImportanceLow      Importance = "low"
	ImportanceTrivial  Importance = "trivial"
)

// Severity tells what kind of attention a finding asks for.
type Severity string

// Severities, from the most to the least pressing.
const (
	SeverityBug        Severity = "bug"
	SeverityRisk       Severity = "risk"
	SeverityQuestion   Severity = "question"
	SeveritySuggestion Severity = "suggestion"
)

// FileAssessment is how much a changed file matters, and why.
type FileAssessment struct {
	Path       string     `json:"path"`
	Importance Importance `json:"importance"`
	Reason     string     `json:"reason"`
}

// Finding is a point of the changes worth the reviewer's attention. Line is a
// line of the file as it is in the worktree, zero for the whole file.
type Finding struct {
	Path     string   `json:"path"`
	Line     int      `json:"line"`
	Severity Severity `json:"severity"`
	Title    string   `json:"title"`
	Detail   string   `json:"detail"`
}

// Triage tells the reviewer where to look first in the changes.
type Triage struct {
	Summary  string           `json:"summary"`
	Files    []FileAssessment `json:"files"`
	Findings []Finding        `json:"findings"`
}

var knownImportances = map[Importance]bool{
	ImportanceCritical: true, ImportanceHigh: true, ImportanceMedium: true, ImportanceLow: true, ImportanceTrivial: true,
}

var knownSeverities = map[Severity]bool{
	SeverityBug: true, SeverityRisk: true, SeverityQuestion: true, SeveritySuggestion: true,
}

// parseTriage reads the JSON object of the reply of the agent. It keeps only
// the changed files and replaces values it does not know with neutral ones.
func parseTriage(reply string, changes []domain.FileChange) (Triage, error) {
	start, end := strings.Index(reply, "{"), strings.LastIndex(reply, "}")
	if start < 0 || end < start {
		return Triage{}, failures.New(failures.KindInvalidInput, "the agent did not answer with a review: "+excerpt(reply))
	}
	var triage Triage
	if err := json.Unmarshal([]byte(reply[start:end+1]), &triage); err != nil {
		return Triage{}, failures.Wrap(failures.KindInvalidInput, "the agent did not answer with a readable review: "+excerpt(reply), err)
	}
	changed := make(map[string]bool, len(changes))
	for _, change := range changes {
		changed[change.Path] = true
	}
	files := make([]FileAssessment, 0, len(triage.Files))
	for _, file := range triage.Files {
		if !changed[file.Path] {
			continue
		}
		if !knownImportances[file.Importance] {
			file.Importance = ImportanceMedium
		}
		files = append(files, file)
	}
	findings := make([]Finding, 0, len(triage.Findings))
	for _, finding := range triage.Findings {
		if !changed[finding.Path] || strings.TrimSpace(finding.Title) == "" {
			continue
		}
		if !knownSeverities[finding.Severity] {
			finding.Severity = SeverityQuestion
		}
		finding.Line = max(finding.Line, 0)
		findings = append(findings, finding)
	}
	return Triage{Summary: strings.TrimSpace(triage.Summary), Files: files, Findings: findings}, nil
}

const replyExcerptLength = 300

func excerpt(reply string) string {
	reply = strings.TrimSpace(reply)
	if len(reply) > replyExcerptLength {
		return strings.ToValidUTF8(reply[:replyExcerptLength], "") + "…"
	}
	return reply
}

// maximumDiffLength bounds the diff given to the agent; the files beyond are
// listed for it to read.
const maximumDiffLength = 150_000

// patchHeaderLines are the lines naming the file atop the patch of a hunk.
const patchHeaderLines = 3

// writeDiff writes the changes as a unified diff within the budget, then
// lists the files left out.
func writeDiff(changes []domain.FileChange) string {
	var builder strings.Builder
	var leftOut []string
	for _, change := range changes {
		patch := filePatch(change)
		if change.Binary || builder.Len()+len(patch) > maximumDiffLength {
			leftOut = append(leftOut, fmt.Sprintf("%s (%s, +%d -%d)", change.Path, change.Status, change.Additions, change.Deletions))
			continue
		}
		builder.WriteString(patch)
	}
	if len(leftOut) > 0 {
		builder.WriteString("\nFiles whose diff is left out, read them if they matter:\n- " + strings.Join(leftOut, "\n- ") + "\n")
	}
	return builder.String()
}

func filePatch(change domain.FileChange) string {
	var builder strings.Builder
	previous := change.PreviousPath
	if previous == "" {
		previous = change.Path
	}
	fmt.Fprintf(&builder, "diff --git a/%s b/%s (%s)\n", previous, change.Path, change.Status)
	for _, hunk := range change.Hunks {
		// Each hunk repeats the three lines of the file header, which the
		// first line already gives.
		lines := strings.SplitN(hunk.Patch(change.Path), "\n", patchHeaderLines+1)
		builder.WriteString(lines[patchHeaderLines])
	}
	return builder.String()
}
