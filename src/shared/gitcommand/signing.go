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

// returningOptions go back to what was there, without any new commit.
var returningOptions = []string{"--abort", "--quit"}

const signSetting = "commit.gpgsign"

// falseValues are how git writes that a setting is off.
var falseValues = []string{"", "0", "false", "no", "off"}

// signer signs what a command commits, and only that: a hook of the
// repository, in the sandbox, could add commits of its own.
type signer struct {
	protection *protection
	runner     *Runner
	command    string
	// before is the last commit before the command, empty for none.
	before string
	// target is the commit the command was given, empty for none.
	target string
	// concluded are the other parents of a merge that a commit ends.
	concluded []string
	// picked is the commit a commit ends the copy of, empty for none.
	picked string
}

// signer returns nil when nothing is to be signed.
func (protection *protection) signer(ctx context.Context, runner *Runner, command []string) (*signer, error) {
	if !isOneOf(command, committingCommands) || slices.ContainsFunc(command, func(argument string) bool { return slices.Contains(returningOptions, argument) }) {
		return nil, nil
	}
	settings, err := readSettings(ctx, runner.workingDirectory)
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
	signer := &signer{protection: protection, runner: runner, command: command[0]}
	// What is not there is left empty, as before the first commit.
	signer.before = signer.commit(ctx, "HEAD")
	if command[0] == "commit" {
		if merged := signer.commit(ctx, "MERGE_HEAD"); merged != "" {
			signer.concluded = []string{merged}
		}
		signer.picked = signer.commit(ctx, "CHERRY_PICK_HEAD")
		return signer, nil
	}
	// It comes last.
	signer.target = signer.commit(ctx, command[len(command)-1])
	if signer.target == "" {
		// git says what is wrong with it.
		return nil, nil
	}
	return signer, nil
}

// read runs a command that only looks at the repository.
func (signer *signer) read(ctx context.Context, arguments ...string) (string, error) {
	output, err := NewRunner(signer.runner.workingDirectory).Run(ctx, arguments...)
	return strings.TrimSpace(output), err
}

func (signer *signer) commit(ctx context.Context, revision string) string {
	commit, err := signer.read(ctx, "rev-parse", "--verify", "--quiet", "--end-of-options", revision+"^{commit}")
	if err != nil {
		return ""
	}
	return commit
}

// UnsignedError tells that commits are there without the signature the user
// wants.
type UnsignedError struct {
	Reason string
}

func (unsigned *UnsignedError) Error() string {
	return "the commits were made but not signed: " + unsigned.Reason
}

// sign makes the new commits again with a signature, on top of each other, or
// undoes the command when one cannot be signed. Commits that are not those of
// the command stay, without a signature: they may be the work of an agent.
func (signer *signer) sign(ctx context.Context) error {
	last := signer.commit(ctx, "HEAD")
	if last == "" || last == signer.before || last == signer.target {
		return nil
	}
	own, err := signer.protection.openOwn(ctx, signer.runner)
	if err != nil {
		return err
	}
	defer own.discard()
	commits, err := signer.expected(ctx, own, last)
	if err != nil {
		return err
	}
	signed, err := signer.signed(ctx, own, commits, last)
	if err == nil && signed != last {
		_, err = signer.change(ctx, "update-ref", "-m", "sign the new commits", "HEAD", signed, last)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("could not sign the commit, which was undone: %w", err), signer.undo(ctx, last))
	}
	return nil
}

func (signer *signer) change(ctx context.Context, arguments ...string) (string, error) {
	return signer.protection.confinedWithoutHooks(ctx, signer.runner, nil, arguments...)
}

// madeCommit is a commit as far as telling it from another goes.
type madeCommit struct {
	hash    string
	parents []string
	author  string
	// dated is the author with the date, which a copy keeps.
	dated string
}

const commitFormat = "%H%x00%P%x00%an <%ae>%x00%at"

func (signer *signer) commits(ctx context.Context, revisions ...string) ([]madeCommit, error) {
	output, err := signer.read(ctx, slices.Concat([]string{"log", "--reverse", "--topo-order", "--format=" + commitFormat}, revisions, []string{"--"})...)
	if err != nil {
		return nil, err
	}
	commits := []madeCommit{}
	for line := range strings.Lines(output) {
		fields := strings.Split(strings.TrimRight(line, "\n"), "\x00")
		if len(fields) == 4 {
			commits = append(commits, madeCommit{hash: fields[0], parents: strings.Fields(fields[1]), author: fields[2], dated: fields[2] + " " + fields[3]})
		}
	}
	return commits, nil
}

