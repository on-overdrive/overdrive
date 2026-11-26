package notifications

import (
	"bytes"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	// burstThreshold is the output size, without a pause, that means the
	// agent works rather than echoes a keystroke.
	burstThreshold = 512
	// quietDelay is how long a working agent stays silent before its turn is
	// considered finished.
	quietDelay       = 5 * time.Second
	detectorInterval = time.Second
)

const (
	escape      = 0x1b
	bell        = 0x07
	stringStart = ']'
)

// activity is what the detector knows about one agent terminal.
type activity struct {
	taskID     string
	terminalID string
	burstSize  int
	lastOutput time.Time
	working    bool
}

// ActivityDetector infers the status of agents without hooks from their
// terminal output: a burst of output means the agent works, silence after
// work means its turn ended, and a bell or a terminal notification sequence
// means it asks for attention.
type ActivityDetector struct {
	sink StatusSink
	now  func() time.Time

	mutex      sync.Mutex
	activities map[string]*activity
	stop       chan struct{}
}

// NewActivityDetector returns a detector reporting to the sink.
func NewActivityDetector(sink StatusSink) *ActivityDetector {
	return &ActivityDetector{sink: sink, now: time.Now, activities: map[string]*activity{}, stop: make(chan struct{})}
}

// SetSink sets the receiver of the statuses, wired after both exist.
func (detector *ActivityDetector) SetSink(sink StatusSink) {
	detector.sink = sink
}

// Start checks for silent agents every second until Stop.
func (detector *ActivityDetector) Start() {
	go func() {
		ticker := time.NewTicker(detectorInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				detector.checkQuietAgents()
			case <-detector.stop:
				return
			}
		}
	}()
}

// Stop ends the periodic check.
func (detector *ActivityDetector) Stop() {
	close(detector.stop)
}

// ObserveOutput receives the output of every terminal.
func (detector *ActivityDetector) ObserveOutput(terminalID string, taskID string, chunk []byte) {
	if !detector.watches(terminalID, taskID) {
		return
	}
	if asksForAttention(chunk) {
		detector.sink.SetAgentStatus(taskID, terminalID, domain.TaskStatusWaitingForInput)
	}

	detector.mutex.Lock()
	state := detector.activityOf(terminalID, taskID)
	now := detector.now()
	if now.Sub(state.lastOutput) > quietDelay {
		state.burstSize = 0
	}
	state.burstSize += len(chunk)
	state.lastOutput = now
	becameWorking := !state.working && state.burstSize >= burstThreshold
	if becameWorking {
		state.working = true
	}
	detector.mutex.Unlock()

	if becameWorking {
		detector.sink.SetAgentStatus(taskID, terminalID, domain.TaskStatusRunning)
	}
}

// ObserveExit forgets the activity of an agent that ended.
func (detector *ActivityDetector) ObserveExit(terminalID string, taskID string, _ int) {
	detector.mutex.Lock()
	defer detector.mutex.Unlock()
	delete(detector.activities, terminalID)
}

func (detector *ActivityDetector) watches(terminalID string, taskID string) bool {
	if taskID == "" || detector.sink == nil {
		return false
	}
	isAgent := domain.IsAgentTerminal(taskID, terminalID) || detector.sink.IsDetectedAgent(terminalID)
	return isAgent && !detector.sink.AgentUsesHooks(taskID, terminalID)
}

func (detector *ActivityDetector) checkQuietAgents() {
	now := detector.now()
	var finished []*activity

	detector.mutex.Lock()
	for _, state := range detector.activities {
		if state.working && now.Sub(state.lastOutput) >= quietDelay {
			state.working = false
			state.burstSize = 0
			finished = append(finished, state)
		}
	}
	detector.mutex.Unlock()

	for _, state := range finished {
		detector.sink.SetAgentStatus(state.taskID, state.terminalID, domain.TaskStatusCompleted)
	}
}

func (detector *ActivityDetector) activityOf(terminalID string, taskID string) *activity {
	state, exists := detector.activities[terminalID]
	if !exists {
		state = &activity{taskID: taskID, terminalID: terminalID}
		detector.activities[terminalID] = state
	}
	return state
}

// asksForAttention reports a bell outside escape sequences, or a desktop
// notification sequence (OSC 9 or OSC 777).
func asksForAttention(chunk []byte) bool {
	if bytes.Contains(chunk, []byte{escape, stringStart, '9', ';'}) || bytes.Contains(chunk, []byte{escape, stringStart, '7', '7', '7', ';'}) {
		return true
	}
	insideOperatingSystemCommand := false
	for index := 0; index < len(chunk); index++ {
		switch {
		case chunk[index] == escape && index+1 < len(chunk) && chunk[index+1] == stringStart:
			insideOperatingSystemCommand = true
			index++
		case chunk[index] == bell && insideOperatingSystemCommand:
			insideOperatingSystemCommand = false
		case chunk[index] == escape && index+1 < len(chunk) && chunk[index+1] == '\\' && insideOperatingSystemCommand:
			insideOperatingSystemCommand = false
			index++
		case chunk[index] == bell:
			return true
		}
	}
	return false
}
