package confinement

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/process"
)

const (
	// trialLimit bounds the trial of a sandbox, which starts nothing but it.
	trialLimit = 30 * time.Second
	// trialClosingDelay is how long the output of the trial may stay open.
	trialClosingDelay = time.Second
)

// Command confines a command Overdrive runs itself, for work an agent did in a
// sandbox: what the agent wrote must not run freer than the agent.
//
// On macOS and Linux the command reads what the user reads but the hidden
// paths, reaches local ports only, and talks to no program outside its
// sandbox, such as Docker. When two paths hold a file, the closest one decides
// what may be done with it. On Windows it is confined as an agent is there,
// which limits neither what it reads nor the network.
type Command struct {
	Confinement
	// HiddenPaths cannot be read, such as the credentials of the user. Those
	// that do not exist are left out.
	HiddenPaths []string
}

// Try starts a program that does nothing in the sandbox, and returns why it
// could not: a command that fails for that reason looks like any other.
func (confined Command) Try(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, trialLimit)
	defer cancel()
	program := []string{"/bin/sh", "-c", ":"}
	if runtime.GOOS == "windows" {
		program = []string{"cmd", "/c", "exit 0"}
	}
	trial := exec.CommandContext(ctx, program[0], program[1:]...)
	trial.Dir = confined.TemporaryFolder
	trial.WaitDelay = trialClosingDelay
	process.HideConsoleWindow(trial)
	release, err := confined.Apply(trial)
	if err != nil {
		return err
	}
	output, err := trial.CombinedOutput()
	err = errors.Join(err, release())
	if said := strings.TrimSpace(string(output)); err != nil && said != "" {
		return fmt.Errorf("%w: %s", err, said)
	}
	return err
}

// access is what the sandbox lets a command do with a path and all it holds.
type access int

const (
	writable access = iota
	// pinned stays in its place, with what it holds writable: moved away, a
	// folder takes along the protection of what is in it.
	pinned
	readOnly
	hidden
)

type rule struct {
	path   string
	access access
}

// rules are what the sandbox allows, where a later rule wins over an earlier
// one: the closest to a file comes last.
func (confined Command) rules() ([]rule, error) {
	if err := confined.validateFolders(); err != nil {
		return nil, err
	}
	rules := []rule{}
	for _, folder := range slices.Concat(confined.WritableFolders, []string{confined.TemporaryFolder}) {
		resolved, err := filepath.EvalSymlinks(folder)
		if err != nil {
			return nil, fmt.Errorf("finding a folder of the sandbox: %w", err)
		}
		rules = append(rules, rule{resolved, writable})
	}
	for path, allowed := range confined.optional() {
		resolved, err := filepath.EvalSymlinks(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("finding a path of the sandbox: %w", err)
		}
		rules = append(rules, rule{resolved, allowed})
	}
	roots := slices.Clone(rules)
	for _, path := range confined.ProtectedPaths {
		place, err := placeOf(path)
		if err != nil {
			return nil, fmt.Errorf("protecting a path of the sandbox: %w", err)
		}
		rules = append(rules, rule{place, readOnly})
		if target, err := filepath.EvalSymlinks(place); err == nil && target != place {
			rules = append(rules, rule{target, readOnly})
		}
	}
	for _, closed := range slices.Clone(rules) {
		if closed.access != readOnly && closed.access != hidden {
			continue
		}
		for folder := filepath.Dir(closed.path); holds(roots, writable, folder); folder = filepath.Dir(folder) {
			// Pinned, a folder of a closed one would be writable again.
			if !holds(rules, readOnly, folder) && !holds(rules, hidden, folder) {
				rules = append(rules, rule{folder, pinned})
			}
		}
	}
	slices.SortStableFunc(rules, func(first rule, second rule) int {
		return cmp.Or(cmp.Compare(len(first.path), len(second.path)), cmp.Compare(first.path, second.path), cmp.Compare(first.access, second.access))
	})
	return slices.Compact(rules), nil
}

// optional are the paths left out when they do not exist.
func (confined Command) optional() map[string]access {
	paths := map[string]access{}
	for _, path := range slices.Concat(confined.CacheFolders, confined.WritableFiles) {
		paths[path] = writable
	}
	for _, path := range confined.HiddenPaths {
		paths[path] = hidden
	}
	return paths
}

func (confined Command) validateFolders() error {
	if len(confined.WritableFolders) == 0 || confined.TemporaryFolder == "" {
		return errors.New("a confined command needs a writable folder and a temporary one")
	}
	return nil
}

// holds tells whether one of the rules of an access covers a path.
func holds(rules []rule, allowed access, path string) bool {
	return slices.ContainsFunc(rules, func(each rule) bool {
		return each.access == allowed && (path == each.path || strings.HasPrefix(path, each.path+string(filepath.Separator)))
	})
}

// placeOf is where a path is or would be, once the links that lead to it are
// followed: not its own, which the sandbox protects as it is.
func placeOf(path string) (string, error) {
	folder, name := filepath.Split(filepath.Clean(path))
	folder = filepath.Clean(folder)
	resolved, err := filepath.EvalSymlinks(folder)
	if errors.Is(err, os.ErrNotExist) && folder != path {
		resolved, err = placeOf(folder)
	}
	return filepath.Join(resolved, name), err
}
