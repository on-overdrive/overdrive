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
	host, socket, err := launcher.start()
	if err != nil {
		return nil, err
	}
	launcher.host, launcher.socket = host, socket
	return host, nil
}

// detachment is the content of the detached file.
type detachment struct {
	Socket string `json:"socket"`
}

// Detach implements Keeper. Processes spawned in the application are not
// kept: they stop with it.
func (launcher *Launcher) Detach() ([]Process, error) {
	launcher.mutex.Lock()
	defer launcher.mutex.Unlock()
	// A host with nothing to keep stops with the application.
	if launcher.host == nil || !launcher.host.alive() || !launcher.host.running() {
		return nil, nil
	}
	content, err := json.Marshal(detachment{Socket: launcher.socket})
	if err != nil {
		return nil, err
	}
	// Written first: a host must not be left where nobody finds it.
	if err := os.WriteFile(filepath.Join(launcher.directory, detachedFileName), content, privateFileMode); err != nil {
		return nil, err
	}
	return launcher.host.detach()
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
	connection, err := net.Dial("unix", left.Socket)
	if err != nil {
		return nil, fmt.Errorf("reaching the host left running: %w", err)
	}
	host, err := connect(connection)
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	launcher.host, launcher.socket = host, left.Socket
	return host.attached, nil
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
