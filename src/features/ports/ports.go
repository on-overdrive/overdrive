// Package ports lists the processes listening on a TCP port and stops them,
// such as a development server left running.
package ports

import (
	"context"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// readTimeout bounds the system commands that list the listeners.
const readTimeout = 10 * time.Second

// Listener is a process listening on a TCP port.
type Listener struct {
	Port        int    `json:"port"`
	Address     string `json:"address"`
	ProcessID   int    `json:"processId"`
	ProcessName string `json:"processName"`
	// Own marks overdrive itself, which cannot be stopped from here.
	Own bool `json:"own"`
}

// Service lists the listening processes and stops them.
type Service struct {
	read         func(ctx context.Context) ([]Listener, error)
	stop         func(ctx context.Context, processID int) error
	ownProcessID int
}

// NewService returns the ports service of this computer.
func NewService() *Service {
	return &Service{read: readListeners, stop: stopProcess, ownProcessID: os.Getpid()}
}

// Listeners returns the processes listening on a TCP port, by port. A process
// listening on IPv4 and IPv6 shows once.
func (service *Service) Listeners() ([]Listener, error) {
	ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
	defer cancel()
	listeners, err := service.read(ctx)
	if err != nil {
		return nil, failures.Wrap(failures.KindExecutableMissing, "could not list the listening ports: "+err.Error(), err)
	}
	seen := map[[2]int]bool{}
	unique := []Listener{}
	for _, listener := range listeners {
		key := [2]int{listener.Port, listener.ProcessID}
		if seen[key] {
			continue
		}
		seen[key] = true
		listener.Own = listener.ProcessID == service.ownProcessID
		unique = append(unique, listener)
	}
	sort.SliceStable(unique, func(first, second int) bool {
		return unique[first].Port < unique[second].Port
	})
	return unique, nil
}

// Stop ends a process and, on Windows, the processes it started.
func (service *Service) Stop(processID int) error {
	if processID <= 0 {
		return failures.New(failures.KindInvalidInput, "no process to stop")
	}
	if processID == service.ownProcessID {
		return failures.New(failures.KindInvalidInput, "overdrive cannot stop itself")
	}
	ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
	defer cancel()
	if err := service.stop(ctx, processID); err != nil {
		return failures.Wrap(failures.KindInvalidInput, "could not stop process "+strconv.Itoa(processID)+": "+err.Error(), err)
	}
	return nil
}
