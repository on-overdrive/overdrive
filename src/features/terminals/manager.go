package terminals

import (
	"encoding/base64"
	"encoding/json"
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
	colors    Colors
}

// NewManager returns a manager that runs processes with the spawner and
// publishes terminal output on the bus.
func NewManager(publisher eventbus.Publisher, spawner terminalhost.Spawner) *Manager {
	return &Manager{publisher: publisher, spawner: spawner, terminals: map[string]*pseudoTerminal{}, colors: defaultColors}
}

// SetColors changes the colors the terminals tell the programs asking.
func (manager *Manager) SetColors(colors Colors) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	manager.colors = colors
}

func (manager *Manager) currentColors() Colors {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()
	return manager.colors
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
	pseudo, err := startPseudoTerminal(manager.spawner, options, description, newScrollbackBuffer(scrollbackCapacity), manager.newBatcher(description))
	if err != nil {
		return Description{}, err
	}

	manager.mutex.Lock()
	manager.terminals[description.ID] = pseudo
	manager.mutex.Unlock()

	manager.follow(pseudo)

	return pseudo.snapshotDescription(), nil
}

func (manager *Manager) newBatcher(description Description) *outputBatcher {
	return newOutputBatcher(outputFlushInterval, maximumBatchSize, func(chunk []byte, offset int64) {
		manager.publishOutput(description.ID, description.TaskID, chunk, offset)
	})
}

// follow publishes the output of a terminal and its end.
func (manager *Manager) follow(pseudo *pseudoTerminal) {
	pseudo.colors = manager.currentColors
	go pseudo.pump(func(exitCode int) {
		manager.publishExit(pseudo.description.ID, pseudo.description.TaskID, exitCode)
	})
}

// SurvivesRestart reports whether every running terminal can be left running
// while the application restarts.
func (manager *Manager) SurvivesRestart() bool {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()
	for _, pseudo := range manager.terminals {
		if pseudo.snapshotDescription().Running && !terminalhost.Outlives(pseudo.process) {
			return false
		}
	}
	return true
}

// Detach leaves the terminals that can outlive the application running and
// forgets them, so Shutdown spares them. It returns, for each one kept, the
// agent detected in it, often none. It is called when restarting into an
// update.
func (manager *Manager) Detach() (map[string]string, error) {
	keeper, ok := manager.spawner.(terminalhost.Keeper)
	if !ok {
		return nil, nil
	}
	manager.stopProgramWatch()
	processes, err := keeper.Detach()
	if err != nil {
		return nil, fmt.Errorf("leaving the terminals running: %w", err)
	}
	left := map[terminalhost.Process]bool{}
	for _, process := range processes {
		left[process] = true
	}

	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	kept := map[string]string{}
	for identifier, pseudo := range manager.terminals {
		if left[pseudo.process] {
			kept[identifier] = pseudo.snapshotDescription().DetectedProvider
			delete(manager.terminals, identifier)
		}
	}
	return kept, nil
}

// Reattach finds the terminals the previous application left, with their
// recent output, and returns their identifiers. Nothing is published until
// follow is called, so the caller can first restore what it knows of them.
// detected is what Detach returned.
func (manager *Manager) Reattach(detected map[string]string) (identifiers map[string]bool, follow func(), err error) {
	identifiers, follow = map[string]bool{}, func() {}
	keeper, ok := manager.spawner.(terminalhost.Keeper)
	if !ok {
		return identifiers, follow, nil
	}
	attached, err := keeper.Reattach()
	if err != nil {
		return identifiers, follow, fmt.Errorf("finding the terminals left running: %w", err)
	}

	adopted := make([]*pseudoTerminal, 0, len(attached))
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	for _, found := range attached {
		var description Description
		if json.Unmarshal(found.Label, &description) != nil || description.ID == "" {
			found.Process.Close()
			continue
		}
		scrollback := newScrollbackBuffer(scrollbackCapacity)
		scrollback.Write(found.History)
		pseudo := newPseudoTerminal(description, found.Process, scrollback, manager.newBatcher(description))
		pseudo.detectedProvider = detected[description.ID]
		// The previous application answered what this output asks.
		pseudo.shown = true
		manager.terminals[description.ID] = pseudo
		identifiers[description.ID] = true
		adopted = append(adopted, pseudo)
	}
	return identifiers, func() {
		for _, pseudo := range adopted {
			manager.follow(pseudo)
		}
	}, nil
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
