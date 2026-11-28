package sourcecontrol

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// detailsFormat reads the commit: hash, parents, author, email, author
// date, decorations and the whole message.
const detailsFormat = "--format=%H%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%D%x1f%B"

// revisionPattern accepts an abbreviated or full commit hash.
var revisionPattern = regexp.MustCompile(`^[0-9a-f]{4,64}$`)

// CommitFile is a file a commit changed, against its first parent.
type CommitFile struct {
	Path         string `json:"path"`
	PreviousPath string `json:"previousPath"`
	// Status is the letter git gives: A, M, D, R, C or T.
	Status    string `json:"status"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Binary    bool   `json:"binary"`
}

// CommitDetails is a commit as its expanded card shows it.
type CommitDetails struct {
	Commit
	AuthorEmail string       `json:"authorEmail"`
	Message     string       `json:"message"`
	Files       []CommitFile `json:"files"`
}

// CommitDetails returns the message, the references and the changed files
// of a commit.
func (service *Service) CommitDetails(worktreePath string, hash string) (CommitDetails, error) {
	if err := checkRevision(hash); err != nil {
		return CommitDetails{}, err
	}
	output, err := run(worktreePath, "show", "--no-patch", "--decorate=full", detailsFormat, hash, "--")
	if err != nil {
		return CommitDetails{}, err
	}
	fields := strings.SplitN(output, fieldSeparator, 7)
	if len(fields) != 7 {
		return CommitDetails{}, failures.New(failures.KindGitFailed, "could not read commit "+hash)
	}
	timestamp, _ := strconv.ParseInt(fields[4], 10, 64)
	message := strings.TrimSpace(fields[6])
	details := CommitDetails{
		Commit: Commit{
			Hash:       fields[0],
			Parents:    nonEmpty(strings.Split(fields[1], " ")),
			Author:     fields[2],
			Timestamp:  timestamp,
			References: parseReferences(fields[5]),
			Subject:    strings.SplitN(message, "\n", 2)[0],
		},
		AuthorEmail: fields[3],
		Message:     message,
	}
	details.Files, err = changedFiles(worktreePath, details.Commit)
	return details, err
}

// changedFiles compares the commit to its first parent, or to nothing for
// the first commit of the history.
func changedFiles(worktreePath string, commit Commit) ([]CommitFile, error) {
	revisions := []string{"diff-tree", "-r", "--root", "-M", "-z", "--no-commit-id", commit.Hash}
	if len(commit.Parents) > 0 {
		revisions = []string{"diff", "-M", "-z", commit.Parents[0], commit.Hash}
	}
	statuses, err := run(worktreePath, append(append([]string{}, revisions[0], "--name-status"), revisions[1:]...)...)
	if err != nil {
		return nil, err
	}
	counts, err := run(worktreePath, append(append([]string{}, revisions[0], "--numstat"), revisions[1:]...)...)
	if err != nil {
		return nil, err
	}
	files := parseNameStatus(statuses)
	for index, count := range parseNumstat(counts) {
		if index < len(files) {
			files[index].Additions, files[index].Deletions, files[index].Binary = count.additions, count.deletions, count.binary
		}
	}
	return files, nil
}

// parseNameStatus reads "--name-status -z": a status, then one path, or two
// for a rename or a copy.
func parseNameStatus(output string) []CommitFile {
	files := []CommitFile{}
	fields := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	for index := 0; index < len(fields); index++ {
		status := fields[index]
		if status == "" {
			continue
		}
		letter := status[:1]
		if (letter == "R" || letter == "C") && index+2 < len(fields) {
			files = append(files, CommitFile{Status: letter, PreviousPath: fields[index+1], Path: fields[index+2]})
			index += 2
		} else if index+1 < len(fields) {
			files = append(files, CommitFile{Status: letter, Path: fields[index+1]})
			index++
		}
	}
	return files
}

type lineCount struct {
	additions int
	deletions int
	binary    bool
}

// parseNumstat reads "--numstat -z": counts, then the path, or an empty path
// followed by both paths of a rename.
func parseNumstat(output string) []lineCount {
	counts := []lineCount{}
	fields := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	for index := 0; index < len(fields); index++ {
		parts := strings.SplitN(fields[index], "\t", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[2] == "" {
			index += 2
		}
		additions, additionsError := strconv.Atoi(parts[0])
		deletions, _ := strconv.Atoi(parts[1])
		counts = append(counts, lineCount{additions: additions, deletions: deletions, binary: additionsError != nil})
	}
	return counts
}

func checkRevision(hash string) error {
	if !revisionPattern.MatchString(hash) {
		return failures.New(failures.KindInvalidInput, hash+" is not a commit")
	}
	return nil
}
