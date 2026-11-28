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

// RenameBranchRequest renames the branch of a worktree, and on its remote
// when RenameRemote is set.
type RenameBranchRequest struct {
	WorktreePath string `json:"worktreePath"`
	Name         string `json:"name"`
	// RenameRemote publishes the new name and deletes the old one from the
	// remote the branch follows.
	RenameRemote bool `json:"renameRemote"`
}

// RenamedBranch tells what a rename did.
type RenamedBranch struct {
	PreviousName string `json:"previousName"`
	Name         string `json:"name"`
	// DroppedUpstream tells that the branch followed a remote branch of its
	// old name and no longer does: the next push publishes the new name, and
	// the old one stays on the remote.
	DroppedUpstream bool `json:"droppedUpstream"`
	// RenamedRemote tells that the remote has the new name instead of the old.
	RenamedRemote bool `json:"renamedRemote"`
}

// RenameBranch renames the branch checked out in a worktree.
func (service *Service) RenameBranch(request RenameBranchRequest) (RenamedBranch, error) {
	worktreePath := request.WorktreePath
	name := strings.TrimSpace(request.Name)
	status, err := service.Status(worktreePath)
	if err != nil {
		return RenamedBranch{}, err
	}
	if status.Branch == "" {
		return RenamedBranch{}, failures.New(failures.KindConflict, "a detached HEAD has no branch to rename")
	}
	renamed := RenamedBranch{PreviousName: status.Branch, Name: name}
	if name == status.Branch {
		return renamed, nil
	}
	if err := checkReferenceName(worktreePath, "refs/heads/", name); err != nil {
		return RenamedBranch{}, err
	}
	if err := explain(run(worktreePath, "branch", "--move", status.Branch, name)); err != nil {
		return RenamedBranch{}, err
	}
	remote, followsOldName := strings.CutSuffix(status.Upstream, "/"+status.Branch)
	if !followsOldName {
		return renamed, nil
	}
	if request.RenameRemote {
		if err := explain(run(worktreePath, "push", "--set-upstream", remote, name)); err != nil {
			return renamed, failures.Wrap(failures.KindGitFailed, "renamed here, but could not publish "+name+": "+readableMessage(err), err)
		}
		if err := explain(run(worktreePath, "push", remote, "--delete", status.Branch)); err != nil {
			return renamed, failures.Wrap(failures.KindGitFailed, "published "+name+", but could not delete "+status.Branch+" from "+remote+": "+readableMessage(err), err)
		}
		renamed.RenamedRemote = true
		return renamed, nil
	}
	// Pushing would otherwise update the remote branch of the old name.
	if err := explain(run(worktreePath, "branch", "--unset-upstream", name)); err != nil {
		return renamed, err
	}
	renamed.DroppedUpstream = true
	return renamed, nil
}

// readableMessage is the message of a failure, without its JSON envelope.
func readableMessage(err error) string {
	var failure *failures.Failure
	if errors.As(err, &failure) {
		return failure.Message
	}
	return err.Error()
}
