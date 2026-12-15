package sourcecontrol

import (
	"sort"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// protectedBranches are long-lived branches, never offered for deletion.
var protectedBranches = map[string]bool{"main": true, "master": true, "develop": true}

// StaleBranchesRequest asks for the branches of a repository whose last
// commit is older than a number of days.
type StaleBranchesRequest struct {
	RepositoryPath string `json:"repositoryPath"`
	BaseBranch     string `json:"baseBranch"`
	OlderThanDays  int    `json:"olderThanDays"`
}

// StaleBranch is a local or remote branch without a commit for a while.
type StaleBranch struct {
	// Name is the name of the branch, without its remote.
	Name string `json:"name"`
	// Remote is the remote holding the branch, such as origin; empty for a
	// local branch.
	Remote string `json:"remote"`
	// LastCommitAt is when its last commit was made, in RFC 3339.
	LastCommitAt string `json:"lastCommitAt"`
	// Merged tells that its commits are all in the base branch, so deleting
	// it loses nothing.
	Merged bool `json:"merged"`
}

// StaleBranches lists the branches whose last commit is older than asked,
// the oldest first. Protected branches, the base branch and the branches
// checked out in a worktree are left out.
func (service *Service) StaleBranches(request StaleBranchesRequest) ([]StaleBranch, error) {
	if request.OlderThanDays <= 0 {
		return nil, failures.New(failures.KindInvalidInput, "give a number of days above zero")
	}
	output, err := run(request.RepositoryPath, "for-each-ref",
		"--format=%(refname)%09%(refname:short)%09%(committerdate:iso-strict)%09%(worktreepath)%09%(symref)",
		"refs/heads", "refs/remotes")
	if err != nil {
		return nil, explain(output, err)
	}
	merged := map[string]bool{}
	if request.BaseBranch != "" {
		// A base branch missing locally merges nothing: every branch is
		// then taken as not merged, which is the safe side.
		mergedOutput, mergedErr := run(request.RepositoryPath, "for-each-ref", "--format=%(refname)", "--merged="+request.BaseBranch, "refs/heads", "refs/remotes")
		if mergedErr == nil {
			for _, line := range strings.Split(mergedOutput, "\n") {
				merged[strings.TrimSpace(line)] = true
			}
		}
	}
	threshold := time.Now().Add(-time.Duration(request.OlderThanDays) * 24 * time.Hour)
	return parseStaleBranches(output, merged, request.BaseBranch, threshold), nil
}

func parseStaleBranches(output string, merged map[string]bool, baseBranch string, threshold time.Time) []StaleBranch {
	type dated struct {
		branch StaleBranch
		at     time.Time
	}
	found := []dated{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Split(strings.TrimRight(line, "\r"), "\t")
		// A symbolic reference, such as origin/HEAD, is no branch of its own.
		if len(fields) != 5 || fields[4] != "" || fields[3] != "" {
			continue
		}
		reference, short := fields[0], fields[1]
		at, err := time.Parse(time.RFC3339, fields[2])
		if err != nil || !at.Before(threshold) {
			continue
		}
		branch := StaleBranch{Name: short, LastCommitAt: at.UTC().Format(time.RFC3339), Merged: merged[reference]}
		if !strings.HasPrefix(reference, "refs/heads/") {
			remote, name, ok := strings.Cut(short, "/")
			if !ok {
				continue
			}
			branch.Remote, branch.Name = remote, name
		}
		if isProtectedBranch(branch.Name, baseBranch) {
			continue
		}
		found = append(found, dated{branch: branch, at: at})
	}
	sort.SliceStable(found, func(first int, second int) bool { return found[first].at.Before(found[second].at) })
	branches := make([]StaleBranch, 0, len(found))
	for _, entry := range found {
		branches = append(branches, entry.branch)
	}
	return branches
}

// isProtectedBranch reports whether a branch is kept for good: a long-lived
// one, or the base branch, given with or without its remote.
func isProtectedBranch(name string, baseBranch string) bool {
	if protectedBranches[name] {
		return true
	}
	_, baseName, hasRemote := strings.Cut(baseBranch, "/")
	return name == baseBranch || (hasRemote && name == baseName)
}

// DeleteBranchRequest names a branch to delete from a repository: a local
// one, or one on a remote when Remote is set.
type DeleteBranchRequest struct {
	RepositoryPath string `json:"repositoryPath"`
	Name           string `json:"name"`
	Remote         string `json:"remote"`
}

// DeleteBranch deletes a local branch, its commits merged or not, or a
// branch on a remote, for everyone using it. A protected branch is refused.
func (service *Service) DeleteBranch(request DeleteBranchRequest) error {
	if protectedBranches[request.Name] {
		return failures.New(failures.KindInvalidInput, request.Name+" is a protected branch")
	}
	if request.Remote == "" {
		if err := checkReferenceName(request.RepositoryPath, "refs/heads/", request.Name); err != nil {
			return err
		}
		return explain(run(request.RepositoryPath, "branch", "-D", request.Name))
	}
	if err := checkRemote(request.RepositoryPath, request.Remote); err != nil {
		return err
	}
	if err := checkReferenceName(request.RepositoryPath, "refs/remotes/"+request.Remote+"/", request.Name); err != nil {
		return err
	}
	return runOnNetwork(request.RepositoryPath, "could not delete "+request.Name+" from "+request.Remote, "push", request.Remote, "--delete", request.Name)
}

// checkRemote refuses a remote the repository does not have.
func checkRemote(repositoryPath string, remote string) error {
	output, err := run(repositoryPath, "remote")
	if err != nil {
		return explain(output, err)
	}
	for _, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) == remote {
			return nil
		}
	}
	return failures.New(failures.KindInvalidInput, "no remote is named “"+remote+"”")
}
