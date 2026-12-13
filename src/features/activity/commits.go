package activity

import (
	"context"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	// commitMark starts the line of a commit in the log, before its date.
	commitMark = "\x01"
	// numstatColumns are the lines added, the lines removed and the file.
	numstatColumns = 3
)

// lockFiles are written by package managers: their lines are nobody's work.
var lockFiles = map[string]bool{
	"package-lock.json": true, "npm-shrinkwrap.json": true, "yarn.lock": true, "pnpm-lock.yaml": true,
	"bun.lock": true, "go.sum": true, "Cargo.lock": true, "composer.lock": true, "Gemfile.lock": true,
	"poetry.lock": true, "uv.lock": true, "Pipfile.lock": true, "pubspec.lock": true, "Podfile.lock": true,
}

// repositoryIdentity is the .git folder the worktrees of a repository share,
// so that two projects in one repository count once.
func repositoryIdentity(ctx context.Context, folder string) (string, error) {
	output, err := gitcommand.NewRunner(folder).Run(ctx, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", err
	}
	directory := strings.TrimSpace(output)
	if !filepath.IsAbs(directory) {
		directory = filepath.Join(folder, directory)
	}
	return filepath.Clean(directory), nil
}

// readCommits counts the commits the user wrote since a moment, on every
// branch, and their lines. A repository without a commit or without the
// email of the user has none.
func readCommits(ctx context.Context, folder string, since time.Time) (dayCounter, error) {
	runner := gitcommand.NewRunner(folder)
	email, err := runner.Run(ctx, "config", "--default", "", "--get", "user.email")
	if err != nil {
		return nil, err
	}
	email = strings.TrimSpace(email)
	if email == "" {
		return dayCounter{}, nil
	}
	// The branches, not every reference: the stash holds commits too.
	output, err := runner.Run(ctx, "-c", "log.showSignature=false", "log", "--branches", "--remotes",
		"--no-merges", "--fixed-strings", "--regexp-ignore-case", "--author=<"+email+">",
		"--since="+since.Format(time.RFC3339), "--no-ext-diff", "--find-renames", "--numstat", "--format=%x01%at")
	if err != nil {
		return nil, err
	}
	return parseCommits(output), nil
}

// parseCommits reads a log where each commit is its date, in seconds, then a
// line for each file. A binary file has no count of lines.
func parseCommits(log string) dayCounter {
	days := dayCounter{}
	var day *Day
	for line := range strings.Lines(log) {
		line = strings.TrimRight(line, "\r\n")
		if date, found := strings.CutPrefix(line, commitMark); found {
			day = nil
			if seconds, err := strconv.ParseInt(date, 10, 64); err == nil {
				day = days.on(time.Unix(seconds, 0))
				day.Commits++
			}
			continue
		}
		columns := strings.SplitN(line, "\t", numstatColumns)
		if day == nil || len(columns) < numstatColumns || lockFiles[path.Base(columns[2])] {
			continue
		}
		added, addedErr := strconv.Atoi(columns[0])
		removed, removedErr := strconv.Atoi(columns[1])
		if addedErr == nil && removedErr == nil {
			day.LinesAdded += added
			day.LinesRemoved += removed
		}
	}
	return days
}
