package confinement

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

const (
	// sandboxProgram is that of Claude Code too, on Linux.
	sandboxProgram = "bwrap"
	// servicesFolder holds the sockets of what runs outside the sandbox, such
	// as Docker and the session of the user, which would act in its place.
	servicesFolder  = "/run"
	temporaryFolder = "/tmp"
	emptyFile       = "/dev/null"
)

// keptServices are the parts of servicesFolder that hold programs.
var keptServices = []string{"/run/current-system", "/run/wrappers"}

// Apply has a command that did not start yet run confined. The function it
// returns has to be called once the command ended: it fails when the command
// made a protected path that did not exist, or replaced a protected link, which
// nothing prevents on Linux.
func (confined Command) Apply(command *exec.Cmd) (func() error, error) {
	program, err := executablelookup.Find(sandboxProgram)
	if err != nil {
		return nil, fmt.Errorf("the sandbox of Linux needs bubblewrap, to install: %w", err)
	}
	rules, err := confined.rules()
	if err != nil {
		return nil, err
	}
	arguments, err := confined.mounts(rules)
	if err != nil {
		return nil, err
	}
	if command.Dir != "" {
		arguments = append(arguments, "--chdir", command.Dir)
	}
	command.Args = slices.Concat([]string{program}, arguments, []string{"--", command.Path}, command.Args[1:])
	command.Path = program
	if command.Env == nil {
		command.Env = os.Environ()
	}
	command.Env = confined.Environment(command.Env)
	before := looseStates(rules)
	return func() error {
		changed := []string{}
		for path, state := range looseStates(rules) {
			if state != before[path] {
				changed = append(changed, path)
			}
		}
		if len(changed) > 0 {
			slices.Sort(changed)
			return fmt.Errorf("it made or replaced what its sandbox protects, to look at and remove: %s", strings.Join(changed, ", "))
		}
		return nil
	}, nil
}

// mounts are the files as the command sees them: a later mount covers what an
// earlier one shows.
func (confined Command) mounts(rules []rule) ([]string, error) {
	mounts := []string{"--die-with-parent", "--unshare-pid", "--unshare-ipc"}
	if !confined.serving {
		// Without them, the command keeps its terminal, where Ctrl+C stops it, and
		// the ports it opens are those of the computer.
		mounts = append(mounts, "--new-session", "--unshare-net")
	}
	mounts = append(mounts, "--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc", "--tmpfs", servicesFolder)
	for _, kept := range keptServices {
		mounts = append(mounts, "--ro-bind-try", kept, kept)
	}
	mounts = append(mounts, "--bind", confined.TemporaryFolder, temporaryFolder)
	for _, each := range rules {
		switch each.access {
		case writable, pinned:
			mounts = append(mounts, "--bind", each.path, each.path)
		case readOnly:
			if information, err := os.Lstat(each.path); err == nil && information.Mode()&os.ModeSymlink == 0 {
				mounts = append(mounts, "--ro-bind", each.path, each.path)
			} else if err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("protecting a path of the sandbox: %w", err)
			}
		case hidden:
			information, err := os.Stat(each.path)
			switch {
			case err != nil:
				return nil, fmt.Errorf("hiding a path from the sandbox: %w", err)
			case information.IsDir():
				mounts = append(mounts, "--tmpfs", each.path)
			default:
				mounts = append(mounts, "--ro-bind", emptyFile, each.path)
			}
		}
	}
	return mounts, nil
}

// looseStates tells how the protected paths that no mount can cover are: those
// that do not exist, and the links.
func looseStates(rules []rule) map[string]string {
	states := map[string]string{}
	for _, each := range rules {
		if each.access != readOnly {
			continue
		}
		information, err := os.Lstat(each.path)
		switch {
		case err != nil:
			states[each.path] = "missing"
		case information.Mode()&os.ModeSymlink != 0:
			target, _ := os.Readlink(each.path)
			states[each.path] = "link to " + target
		default:
			states[each.path] = "there"
		}
	}
	return states
}
