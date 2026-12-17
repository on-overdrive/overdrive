//go:build !windows

package conversations

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// writerLookupTimeout bounds the search of the processes of a shell.
	writerLookupTimeout = 10 * time.Second
	// shellStopGrace is how long a shell may take to end cleanly, before it
	// is killed.
	shellStopGrace    = 3 * time.Second
	shellStopInterval = 50 * time.Millisecond
)

// stopWritersOf ends the processes that print to a file. Claude Code gives
// each background command a process group of its own, and the file as its
// standard output. One that already ended is no failure.
func stopWritersOf(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), writerLookupTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, "lsof", "-F", "pgf", "--", path).Output()
	var exitError *exec.ExitError
	// lsof exits with 1 when no process has the file open.
	if err != nil && (!errors.As(err, &exitError) || exitError.ExitCode() != 1) {
		return fmt.Errorf("find the processes of the shell: %w", err)
	}
	groups, others := printingGroups(string(output))
	if len(groups) == 0 && others {
		return failures.New(failures.KindNotFound, "the process of this shell cannot be told apart from its agent")
	}
	for _, group := range groups {
		if err := stopGroup(group); err != nil {
			return fmt.Errorf("stop the shell: %w", err)
		}
	}
	return nil
}

// printingGroups reads `lsof -F pgf`: a "p" line opens a process, "g" gives
// its group and each "f" a descriptor of the file. It returns the groups whose
// standard output is the file, and whether another process has it open, such
// as the agent or a reader, which must not be stopped.
func printingGroups(output string) (groups []int, others bool) {
	group, prints, opened := 0, false, false
	known := map[int]bool{}
	flush := func() {
		switch {
		case prints && group > 1 && !known[group]:
			known[group] = true
			groups = append(groups, group)
		case opened && !prints:
			others = true
		}
		group, prints, opened = 0, false, false
	}
	for line := range strings.Lines(output) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		switch value := line[1:]; line[0] {
		case 'p':
			flush()
			opened = true
		case 'g':
			group, _ = strconv.Atoi(value)
		case 'f':
			prints = prints || value == "1"
		}
	}
	flush()
	return groups, others
}

// stopGroup asks a process group to end, then kills what is left of it.
func stopGroup(group int) error {
	if err := syscall.Kill(-group, syscall.SIGTERM); err != nil {
		return ignoreGone(err)
	}
	for deadline := time.Now().Add(shellStopGrace); time.Now().Before(deadline); time.Sleep(shellStopInterval) {
		if errors.Is(syscall.Kill(-group, 0), syscall.ESRCH) {
			return nil
		}
	}
	return ignoreGone(syscall.Kill(-group, syscall.SIGKILL))
}

func ignoreGone(err error) error {
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
