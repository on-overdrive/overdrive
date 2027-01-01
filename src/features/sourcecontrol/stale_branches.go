package sourcecontrol

import (
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// protectedBranches are long-lived branches, never offered for deletion.
var protectedBranches = map[string]bool{"main": true, "master": true, "develop": true}

// staleBranchFields is what for-each-ref prints of each branch, one field
// per tab; the subject comes last, since it is the only one free to hold a
// tab of its own.
const staleBranchFields = "%(refname)%09%(refname:short)%09%(committerdate:iso-strict)%09%(worktreepath)%09%(symref)%09%(objectname)%09%(upstream)%09%(upstream:track)%09%(authorname)%09%(contents:subject)"

// staleBranchFieldCount is the number of fields of staleBranchFields.
const staleBranchFieldCount = 10

// StaleBranchesRequest asks for the branches of a repository whose last
// commit is older than a number of days.
type StaleBranchesRequest struct {
	RepositoryPath string `json:"repositoryPath"`
	BaseBranch     string `json:"baseBranch"`
	OlderThanDays  int    `json:"olderThanDays"`
	// Kept are the patterns of the branches the user keeps for good, such as
	// release/*: a star stands for any characters, slashes included.
	Kept []string `json:"kept"`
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
	// Commit is its last commit: deleting the branch is refused once it
	// moved, and restoring it starts from there.
	Commit string `json:"commit"`
	// Author and Subject are those of its last commit, to recognize it.
	Author  string `json:"author"`
	Subject string `json:"subject"`
	// Merged tells that its commits are all in the base branch, so deleting
	// it loses nothing.
	Merged bool `json:"merged"`
	// OnlyHere tells that some of its commits are on no other branch: on no
	// remote for a local branch, in no local branch for a remote one.
	OnlyHere bool `json:"onlyHere"`
}

// StaleBranches lists the branches whose last commit is older than asked,
// the oldest first. Protected and kept branches, the base branch and the
// branches checked out in a worktree are left out.
func (service *Service) StaleBranches(request StaleBranchesRequest) ([]StaleBranch, error) {
	if request.OlderThanDays <= 0 {
		return nil, failures.New(failures.KindInvalidInput, "give a number of days above zero")
	}
	output, err := run(request.RepositoryPath, "for-each-ref", "--format="+staleBranchFields, "refs/heads", "refs/remotes")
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
	return parseStaleBranches(output, merged, protection{baseBranch: request.BaseBranch, kept: request.Kept}, threshold), nil
}

// branchLine is a branch as for-each-ref printed it.
type branchLine struct {
	reference string
	branch    StaleBranch
	at        time.Time
	upstream  string
	track     string
	excluded  bool
}

func parseStaleBranches(output string, merged map[string]bool, protected protection, threshold time.Time) []StaleBranch {
	lines := []branchLine{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.SplitN(strings.TrimRight(line, "\r"), "\t", staleBranchFieldCount)
		if len(fields) != staleBranchFieldCount {
			continue
		}
		reference, short := fields[0], fields[1]
		at, err := time.Parse(time.RFC3339, fields[2])
		if err != nil {
			continue
		}
		branch := StaleBranch{
			Name:         short,
			LastCommitAt: at.UTC().Format(time.RFC3339),
			Commit:       fields[5],
			Author:       fields[8],
			Subject:      fields[9],
			Merged:       merged[reference],
		}
		if !strings.HasPrefix(reference, "refs/heads/") {
			remote, name, ok := strings.Cut(short, "/")
			if !ok {
				continue
			}
			branch.Remote, branch.Name = remote, name
		}
		lines = append(lines, branchLine{
			reference: reference,
			branch:    branch,
			at:        at,
			upstream:  fields[6],
			track:     fields[7],
			// A symbolic reference, such as origin/HEAD, is no branch of its
			// own; a branch checked out in a worktree is in use.
			excluded: fields[4] != "" || fields[3] != "",
		})
	}
	// The remote branches a local branch holds every commit of.
	heldLocally := map[string]bool{}
	for _, line := range lines {
		if line.branch.Remote == "" && line.upstream != "" && !strings.Contains(line.track, "behind") {
			heldLocally[line.upstream] = true
		}
	}
	found := []branchLine{}
	for _, line := range lines {
		if line.excluded || !line.at.Before(threshold) || protected.covers(line.branch.Name) {
			continue
		}
		if !line.branch.Merged {
			if line.branch.Remote == "" {
				line.branch.OnlyHere = line.upstream == "" || strings.Contains(line.track, "gone") || strings.Contains(line.track, "ahead")
			} else {
				line.branch.OnlyHere = !heldLocally[line.reference]
			}
		}
		found = append(found, line)
	}
	sort.SliceStable(found, func(first int, second int) bool { return found[first].at.Before(found[second].at) })
	branches := make([]StaleBranch, 0, len(found))
	for _, entry := range found {
		branches = append(branches, entry.branch)
	}
	return branches
}

// protection is what keeps a branch from deletion: the base branch, and the
// patterns the user keeps, besides the long-lived branches.
type protection struct {
	baseBranch string
	kept       []string
}

// covers reports whether a branch is kept for good: a long-lived one, the
// base branch, given with or without its remote, or one matching a kept
// pattern.
func (protected protection) covers(name string) bool {
	if protectedBranches[name] {
		return true
	}
	_, baseName, hasRemote := strings.Cut(protected.baseBranch, "/")
	if protected.baseBranch != "" && (name == protected.baseBranch || (hasRemote && name == baseName)) {
		return true
	}
	for _, pattern := range protected.kept {
		if matchesBranchPattern(pattern, name) {
			return true
		}
	}
	return false
}

// matchesBranchPattern tells whether a branch name matches a pattern where a
// star stands for any characters, slashes included.
func matchesBranchPattern(pattern string, name string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return false
	}
	parts := strings.Split(pattern, "*")
	for index, part := range parts {
		parts[index] = regexp.QuoteMeta(part)
	}
	matched, err := regexp.MatchString("^"+strings.Join(parts, ".*")+"$", name)
	return err == nil && matched
}

