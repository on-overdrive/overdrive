//go:build windows

package ports

import (
	"context"
	"strconv"
)

func readListeners(ctx context.Context) ([]Listener, error) {
	listeners := []Listener{}
	for _, protocol := range []string{"TCP", "TCPv6"} {
		output, err := run(ctx, "netstat", "-ano", "-p", protocol)
		if err != nil {
			return nil, err
		}
		listeners = append(listeners, parseNetstat(output)...)
	}
	output, err := run(ctx, "tasklist", "/fo", "csv", "/nh")
	if err != nil {
		return nil, err
	}
	names := parseTasklist(output)
	for index := range listeners {
		listeners[index].ProcessName = names[listeners[index].ProcessID]
	}
	return listeners, nil
}

// stopProcess ends the process tree: a build tool or a shell often listens
// through a child process.
func stopProcess(ctx context.Context, processID int) error {
	_, err := run(ctx, "taskkill", "/PID", strconv.Itoa(processID), "/T", "/F")
	return err
}
