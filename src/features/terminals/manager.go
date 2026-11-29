package terminals

import (
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

const (
	outputFlushInterval = 16 * time.Millisecond
	maximumBatchSize    = 256 * 1024
	scrollbackCapacity  = 1024 * 1024
	defaultColumns      = 120
	defaultRows         = 32
)

// Manager owns the running terminals. Other features start agents through
// it; the frontend reaches it through Service.
type Manager struct {
	publisher eventbus.Publisher
	spawner   terminalhost.Spawner

	mutex     sync.RWMutex
	terminals map[string]*pseudoTerminal
	observers []OutputObserver
	stopWatch chan struct{}
}

// NewManager returns a manager that runs processes with the spawner and
// publishes terminal output on the bus.
func NewManager(publisher eventbus.Publisher, spawner terminalhost.Spawner) *Manager {
	return &Manager{publisher: publisher, spawner: spawner, terminals: map[string]*pseudoTerminal{}}
}

// AddObserver registers an observer of every terminal's output.
func (manager *Manager) AddObserver(observer OutputObserver) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	manager.observers = append(manager.observers, observer)
}

// Start runs a process in a new terminal.
func (manager *Manager) Start(options StartOptions) (Description, error) {
	if options.TerminalID == "" {
		options.TerminalID = domain.NewIdentifier()
	}
	if options.Columns <= 0 {
		options.Columns = defaultColumns
	}
	if options.Rows <= 0 {
		options.Rows = defaultRows
	}
	if options.Role == "" {
		options.Role = domain.TerminalRoleShell
	}

	manager.mutex.RLock()
	_, exists := manager.terminals[options.TerminalID]
	manager.mutex.RUnlock()
	if exists {
		return Description{}, failures.New(failures.KindConflict, "a terminal with this identifier is already running")
	}

	description := Description{
		ID:               options.TerminalID,
		TaskID:           options.TaskID,
		Role:             options.Role,
		Title:            options.Title,
		WorkingDirectory: options.WorkingDirectory,
	}
	terminalID := options.TerminalID
	taskID := options.TaskID
	batcher := newOutputBatcher(outputFlushInterval, maximumBatchSize, func(chunk []byte, offset int64) {
		manager.publishOutput(terminalID, taskID, chunk, offset)
	})

	pseudo, err := startPseudoTerminal(manager.spawner, options, description, newScrollbackBuffer(scrollbackCapacity), batcher)
	if err != nil {
		return Description{}, err
	}

	manager.mutex.Lock()
	manager.terminals[terminalID] = pseudo
	manager.mutex.Unlock()

	go pseudo.pump(func(exitCode int) {
		manager.publishExit(terminalID, taskID, exitCode)
	})

	return pseudo.snapshotDescription(), nil
}

// Write sends keyboard input to a terminal.
func (manager *Manager) Write(terminalID string, data string) error {
	pseudo, err := manager.find(terminalID)
	if err != nil {
		return err
	}
	return pseudo.write([]byte(data))
}

// Resize changes the size of a terminal in characters.
func (manager *Manager) Resize(terminalID string, columns int, rows int) error {
	if columns <= 0 || rows <= 0 {
		return failures.New(failures.KindInvalidInput, "terminal size must be positive")
	}
	pseudo, err := manager.find(terminalID)
	if err != nil {
		return err
	}
	return pseudo.resize(columns, rows)
}

// Snapshot returns the recent output of a terminal.
func (manager *Manager) Snapshot(terminalID string) (Snapshot, error) {
	pseudo, err := manager.find(terminalID)
	if err != nil {
		return Snapshot{}, err
	}
	data, endOffset := pseudo.scrollback.Snapshot()
	return Snapshot{Data: base64.StdEncoding.EncodeToString(data), EndOffset: endOffset}, nil
}

// show is the snapshot a view draws, which notes that the terminal was shown.
func (manager *Manager) show(terminalID string) (Snapshot, error) {
	snapshot, err := manager.Snapshot(terminalID)
	if err != nil {
		return Snapshot{}, err
	}
	pseudo, err := manager.find(terminalID)
	if err != nil {
		return Snapshot{}, err
	}
	snapshot.AlreadyShown = pseudo.markShown()
	return snapshot, nil
}

// Describe returns the state of a terminal.
func (manager *Manager) Describe(terminalID string) (Description, error) {
	pseudo, err := manager.find(terminalID)
	if err != nil {
		return Description{}, err
	}
	return pseudo.snapshotDescription(), nil
}

// List returns the terminals of a task, or every terminal when taskID is
// empty.
func (manager *Manager) List(taskID string) []Description {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()
	descriptions := []Description{}
	for _, pseudo := range manager.terminals {
		description := pseudo.snapshotDescription()
		if taskID == "" || description.TaskID == taskID {
			descriptions = append(descriptions, description)
		}
	}
	return descriptions
}

// Exited returns a channel closed when the process of the terminal ends.
func (manager *Manager) Exited(terminalID string) (<-chan struct{}, error) {
	pseudo, err := manager.find(terminalID)
	if err != nil {
		return nil, err
	}
	return pseudo.exited, nil
}

// Close stops a terminal and forgets it.
func (manager *Manager) Close(terminalID string) error {
	manager.mutex.Lock()
	pseudo, exists := manager.terminals[terminalID]
	delete(manager.terminals, terminalID)
	manager.mutex.Unlock()
	if !exists {
		return nil
	}
	pseudo.close()
	return nil
}

// CloseTask stops every terminal of a task.
func (manager *Manager) CloseTask(taskID string) {
	for _, description := range manager.List(taskID) {
		_ = manager.Close(description.ID)
	}
}

// Shutdown stops every terminal, when the application quits.
func (manager *Manager) Shutdown() {
	manager.stopProgramWatch()
	for _, description := range manager.List("") {
		_ = manager.Close(description.ID)
	}
}

func (manager *Manager) find(terminalID string) (*pseudoTerminal, error) {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()
	pseudo, exists := manager.terminals[terminalID]
	if !exists {
		return nil, failures.New(failures.KindNotFound, fmt.Sprintf("terminal %s does not exist", terminalID))
	}
	return pseudo, nil
}

func (manager *Manager) publishOutput(terminalID string, taskID string, chunk []byte, offset int64) {
	manager.publisher.Publish(domain.EventTerminalOutput, domain.TerminalOutputEvent{
		TerminalID: terminalID,
		Data:       base64.StdEncoding.EncodeToString(chunk),
		Offset:     offset,
	})
	for _, observer := range manager.currentObservers() {
		observer.ObserveOutput(terminalID, taskID, chunk)
	}
}

func (manager *Manager) publishExit(terminalID string, taskID string, exitCode int) {
	manager.publisher.Publish(domain.EventTerminalExited, domain.TerminalExitedEvent{
		TerminalID: terminalID,
		ExitCode:   exitCode,
	})
	for _, observer := range manager.currentObservers() {
		observer.ObserveExit(terminalID, taskID, exitCode)
	}
}

func (manager *Manager) currentObservers() []OutputObserver {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()
	return append([]OutputObserver{}, manager.observers...)
}
