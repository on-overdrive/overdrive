package gitcommand

import (
	"context"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
)

// ReadProtection tells in which folders git reads without running any program
// the repository sets up, such as a hook, a filter or a file monitor. An agent
// in a sandbox may have written both the program and the configuration that
// names it, and Overdrive runs git outside that sandbox.
type ReadProtection struct {
	// Applies tells whether the reads in a folder are protected.
	Applies func(directory string) bool
	// Folder holds the configurations the protected reads use instead of those
	// of the repositories. Agents must not write there.
	Folder string
}

// readProtection is shared by every runner, so that no caller can forget it.
var readProtection atomic.Pointer[protectedReads]

type protectedReads struct {
	applies        func(directory string) bool
	configurations *readConfigurations
}

// ProtectReads protects the reads of every runner from now on; nil stops
// protecting them.
func ProtectReads(protection *ReadProtection) {
	if protection == nil {
		readProtection.Store(nil)
		return
	}
	readProtection.Store(&protectedReads{applies: protection.Applies, configurations: newReadConfigurations(protection.Folder)})
}

// ReadsProtected reports whether the reads in a folder are protected.
func ReadsProtected(directory string) bool {
	protection := readProtection.Load()
	return protection.covers(directory)
}

func (protection *protectedReads) covers(directory string) bool {
	return protection != nil && protection.applies(directory)
}

// invocation is how git runs: its arguments, and the variables it gets besides
// those of Overdrive.
type invocation struct {
	arguments   []string
	environment []string
	// restore gives the output the paths it would have without protection; nil
	// leaves it as it is.
	restore func(output string) string
}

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

// invocationOf protects a read when its folder asks for it, and leaves every
// other command as it is.
func invocationOf(ctx context.Context, directory string, arguments []string) (invocation, error) {
	position, protection := commandPosition(arguments), readProtection.Load()
	if position == len(arguments) || !reads(arguments[position:]) || !protection.covers(directory) {
		return invocation{arguments: arguments}, nil
	}
	command := arguments[position]
	if slices.Contains(comparingCommands, command) {
		arguments = slices.Insert(slices.Clone(arguments), position+1, leaveNestedRepositories)
	}
	if !linksFiles {
		return overridePrograms(ctx, directory, arguments, position)
	}
	protected, err := protection.configurations.use(ctx, directory, arguments)
	if command != "for-each-ref" {
		// Only the references tell where the checkouts are.
		protected.restore = nil
	}
	return protected, err
}

// linksFiles tells a system where any program may link files. On Windows that
// takes a right most users lack.
const linksFiles = runtime.GOOS != "windows"

// commandPosition is where the command is among the arguments, after the
// settings given to git itself.
func commandPosition(arguments []string) int {
	position := 0
	for position+1 < len(arguments) && arguments[position] == "-c" {
		position += 2
	}
	return position
}

func reads(arguments []string) bool {
	if !slices.Contains(readCommands, arguments[0]) {
		return false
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
