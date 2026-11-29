//go:build linux

package terminalhost

import (
	"os"
	"strconv"
	"strings"
)

// processArguments reads the command line of a process from /proc.
func processArguments(processID int) []string {
	content, err := os.ReadFile("/proc/" + strconv.Itoa(processID) + "/cmdline")
	if err != nil || len(content) == 0 {
		return nil
	}
	return strings.Split(strings.TrimRight(string(content), "\x00"), "\x00")
}
