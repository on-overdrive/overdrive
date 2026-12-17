package terminalhost

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	startTimeout = 5 * time.Second
	dialInterval = 10 * time.Millisecond

	hostNamePrefix         = "terminal-host-"
	hostNameDigestLength   = 12
	socketName             = "host.sock"
	socketDirectoryPattern = "overdrive-host-*"
	// detachedFileName records where the host left running listens.
	detachedFileName     = "detached.json"
	privateDirectoryMode = 0o700
	privateFileMode      = 0o600
)

// Launcher spawns processes in a host it starts when first needed, from a
// second name of the application's executable so an update never replaces a
// running one. When no host can start, processes are spawned in the application.
type Launcher struct {
	executable string
	directory  string
	// arguments precede the socket path on the command line of the host.
	arguments []string

	mutex  sync.Mutex
	host   *client
	socket string
	// earlier are the hosts another one replaced, kept for their processes.
	earlier []replacedHost
}

// replacedHost is a host that starts no more processes.
type replacedHost struct {
	host   *client
	socket string
}

// NewSpawner returns how the application runs its terminals: in a host
// started from executable through a link in directory, or in itself where the
// host is not supported.
func NewSpawner(executable string, directory string, arguments ...string) Spawner {
	if !supported || executable == "" {
		return Local{}
	}
	return &Launcher{executable: executable, directory: directory, arguments: arguments}
}

// Spawn implements Spawner.
func (launcher *Launcher) Spawn(specification Specification) (Process, error) {
	host, err := launcher.connected(specification.Confinement != nil)
	if err != nil {
		slog.Error("starting the terminal host", "error", err)
		if specification.Confinement != nil {
			if err := specification.Confinement.Open(); err != nil {
				return nil, fmt.Errorf("preparing the sandbox: %w", err)
			}
		}
		return Local{}.Spawn(specification)
	}
	return host.Spawn(specification)
}

// connected returns the running host, starting one when there is none. A host
// left running by an earlier version may not confine: when that is needed,
// another one replaces it, and it keeps the processes it has.
func (launcher *Launcher) connected(confining bool) (*client, error) {
	launcher.mutex.Lock()
	defer launcher.mutex.Unlock()
	running := launcher.host != nil && launcher.host.alive()
	if running && (launcher.host.confines || !confining) {
		return launcher.host, nil
	}
	host, socket, err := launcher.start()
	if err != nil {
		return nil, err
	}
	if running {
		launcher.earlier = append(launcher.earlier, replacedHost{launcher.host, launcher.socket})
	}
	launcher.host, launcher.socket = host, socket
	return host, nil
}

// detachment is the content of the detached file.
type detachment struct {
	// Socket is the latest host, the only one earlier versions read.
	Socket string `json:"socket"`
	// Earlier are the hosts it replaced, the oldest first.
	Earlier []string `json:"earlier,omitempty"`
}

// Detach implements Keeper. Processes spawned in the application are not
// kept: they stop with it.
func (launcher *Launcher) Detach() ([]Process, error) {
	launcher.mutex.Lock()
	defer launcher.mutex.Unlock()
	// A host with nothing to keep stops with the application.
	hosts := slices.DeleteFunc(append(slices.Clone(launcher.earlier), replacedHost{launcher.host, launcher.socket}),
		func(left replacedHost) bool {
			return left.host == nil || !left.host.alive() || !left.host.running()
		})
	if len(hosts) == 0 {
		return nil, nil
	}
	left := detachment{Socket: hosts[len(hosts)-1].socket}
	for _, earlier := range hosts[:len(hosts)-1] {
		left.Earlier = append(left.Earlier, earlier.socket)
	}
	content, err := json.Marshal(left)
	if err != nil {
		return nil, err
	}
	// Written first: a host must not be left where nobody finds it.
	if err := os.WriteFile(filepath.Join(launcher.directory, detachedFileName), content, privateFileMode); err != nil {
		return nil, err
	}
	kept := []Process{}
	var failed error
	for _, left := range hosts {
		processes, err := left.host.detach()
		if err != nil {
			slog.Error("leaving a terminal host", "error", err)
			failed = errors.Join(failed, err)
		}
		kept = append(kept, processes...)
	}
	if len(kept) == 0 {
		return nil, failed
	}
	return kept, nil
}