// DeleteBranchRequest names a branch to delete from a repository: a local
// one, or one on a remote when Remote is set.
type DeleteBranchRequest struct {
	RepositoryPath string `json:"repositoryPath"`
	Name           string `json:"name"`
	Remote         string `json:"remote"`
	// Commit is the last commit the user saw on the branch: a branch that
	// moved since is not deleted. Empty deletes it wherever it is.
	Commit string `json:"commit"`
	// BaseBranch and Kept protect branches as they do when listing.
	BaseBranch string   `json:"baseBranch"`
	Kept       []string `json:"kept"`
	// WithoutHooks pushes without the hook: only the user may choose it.
	WithoutHooks bool `json:"withoutHooks"`
}

// DeleteBranch deletes a local branch, its commits merged or not, or a
// branch on a remote, for everyone using it. A protected or kept branch, and
// one that moved since the user saw it, are refused.
func (service *Service) DeleteBranch(request DeleteBranchRequest) error {
	if (protection{baseBranch: request.BaseBranch, kept: request.Kept}).covers(request.Name) {
		return failures.New(failures.KindInvalidInput, request.Name+" is a protected branch")
	}
	if request.Remote == "" {
		if err := checkReferenceName(request.RepositoryPath, "refs/heads/", request.Name); err != nil {
			return err
		}
		if err := checkUnmoved(request.RepositoryPath, "refs/heads/"+request.Name, request.Commit); err != nil {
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
	arguments := []string{"push"}
	if request.Commit != "" {
		if err := checkCommitName(request.Commit); err != nil {
			return err
		}
		// The remote refuses the deletion when the branch moved there.
		arguments = append(arguments, "--force-with-lease=refs/heads/"+request.Name+":"+request.Commit)
	}
	arguments = append(arguments, request.Remote, "--delete", request.Name)
	err := runOnNetworkWith(runnerOf(request.RepositoryPath, request.WithoutHooks), "could not delete "+request.Name+" from "+request.Remote, arguments...)
	if err != nil && remoteBranchMissing(err) {
		// Gone from the remote already, as when it deletes merged branches:
		// only the copy of the last fetch was left.
		return explain(run(request.RepositoryPath, "update-ref", "-d", "refs/remotes/"+request.Remote+"/"+request.Name))
	}
	return err
}

// missingRemoteBranch is what git says when it is asked to delete a branch
// the remote no longer has.
const missingRemoteBranch = "remote ref does not exist"

// remoteBranchMissing tells whether a push deleting a branch failed because
// the remote no longer had it.
func remoteBranchMissing(err error) bool {
	var commandError *gitcommand.CommandError
	return errors.As(err, &commandError) && strings.Contains(commandError.Output, missingRemoteBranch)
}

// RestoreBranchRequest names a branch deleted a moment ago, to create again
// on the commit it was on.
type RestoreBranchRequest struct {
	RepositoryPath string `json:"repositoryPath"`
	Name           string `json:"name"`
	Remote         string `json:"remote"`
	Commit         string `json:"commit"`
	// WithoutHooks pushes without the hook: only the user may choose it.
	WithoutHooks bool `json:"withoutHooks"`
}

// RestoreBranch creates again a branch deleted a moment ago, locally or on
// its remote; a branch of that name created since is left alone.
func (service *Service) RestoreBranch(request RestoreBranchRequest) error {
	if err := checkCommitName(request.Commit); err != nil {
		return err
	}
	if request.Remote == "" {
		if err := checkReferenceName(request.RepositoryPath, "refs/heads/", request.Name); err != nil {
			return err
		}
		return explain(run(request.RepositoryPath, "branch", request.Name, request.Commit))
	}
	if err := checkRemote(request.RepositoryPath, request.Remote); err != nil {
		return err
	}
	if err := checkReferenceName(request.RepositoryPath, "refs/remotes/"+request.Remote+"/", request.Name); err != nil {
		return err
	}
	// The empty lease refuses the push when the branch exists again there.
	return runOnNetworkWith(runnerOf(request.RepositoryPath, request.WithoutHooks), "could not restore "+request.Name+" on "+request.Remote,
		"push", "--force-with-lease=refs/heads/"+request.Name+":", request.Remote, request.Commit+":refs/heads/"+request.Name)
}

// commitNamePattern is a full or abbreviated commit name.
var commitNamePattern = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

func checkCommitName(commit string) error {
	if !commitNamePattern.MatchString(commit) {
		return failures.New(failures.KindInvalidInput, "“"+commit+"” is not a commit")
	}
	return nil
}

// checkUnmoved refuses a branch whose last commit is no longer the one the
// user saw; an empty commit checks nothing.
func checkUnmoved(repositoryPath string, reference string, commit string) error {
	if commit == "" {
		return nil
	}
	if err := checkCommitName(commit); err != nil {
		return err
	}
	output, err := run(repositoryPath, "rev-parse", "--verify", "--quiet", reference)
	if err != nil {
		return failures.New(failures.KindNotFound, "the branch no longer exists")
	}
	if !strings.HasPrefix(strings.TrimSpace(output), commit) {
		return failures.New(failures.KindConflict, "the branch got new commits since it was listed: look at it again before deleting it")
	}
	return nil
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
