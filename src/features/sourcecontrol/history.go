package sourcecontrol

import (
	"strconv"
	"strings"
)

const (
	defaultHistoryLimit = 200
	maximumHistoryLimit = 1000
	// Separators of the log format: between fields, and after each commit.
	fieldSeparator  = "\x1f"
	recordSeparator = "\x1e"
	historyFormat   = "--format=%H%x1f%P%x1f%an%x1f%at%x1f%D%x1f%s%x1e"
)

// HistoryRequest asks for the commits of a worktree: its branch and its base
// branch, or every branch.
type HistoryRequest struct {
	WorktreePath string `json:"worktreePath"`
	BaseBranch   string `json:"baseBranch"`
	AllBranches  bool   `json:"allBranches"`
	Limit        int    `json:"limit"`
}

// Commit is one commit of the history, with what a graph needs.
type Commit struct {
	Hash       string      `json:"hash"`
	Parents    []string    `json:"parents"`
	Author     string      `json:"author"`
	Timestamp  int64       `json:"timestamp"`
	References []Reference `json:"references"`
	Subject    string      `json:"subject"`
}

// ReferenceKind tells a branch checked out in the worktree, a local or a
// remote branch, and a tag apart.
type ReferenceKind string

// Kinds of references.
const (
	ReferenceKindHead   ReferenceKind = "head"
	ReferenceKindBranch ReferenceKind = "branch"
	ReferenceKindRemote ReferenceKind = "remote"
	ReferenceKindTag    ReferenceKind = "tag"
)

// Reference is a branch or a tag pointing at a commit.
type Reference struct {
	Name string        `json:"name"`
	Kind ReferenceKind `json:"kind"`
}

// History returns commits newest first, children always before parents.
func (service *Service) History(request HistoryRequest) ([]Commit, error) {
	limit := request.Limit
	if limit <= 0 || limit > maximumHistoryLimit {
		limit = defaultHistoryLimit
	}
	arguments := []string{"log", "--topo-order", "--decorate=full", historyFormat, "-n", strconv.Itoa(limit)}
	if request.AllBranches {
		arguments = append(arguments, "--branches", "--remotes", "--tags", "HEAD")
	} else {
		arguments = append(arguments, "HEAD")
		if base := existingRevision(request.WorktreePath, request.BaseBranch); base != "" {
			arguments = append(arguments, base)
		}
	}
	output, err := run(request.WorktreePath, append(arguments, "--")...)
	if err != nil {
		return nil, err
	}
	return parseHistory(output), nil
}

// existingRevision returns the base branch, or its remote copy, when git
// knows it.
func existingRevision(worktreePath string, branch string) string {
	if branch == "" {
		return ""
	}
	for _, candidate := range []string{branch, defaultRemote + "/" + branch} {
		if _, err := run(worktreePath, "rev-parse", "--verify", "--quiet", candidate+"^{commit}"); err == nil {
			return candidate
		}
	}
	return ""
}

func parseHistory(output string) []Commit {
	commits := []Commit{}
	for _, record := range strings.Split(output, recordSeparator) {
		fields := strings.Split(strings.TrimLeft(record, "\n"), fieldSeparator)
		if len(fields) != 6 || fields[0] == "" {
			continue
		}
		timestamp, _ := strconv.ParseInt(fields[3], 10, 64)
		commits = append(commits, Commit{
			Hash:       fields[0],
			Parents:    nonEmpty(strings.Split(fields[1], " ")),
			Author:     fields[2],
			Timestamp:  timestamp,
			References: parseReferences(fields[4]),
			Subject:    fields[5],
		})
	}
	return commits
}

func nonEmpty(values []string) []string {
	kept := []string{}
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			kept = append(kept, value)
		}
	}
	return kept
}

// parseReferences reads decorations written in full, such as
// "HEAD -> refs/heads/feature, refs/remotes/origin/main, tag: refs/tags/v1".
func parseReferences(decorations string) []Reference {
	references := []Reference{}
	for _, decoration := range nonEmpty(strings.Split(decorations, ", ")) {
		kind := ReferenceKindBranch
		if name, found := strings.CutPrefix(decoration, "HEAD -> "); found {
			decoration, kind = name, ReferenceKindHead
		}
		decoration = strings.TrimPrefix(decoration, "tag: ")
		switch {
		case strings.HasPrefix(decoration, "refs/heads/"):
			references = append(references, Reference{Name: strings.TrimPrefix(decoration, "refs/heads/"), Kind: kind})
		case strings.HasPrefix(decoration, "refs/remotes/") && !strings.HasSuffix(decoration, "/HEAD"):
			references = append(references, Reference{Name: strings.TrimPrefix(decoration, "refs/remotes/"), Kind: ReferenceKindRemote})
		case strings.HasPrefix(decoration, "refs/tags/"):
			references = append(references, Reference{Name: strings.TrimPrefix(decoration, "refs/tags/"), Kind: ReferenceKindTag})
		}
	}
	return references
}
