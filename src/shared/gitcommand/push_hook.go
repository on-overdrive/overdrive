package gitcommand

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const (
	prePushHook = "pre-push"
	// hookVariable gives the alias below the hook to run.
	hookVariable = "OVERDRIVE_GIT_HOOK"
	hookAlias    = "overdrive-hook"
	// noCommit is what git tells a hook of a branch that is not there.
	noCommit = "0000000000000000000000000000000000000000"
	// executableBits are those a file needs one of for git to run it as a hook.
	executableBits = 0o111
)

// pushedReference is what a push changes on the remote.
type pushedReference struct {
	local  string
	remote string
}

// checkPush runs the pre-push hook of the repository in the sandbox, before a
// push that runs none: the push itself needs the credentials a sandbox hides.
func (protection *protection) checkPush(ctx context.Context, runner *Runner, arguments []string, position int) error {
	configured, err := protection.hookCommands(ctx, runner.workingDirectory)
	if err != nil {
		return err
	}
	hook, err := hookFile(ctx, runner.workingDirectory)
	if err != nil || hook == "" && !configured {
		return err
	}
	// It tells what the push would do, and where.
	trial := slices.Insert(slices.Clone(arguments), position+1, "--dry-run", "--porcelain")
	output, err := protection.reach(ctx, runner.workingDirectory, trial, position)
	if err != nil {
		return err
	}
	address, references := readTrial(output)
	if len(references) == 0 {
		return nil
	}
	remote, input, err := protection.describePush(ctx, runner.workingDirectory, arguments[position+1:], address, references)
	if err != nil {
		return err
	}
	// git hook run takes an input only since version 2.40, which macOS may lack.
	command, variables := []string{"-c", "alias." + hookAlias + `=!"$` + hookVariable + `"`, hookAlias}, []string{hookVariable + "=" + hook}
	if configured {
		// The versions that take hooks from the configuration do have it.
		command, variables = []string{"hook", "run", "--ignore-missing", "--to-stdin=/dev/stdin", prePushHook, "--"}, nil
	}
	_, err = protection.confined(ctx, runner, strings.NewReader(input), append(command, remote, address), variables...)
	var unavailable *SandboxError
	if err != nil && !errors.As(err, &unavailable) && ctx.Err() == nil {
		return &HookError{Hook: prePushHook, Err: err}
	}
	return err
}

// hookCommands reports whether the configuration names commands for the hook.
func (protection *protection) hookCommands(ctx context.Context, directory string) (bool, error) {
	settings, err := readSettings(ctx, directory)
	return slices.ContainsFunc(settings, func(each setting) bool {
		return each.kind() == "hook.event" && strings.EqualFold(each.value, prePushHook)
	}), err
}

// hookFile is where git finds the hook, empty when there is none.
func hookFile(ctx context.Context, directory string) (string, error) {
	output, err := execute(ctx, directory, nil, invocation{arguments: []string{"rev-parse", "--git-path", "hooks/" + prePushHook}})
	if err != nil {
		return "", err
	}
	path := absoluteFrom(directory, filepath.FromSlash(strings.TrimSpace(output)))
	information, err := os.Stat(path)
	if err != nil || information.IsDir() || runtime.GOOS != "windows" && information.Mode()&executableBits == 0 {
		return "", nil
	}
	return path, nil
}

// readTrial reads what a push that changes nothing tells: the address, then a
// line for each reference.
func readTrial(output string) (address string, references []pushedReference) {
	for line := range strings.Lines(output) {
		line = strings.TrimRight(line, "\r\n")
		if to, found := strings.CutPrefix(line, "To "); found {
			address = to
			continue
		}
		fields := strings.Split(line, "\t")
		// "=" is up to date, and "!" refused.
		if len(fields) < 3 || fields[0] == "=" || fields[0] == "!" {
			continue
		}
		if local, remote, found := strings.Cut(fields[1], ":"); found {
			references = append(references, pushedReference{local: local, remote: remote})
		}
	}
	return address, references
}

// describePush gives the name of the remote, and what git tells the hook: each
// reference with its commit here, then there.
func (protection *protection) describePush(ctx context.Context, directory string, options []string, address string, references []pushedReference) (remote string, input string, err error) {
	remote = address
	if remotes, err := execute(ctx, directory, nil, invocation{arguments: []string{"remote"}}); err == nil {
		names := strings.Fields(remotes)
		for _, option := range options {
			if slices.Contains(names, option) {
				remote = option
			}
		}
		if remote == address {
			remote = protection.remoteAt(ctx, directory, names, address)
		}
	}
	// By its name, since git leaves the password out of the address it tells.
	arguments := []string{"ls-remote", "--quiet", remote}
	for _, reference := range references {
		arguments = append(arguments, reference.remote)
	}
	listed, err := protection.reach(ctx, directory, arguments, 0)
	if err != nil {
		return "", "", err
	}
	there := map[string]string{}
	for line := range strings.Lines(listed) {
		commit, name, _ := strings.Cut(strings.TrimSpace(line), "\t")
		there[name] = commit
	}
	var lines strings.Builder
	for _, reference := range references {
		local, commit := reference.local, noCommit
		if local == "" {
			local = "(delete)"
		} else if commit, err = NewRunner(directory).Run(ctx, "rev-parse", "--verify", local); err != nil {
			return "", "", err
		}
		old := there[reference.remote]
		if old == "" {
			old = noCommit
		}
		lines.WriteString(local + " " + strings.TrimSpace(commit) + " " + reference.remote + " " + old + "\n")
	}
	return remote, lines.String(), nil
}

// remoteAt is the remote whose pushes go to an address, or that address.
func (protection *protection) remoteAt(ctx context.Context, directory string, names []string, address string) string {
	for _, name := range names {
		output, err := execute(ctx, directory, nil, invocation{arguments: []string{"remote", "get-url", "--push", "--all", name}})
		if err == nil && slices.Contains(strings.Fields(output), address) {
			return name
		}
	}
	return address
}