// Reattach implements Keeper; without a host left running it returns none.
func (launcher *Launcher) Reattach() ([]Attached, error) {
	launcher.mutex.Lock()
	defer launcher.mutex.Unlock()
	path := filepath.Join(launcher.directory, detachedFileName)
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := os.Remove(path); err != nil {
		return nil, err
	}
	var left detachment
	if err := json.Unmarshal(content, &left); err != nil {
		return nil, err
	}
	var attached []Attached
	var failed error
	for _, socket := range append(left.Earlier, left.Socket) {
		host, err := reach(socket)
		if err != nil {
			slog.Error("reaching a terminal host", "error", err)
			failed = errors.Join(failed, err)
			continue
		}
		if launcher.host != nil {
			launcher.earlier = append(launcher.earlier, replacedHost{launcher.host, launcher.socket})
		}
		launcher.host, launcher.socket = host, socket
		attached = append(attached, host.attached...)
	}
	if launcher.host == nil {
		return nil, failed
	}
	return attached, nil
}

// reach connects to a host left running.
func reach(socket string) (*client, error) {
	connection, err := net.Dial("unix", socket)
	if err != nil {
		return nil, fmt.Errorf("reaching the host left running: %w", err)
	}
	host, err := connect(connection)
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	return host, nil
}

func (launcher *Launcher) start() (*client, string, error) {
	executable, err := linkExecutable(launcher.executable, launcher.directory)
	if err != nil {
		return nil, "", fmt.Errorf("linking the application: %w", err)
	}
	// A Unix socket path is limited to about a hundred bytes, which the data
	// directory may exceed; the temporary directory is short and private.
	socketDirectory, err := os.MkdirTemp("", socketDirectoryPattern)
	if err != nil {
		return nil, "", err
	}
	socketPath := filepath.Join(socketDirectory, socketName)

	command := exec.Command(executable, append(append([]string{}, launcher.arguments...), socketPath)...)
	detach(command)
	if err := command.Start(); err != nil {
		_ = os.RemoveAll(socketDirectory)
		return nil, "", err
	}
	stopped := make(chan error, 1)
	go func() { stopped <- command.Wait() }()

	deadline := time.After(startTimeout)
	for {
		if connection, err := net.Dial("unix", socketPath); err == nil {
			host, err := connect(connection)
			if err != nil {
				_ = connection.Close()
				_ = command.Process.Kill()
				_ = os.RemoveAll(socketDirectory)
			}
			return host, socketPath, err
		}
		select {
		case err := <-stopped:
			_ = os.RemoveAll(socketDirectory)
			return nil, "", fmt.Errorf("the terminal host stopped at once: %v", err)
		case <-deadline:
			_ = command.Process.Kill()
			_ = os.RemoveAll(socketDirectory)
			return nil, "", fmt.Errorf("the terminal host did not start within %s", startTimeout)
		case <-time.After(dialInterval):
		}
	}
}

// linkExecutable gives the executable a second name in directory, made from
// its content, and removes the names of other versions. An update replaces
// the application without touching that file. It is a hard link because macOS
// checks a copy on its first run, which takes several seconds; across volumes
// no link is possible and the terminals stay in the application.
func linkExecutable(executable string, directory string) (string, error) {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", err
	}
	source, err := os.Open(resolved)
	if err != nil {
		return "", err
	}
	defer func() { _ = source.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, source); err != nil {
		return "", err
	}
	// Windows runs only a name that keeps the extension.
	name := hostNamePrefix + hex.EncodeToString(digest.Sum(nil))[:hostNameDigestLength] + filepath.Ext(resolved)
	target := filepath.Join(directory, name)

	if err := os.MkdirAll(directory, privateDirectoryMode); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), hostNamePrefix) {
			// A running host survives the removal of its name.
			_ = os.Remove(filepath.Join(directory, entry.Name()))
		}
	}
	// Another application starting at the same time may have linked it.
	if err := os.Link(resolved, target); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	return target, nil
}
