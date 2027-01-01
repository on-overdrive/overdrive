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
	// WithoutHooks skips the hooks of a merge or a rebase: only the user may
	// choose it.
	WithoutHooks bool `json:"withoutHooks"`
}

// CheckoutCommit detaches the worktree at the commit.
func (service *Service) CheckoutCommit(request CommitActionRequest) error {
	return onCommit(request, "switch", "--detach", request.Hash)
}

// CheckoutBranch switches the worktree to a branch; a branch only on the
// remote gets a local copy following it.
func (service *Service) CheckoutBranch(worktreePath string, branch string) error {
	if err := checkReferenceName(worktreePath, "refs/heads/", branch); err != nil {
		return err
	}
	return explain(run(worktreePath, "switch", branch))
}

// Branch is a branch a worktree can switch to.
type Branch struct {
	// Name is the local name: switching to a remote branch creates it.
	Name string `json:"name"`
	// Remote is the remote branch, such as origin/feature, of a branch with no
	// local copy yet; empty for a local branch.
	Remote  string `json:"remote"`
	Current bool   `json:"current"`
	// CheckedOutElsewhere tells that another worktree has the branch, which
	// git then refuses to switch to.
	CheckedOutElsewhere bool `json:"checkedOutElsewhere"`
}

// Branches lists the local branches, then the remote ones without a local
// copy.
func (service *Service) Branches(worktreePath string) ([]Branch, error) {
	output, err := run(worktreePath, "for-each-ref", "--format=%(refname)%09%(refname:short)%09%(HEAD)%09%(worktreepath)%09%(symref)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, explain(output, err)
	}
	return parseBranches(output), nil
}

func parseBranches(output string) []Branch {
	branches := []Branch{}
	local := map[string]bool{}
	var remotes []Branch
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(fields) != 5 || fields[4] != "" {
			continue
		}
		reference, short := fields[0], fields[1]
		if strings.HasPrefix(reference, "refs/heads/") {
			current := fields[2] == "*"
			local[short] = true
			branches = append(branches, Branch{Name: short, Current: current, CheckedOutElsewhere: !current && fields[3] != ""})
			continue
		}
		_, name, found := strings.Cut(short, "/")
		if found && name != "HEAD" {
			remotes = append(remotes, Branch{Name: name, Remote: short})
		}
	}
	for _, remote := range remotes {
		if !local[remote.Name] {
			local[remote.Name] = true
			branches = append(branches, remote)
		}
	}
	return branches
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
	if err == nil || saysWhy(err) {
		return err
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
	// WithoutHooks pushes without the hook: only the user may choose it.
	WithoutHooks bool `json:"withoutHooks"`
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
	if request.RenameRemote && gitcommand.Protected(worktreePath) {
		return renameOnRemote(request, renamed, remote)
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

// renameOnRemote publishes the new name and deletes the old one in one push, so
// that a hook stops both or none: the branch then has its old name again.
func renameOnRemote(request RenameBranchRequest, renamed RenamedBranch, remote string) (RenamedBranch, error) {
	worktreePath := request.WorktreePath
	_, err := runWith(runnerOf(worktreePath, request.WithoutHooks), "push", "--set-upstream", remote, renamed.Name, ":refs/heads/"+renamed.PreviousName)
	if failures.Is(err, failures.KindHookFailed) {
		if _, undoError := run(worktreePath, "branch", "--move", renamed.Name, renamed.PreviousName); undoError != nil {
			return renamed, failures.Wrap(failures.KindGitFailed, readableMessage(err)+", and the branch here kept its new name", errors.Join(err, undoError))
		}
		return RenamedBranch{}, err
	}
	if err = explain("", err); err != nil {
		message := "renamed here, but could not publish " + renamed.Name
		if _, missing := run(worktreePath, "show-ref", "--verify", "--quiet", "refs/remotes/"+remote+"/"+renamed.Name); missing == nil {
			message = "published " + renamed.Name + ", but could not delete " + renamed.PreviousName + " from " + remote
		}
		return renamed, failures.Wrap(failures.KindGitFailed, message+": "+readableMessage(err), err)
	}
	renamed.RenamedRemote = true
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
