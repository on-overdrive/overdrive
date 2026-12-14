// Package ports lists the processes listening on a TCP port and stops them,
// such as a development server left running.
package ports

import (
	"context"
	"errors"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// readTimeout bounds the system commands that list the listeners.
const readTimeout = 10 * time.Second

// errNeedsAdministrator is a process of another user or of an administrator.
var errNeedsAdministrator = errors.New("only an administrator can stop it")

// systemProcesses listen on ports of their own and take Windows down, or the
// session of the user, when they stop.
var systemProcesses = []string{
	"system", "registry", "smss.exe", "csrss.exe", "wininit.exe", "winlogon.exe", "services.exe", "lsass.exe", "svchost.exe",
}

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
	stopElevated func(processID int) error
	ownProcessID int
}

// NewService returns the ports service of this computer.
func NewService() *Service {
	return &Service{read: readListeners, stop: stopProcess, stopElevated: stopProcessAsAdministrator, ownProcessID: os.Getpid()}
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
	err := service.stop(ctx, processID)
	if errors.Is(err, errNeedsAdministrator) {
		return failures.Wrap(failures.KindNeedsAdministrator, "process "+strconv.Itoa(processID)+" runs with more rights than overdrive: only an administrator can stop it", err)
	}
	if err != nil {
		return failures.Wrap(failures.KindInvalidInput, "could not stop process "+strconv.Itoa(processID)+": "+err.Error(), err)
	}
	return nil
}

// StopAsAdministrator ends a process Stop was not allowed to, once the user
// let Windows do it. The process must still listen: its identifier may serve
// another one by now.
func (service *Service) StopAsAdministrator(processID int) error {
	listeners, err := service.Listeners()
	if err != nil {
		return err
	}
	position := slices.IndexFunc(listeners, func(listener Listener) bool { return listener.ProcessID == processID })
	if position < 0 {
		return failures.New(failures.KindNotFound, "process "+strconv.Itoa(processID)+" no longer listens on a port")
	}
	listener := listeners[position]
	if listener.Own {
		return failures.New(failures.KindInvalidInput, "overdrive cannot stop itself")
	}
	if listener.ProcessName == "" || slices.Contains(systemProcesses, strings.ToLower(listener.ProcessName)) {
		return failures.New(failures.KindInvalidInput, "Windows needs this process: stopping it could close your session")
	}
	if err := service.stopElevated(processID); err != nil {
		if failures.Is(err, failures.KindDenied) {
			return err
		}
		return failures.Wrap(failures.KindInvalidInput, "could not stop process "+strconv.Itoa(processID)+": "+err.Error(), err)
	}
	return nil
}
