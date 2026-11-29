package terminalhost

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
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
	privateDirectoryMode   = 0o700
)

// Launcher spawns processes in a host it starts when first needed, from a
// second name of the application's executable so an update never replaces a
// running one. When no host can start, processes are spawned in the application.
type Launcher struct {
	executable string
	directory  string
	// arguments precede the socket path on the command line of the host.
	arguments []string

	mutex sync.Mutex
	host  *client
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
	host, err := launcher.connected()
	if err != nil {
		slog.Error("starting the terminal host", "error", err)
		return Local{}.Spawn(specification)
	}
	return host.Spawn(specification)
}

// connected returns the running host, starting one when there is none.
func (launcher *Launcher) connected() (*client, error) {
	launcher.mutex.Lock()
	defer launcher.mutex.Unlock()
	if launcher.host != nil && launcher.host.alive() {
		return launcher.host, nil
	}
	host, err := launcher.start()
	if err != nil {
		return nil, err
	}
	launcher.host = host
	return host, nil
}

func (launcher *Launcher) start() (*client, error) {
	executable, err := linkExecutable(launcher.executable, launcher.directory)
	if err != nil {
		return nil, fmt.Errorf("linking the application: %w", err)
	}
	// A Unix socket path is limited to about a hundred bytes, which the data
	// directory may exceed; the temporary directory is short and private.
	socketDirectory, err := os.MkdirTemp("", socketDirectoryPattern)
	if err != nil {
		return nil, err
	}
	// The connection outlives the socket file.
	defer os.RemoveAll(socketDirectory)
	socketPath := filepath.Join(socketDirectory, socketName)

	command := exec.Command(executable, append(append([]string{}, launcher.arguments...), socketPath)...)
	detach(command)
	if err := command.Start(); err != nil {
		return nil, err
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
			}
			return host, err
		}
		select {
		case err := <-stopped:
			return nil, fmt.Errorf("the terminal host stopped at once: %v", err)
		case <-deadline:
			_ = command.Process.Kill()
			return nil, fmt.Errorf("the terminal host did not start within %s", startTimeout)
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
	defer source.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, source); err != nil {
		return "", err
	}
	name := hostNamePrefix + hex.EncodeToString(digest.Sum(nil))[:hostNameDigestLength]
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
