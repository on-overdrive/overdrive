package gitcommand

import (
	"context"
	"runtime"
	"slices"
	"strings"
)

// readCommands only read the repository. git may run a program for each of
// them, if only to fetch an object it misses.
var readCommands = []string{
	"cat-file", "cherry", "commit-tree", "diff", "for-each-ref", "log", "ls-files", "merge-base", "merge-tree",
	"rev-list", "rev-parse", "show", "show-ref", "status",
}

// pathOptions make rev-parse tell where git keeps something. It then runs
// nothing, and has to answer for the repository as it is.
var pathOptions = []string{"--absolute-git-dir", "--git-", "--is-", "--show-"}

// comparingCommands look into the nested repositories, each with its own
// configuration, unless told not to.
var comparingCommands = []string{"diff", "status"}

// leaveNestedRepositories still tells that one is at another commit. Only the
// command line goes over what .gitmodules asks for.
const leaveNestedRepositories = "--ignore-submodules=dirty"

// reading makes a read use the harmless part of the configuration.
func (protection *protection) reading(ctx context.Context, directory string, arguments []string, position int) (invocation, error) {
	command := arguments[position]
	if slices.Contains(comparingCommands, command) {
		arguments = slices.Insert(slices.Clone(arguments), position+1, leaveNestedRepositories)
	}
	if !linksFiles {
		overridden, err := overridePrograms(ctx, directory, arguments, position)
		if err != nil {
			return invocation{}, err
		}
		objects, err := protection.configurations.objects(directory)
		if objects != "" {
			overridden.environment = append(overridden.environment, objectsVariable+objects)
		}
		return overridden, err
	}
	protected, err := protection.configurations.use(ctx, directory, arguments)
	protected.environment = append(protected.environment, readOnlyEnvironment()...)
	if command != "for-each-ref" {
		// Only the references tell where the checkouts are.
		protected.restore = nil
	}
	return protected, err
}

// linksFiles tells a system where any program may link files. On Windows that
// takes a right most users lack.
const linksFiles = runtime.GOOS != "windows"

func reads(arguments []string) bool {
	if !isOneOf(arguments, readCommands) {
		return readsReferences(arguments)
	}
	return arguments[0] != "rev-parse" || !slices.ContainsFunc(arguments[1:], func(argument string) bool {
		return slices.ContainsFunc(pathOptions, func(option string) bool { return strings.HasPrefix(argument, option) })
	})
}

// readOnlyEnvironment keeps a read from writing the index, and from fetching an
// object the repository misses.
func readOnlyEnvironment() []string {
	return []string{"GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1"}
}
