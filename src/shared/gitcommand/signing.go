package gitcommand

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// committingCommands make commits, which the user may want signed. A sandbox
// hides the keys: the commits are made there without a signature, and made
// again outside with one, by the program the user chose.
var committingCommands = []string{"cherry-pick", "commit", "merge", "rebase", "revert"}

const signSetting = "commit.gpgsign"

// falseValues are how git writes that a setting is off.
var falseValues = []string{"", "0", "false", "no", "off"}

// signer signs what a command of a folder commits.
type signer struct {
	protection *protection
	directory  string
	// before is the last commit before the command, empty for none.
	before string
	// staged tells that undoing the command leaves its changes staged.
	staged bool
}

// signer returns nil when nothing is to be signed.
func (protection *protection) signer(ctx context.Context, directory string, command []string) (*signer, error) {
	if !isOneOf(command, committingCommands) {
		return nil, nil
	}
	settings, err := readSettings(ctx, directory)
	if err != nil {
		return nil, err
	}
	wanted := false
	for _, each := range settings {
		if each.kind() == signSetting {
			wanted = !slices.Contains(falseValues, strings.ToLower(each.value))
		}
	}
	if !wanted {
		return nil, nil
	}
	signer := &signer{protection: protection, directory: directory, staged: command[0] == "commit"}
	// Without any commit yet, there is none to find.
	signer.before, _ = signer.git(ctx, nil, "rev-parse", "--verify", "--quiet", "HEAD")
	return signer, nil
}

// git runs git with the configuration of the user and nothing of the
// repository.
func (signer *signer) git(ctx context.Context, variables []string, arguments ...string) (string, error) {
	return signer.gitWithInput(ctx, "", variables, arguments...)
}

func (signer *signer) gitWithInput(ctx context.Context, input string, variables []string, arguments ...string) (string, error) {
	prepared, err := signer.protection.owned(ctx, signer.directory, arguments)
	if err != nil {
		return "", err
	}
	prepared.environment = append(prepared.environment, variables...)
	output, err := execute(ctx, signer.directory, strings.NewReader(input), prepared)
	return strings.TrimSpace(output), err
}

// sign makes the new commits again with a signature, on top of each other, or
// undoes the command when one cannot be signed.
func (signer *signer) sign(ctx context.Context) error {
	last, err := signer.git(ctx, nil, "rev-parse", "--verify", "HEAD")
	if err != nil || last == signer.before {
		return err
	}
	signed, err := signer.signed(ctx, last)
	if err == nil && signed != last {
		_, err = signer.git(ctx, nil, "update-ref", "-m", "sign the new commits", "HEAD", signed, last)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("could not sign the commit, which was undone: %w", err), signer.undo(ctx))
	}
	return nil
}

func (signer *signer) signed(ctx context.Context, last string) (string, error) {
	arguments := []string{"rev-list", "--reverse", "--topo-order", last}
	// What another branch has already was not made here.
	if branch, err := signer.git(ctx, nil, "symbolic-ref", "--quiet", "--short", "HEAD"); err == nil {
		arguments = append(arguments, "--not", "--exclude="+branch)
	} else {
		arguments = append(arguments, "--not")
	}
	arguments = append(arguments, "--branches", "--remotes", "--tags")
	if signer.before != "" {
		arguments = append(arguments, signer.before)
	}
	commits, err := signer.git(ctx, nil, arguments...)
	if err != nil {
		return "", err
	}
	made := map[string]string{}
	for commit := range strings.FieldsSeq(commits) {
		if made[commit], err = signer.signCommit(ctx, commit, made); err != nil {
			return "", err
		}
	}
	if signed := made[last]; signed != "" {
		return signed, nil
	}
	return last, nil
}

// signCommit makes a commit again, with its parents made again before it.
func (signer *signer) signCommit(ctx context.Context, commit string, made map[string]string) (string, error) {
	// The message is the rest, as it is.
	content, err := signer.git(ctx, nil, "cat-file", "commit", commit)
	if err != nil {
		return "", err
	}
	headers, message, _ := strings.Cut(content, "\n\n")
	arguments, variables := []string{"commit-tree", "-S"}, []string{}
	for line := range strings.Lines(headers) {
		name, value, _ := strings.Cut(strings.TrimRight(line, "\n"), " ")
		switch name {
		case "tree":
			arguments = append(arguments, value)
		case "parent":
			if again := made[value]; again != "" {
				value = again
			}
			arguments = append(arguments, "-p", value)
		case "author", "committer":
			variables = append(variables, identityVariables(name, value)...)
		case "encoding":
			arguments = append([]string{"-c", "i18n.commitEncoding=" + value}, arguments...)
		}
	}
	return signer.gitWithInput(ctx, message+"\n", variables, arguments...)
}

// identityVariables give git who wrote a commit, and when, as another has it.
func identityVariables(role string, identity string) []string {
	name, rest, _ := strings.Cut(identity, " <")
	address, date, _ := strings.Cut(rest, "> ")
	prefix := "GIT_" + strings.ToUpper(role) + "_"
	return []string{prefix + "NAME=" + name, prefix + "EMAIL=" + address, prefix + "DATE=@" + date}
}

// undo leaves the branch as it was, and the changes of a commit staged.
func (signer *signer) undo(ctx context.Context) error {
	if signer.before == "" {
		_, err := signer.git(ctx, nil, "update-ref", "-d", "HEAD")
		return err
	}
	if signer.staged {
		_, err := signer.git(ctx, nil, "update-ref", "-m", "undo a commit without signature", "HEAD", signer.before)
		return err
	}
	_, err := NewRunner(signer.directory).WithoutHooks().Run(ctx, "reset", "--keep", signer.before)
	return err
}
