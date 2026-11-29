//go:build darwin

package terminalhost

import (
	"bytes"
	"encoding/binary"

	"golang.org/x/sys/unix"
)

// processArguments reads the command line of a process through the
// kern.procargs2 sysctl: the argument count, the executable path, padding,
// then the arguments, each ending with a zero byte.
func processArguments(processID int) []string {
	raw, err := unix.SysctlRaw("kern.procargs2", processID)
	if err != nil || len(raw) < 4 {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(raw[:4]))
	rest := raw[4:]

	executableEnd := bytes.IndexByte(rest, 0)
	if executableEnd < 0 {
		return nil
	}
	rest = rest[executableEnd:]
	rest = bytes.TrimLeft(rest, "\x00")

	arguments := make([]string, 0, count)
	for len(arguments) < count && len(rest) > 0 {
		end := bytes.IndexByte(rest, 0)
		if end < 0 {
			arguments = append(arguments, string(rest))
			break
		}
		arguments = append(arguments, string(rest[:end]))
		rest = rest[end+1:]
	}
	return arguments
}