// expected returns the commits the command had to make, the oldest first, or
// fails when there are others.
func (signer *signer) expected(ctx context.Context, own *ownRepository, last string) ([]string, error) {
	if signer.command == "rebase" {
		return signer.expectedCopies(ctx, last)
	}
	parents := []string{}
	if signer.before != "" {
		parents = append(parents, signer.before)
	}
	parents = append(parents, signer.concluded...)
	if signer.command == "merge" {
		parents = append(parents, signer.target)
	}
	made, err := signer.commits(ctx, "--max-count=1", last)
	if err != nil {
		return nil, err
	}
	if len(made) != 1 || !slices.Equal(made[0].parents, parents) {
		return nil, &UnsignedError{Reason: "other commits came with the one asked for, from a hook or an agent"}
	}
	authors, err := signer.authors(ctx, own)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(authors, made[0].author) {
		return nil, &UnsignedError{Reason: "its author is " + made[0].author + ", which a hook may have set"}
	}
	return []string{last}, nil
}

// authors are those the commit may have.
func (signer *signer) authors(ctx context.Context, own *ownRepository) ([]string, error) {
	identity, err := own.git(ctx, nil, nil, "var", "GIT_AUTHOR_IDENT")
	if err != nil {
		return nil, err
	}
	// The date follows.
	name, address, _ := strings.Cut(strings.TrimSpace(identity), " <")
	address, _, _ = strings.Cut(address, ">")
	authors := []string{name + " <" + address + ">"}
	source := signer.picked
	if signer.command == "cherry-pick" {
		source = signer.target
	}
	if source != "" {
		copied, err := signer.commits(ctx, "--max-count=1", source)
		if err != nil {
			return nil, err
		}
		for _, each := range copied {
			authors = append(authors, each.author)
		}
	}
	return authors, nil
}

// expectedCopies returns the commits a rebase had to make: each is a copy of
// one of the branch, with its author and its date.
func (signer *signer) expectedCopies(ctx context.Context, last string) ([]string, error) {
	originals, err := signer.commits(ctx, signer.target+".."+signer.before)
	if err != nil {
		return nil, err
	}
	made, err := signer.commits(ctx, signer.target+".."+last)
	if err != nil {
		return nil, err
	}
	copies := []string{}
	for _, each := range made {
		if slices.ContainsFunc(originals, func(original madeCommit) bool { return original.hash == each.hash }) {
			continue
		}
		index := slices.IndexFunc(originals, func(original madeCommit) bool {
			return original.dated == each.dated && len(original.parents) == len(each.parents)
		})
		if index < 0 {
			return nil, &UnsignedError{Reason: "other commits came with those of the branch, from a hook or an agent"}
		}
		originals = slices.Delete(originals, index, index+1)
		copies = append(copies, each.hash)
	}
	return copies, nil
}

// signed makes the commits again, and returns what stands for the last one.
func (signer *signer) signed(ctx context.Context, own *ownRepository, commits []string, last string) (string, error) {
	if len(commits) == 0 {
		return last, nil
	}
	made := map[string]string{}
	var created strings.Builder
	for _, commit := range commits {
		signed, err := signer.signCommit(ctx, own, commit, made)
		if err != nil {
			return "", err
		}
		made[commit] = signed
		created.WriteString(signed + "\n")
	}
	pack, err := own.git(ctx, strings.NewReader(created.String()), nil, "pack-objects", "--quiet", "--stdout")
	if err != nil {
		return "", err
	}
	if _, err := signer.protection.confinedWithoutHooks(ctx, signer.runner, strings.NewReader(pack), "unpack-objects", "-q"); err != nil {
		return "", err
	}
	if signed := made[last]; signed != "" {
		return signed, nil
	}
	return last, nil
}

// signCommit makes a commit again in the repository of Overdrive, with its
// parents made again before it. Who signs is its committer, whatever it said.
func (signer *signer) signCommit(ctx context.Context, own *ownRepository, commit string, made map[string]string) (string, error) {
	// The message is the rest, as it is.
	content, err := own.git(ctx, nil, nil, "cat-file", "commit", commit)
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
		case "author":
			variables = authorVariables(value)
		case "encoding":
			arguments = append([]string{"-c", "i18n.commitEncoding=" + value}, arguments...)
		}
	}
	output, err := own.git(ctx, strings.NewReader(message), variables, arguments...)
	return strings.TrimSpace(output), err
}

// authorVariables give git who wrote a commit, and when, as another has it.
func authorVariables(identity string) []string {
	name, rest, _ := strings.Cut(identity, " <")
	address, date, _ := strings.Cut(rest, "> ")
	return []string{"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + address, "GIT_AUTHOR_DATE=@" + date}
}

// undo leaves the branch as it was, and the changes of a commit staged, unless
// something else came on top since.
func (signer *signer) undo(ctx context.Context, last string) error {
	var err error
	switch {
	case signer.before == "":
		_, err = signer.change(ctx, "update-ref", "-d", "HEAD", last)
	case signer.command == "commit":
		_, err = signer.change(ctx, "update-ref", "-m", "undo a commit without signature", "HEAD", signer.before, last)
	case signer.commit(ctx, "HEAD") == last:
		_, err = signer.runner.WithoutHooks().Run(ctx, "reset", "--keep", signer.before)
	}
	return err
}
