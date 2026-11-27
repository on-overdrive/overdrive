package sourcecontrol

import (
	"errors"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// CommitActionRequest names a commit of a worktree and, for a new branch or
// tag, its name.
type CommitActionRequest struct {
	WorktreePath string `json:"worktreePath"`
	Hash         string `json:"hash"`
	Name         string `json:"name"`
}

// CheckoutCommit detaches the worktree at the commit.
func (service *Service) CheckoutCommit(request CommitActionRequest) error {
	return onCommit(request, "switch", "--detach", request.Hash)
}

// CheckoutBranch switches the worktree to a local branch.
func (service *Service) CheckoutBranch(worktreePath string, branch string) error {
	if err := checkReferenceName(worktreePath, "refs/heads/", branch); err != nil {
		return err
	}
	return explain(run(worktreePath, "switch", branch))
}

// CreateBranch starts a branch at the commit, without switching to it.
func (service *Service) CreateBranch(request CommitActionRequest) error {
	if err := checkReferenceName(request.WorktreePath, "refs/heads/", request.Name); err != nil {
		return err
	}
	return onCommit(request, "branch", request.Name, request.Hash)
}

// CreateTag tags the commit with a lightweight tag.
func (service *Service) CreateTag(request CommitActionRequest) error {
	if err := checkReferenceName(request.WorktreePath, "refs/tags/", request.Name); err != nil {
		return err
	}
	return onCommit(request, "tag", request.Name, request.Hash)
}

// DeleteTag removes a local tag.
func (service *Service) DeleteTag(worktreePath string, name string) error {
	if err := checkReferenceName(worktreePath, "refs/tags/", name); err != nil {
		return err
	}
	return explain(run(worktreePath, "tag", "--delete", name))
}

// CherryPick applies the commit on top of the branch of the worktree.
func (service *Service) CherryPick(request CommitActionRequest) error {
	return onCommit(request, "cherry-pick", request.Hash)
}

// Revert adds a commit undoing the commit.
func (service *Service) Revert(request CommitActionRequest) error {
	return onCommit(request, "revert", "--no-edit", request.Hash)
}

func onCommit(request CommitActionRequest, arguments ...string) error {
	if err := checkRevision(request.Hash); err != nil {
		return err
	}
	return explain(run(request.WorktreePath, arguments...))
}

func checkReferenceName(worktreePath string, prefix string, name string) error {
	invalid := failures.New(failures.KindInvalidInput, "“"+name+"” is not a valid name")
	if name == "" || strings.HasPrefix(name, "-") {
		return invalid
	}
	if _, err := run(worktreePath, "check-ref-format", prefix+name); err != nil {
		return invalid
	}
	return nil
}

// explain turns a git failure into a message that says what git said.
func explain(_ string, err error) error {
	if err == nil {
		return nil
	}
	var commandError *gitcommand.CommandError
	if errors.As(err, &commandError) {
		for _, line := range strings.Split(commandError.Output, "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "fatal: "), "error: "))
			if line != "" && !strings.HasPrefix(line, "hint:") {
				return failures.Wrap(failures.KindGitFailed, line, err)
			}
		}
	}
	return err
}
