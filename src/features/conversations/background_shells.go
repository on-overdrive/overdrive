package conversations

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// backgroundShellInterval is how often the transcripts of the running agents
// are read for the commands they run in the background.
const backgroundShellInterval = 3 * time.Second

var (
	// claudeBackgroundID reads the identifier Claude Code gives a command it
	// runs in the background, in the result of the call: "running in
	// background with ID: b1" when started there, "moved to the background
	// (ID: b1)" when a message arrived while it ran in the foreground, and
	// "backgrounded by user with ID: b1" when the user moved it.
	claudeBackgroundID = regexp.MustCompile(`background(?:ed by user)? (?:with ID: |\(ID: )([A-Za-z0-9_-]+)`)
	// claudeBackgroundOutput reads the file that takes what the command prints.
	claudeBackgroundOutput = regexp.MustCompile(`Output is being written to: ([^\r\n]+?\.output)\b`)
	// claudeNotifiedTask reads the task and the status of a notification
	// Claude Code gets when a background task ends.
	claudeNotifiedTask   = regexp.MustCompile(`<task-id>([A-Za-z0-9_-]+)</task-id>`)
	claudeNotifiedStatus = regexp.MustCompile(`<status>([a-z_]+)</status>`)
)

// claudeStopTools end a background command of Claude Code, by its identifier.
var claudeStopTools = []string{"TaskStop", "KillShell", "KillBash"}

// shellTracking follows the background commands of one agent through its
// transcript, reading only what was added since the last look.
// BackgroundShells reads the published copies.
type shellTracking struct {
	// mutex guards what follows the transcript: the watcher reads it while
	// the user inspects or stops a command.
	mutex     sync.Mutex
	taskID    string
	sessionID string
	path      string
	offset    int64
	// since leaves out the commands of an earlier run of the agent, whose
	// transcript a resumed session may continue: they ended with it.
	since time.Time
	// starting holds the background calls without a result yet, by call.
	starting map[string]trackedShell
	shells   []trackedShell
}

// trackedShell is a background command with what inspecting it shows.
type trackedShell struct {
	domain.BackgroundShell
	// script is the whole command, as the shell runs it.
	script     string
	outputPath string
	startedAt  string
}

func newShellTracking(taskID string, session domain.AgentSession, path string) *shellTracking {
	return &shellTracking{taskID: taskID, sessionID: session.ID, path: path, since: session.StartedAt, starting: map[string]trackedShell{}}
}

// readAdded reads the complete lines added to the transcript since the last
// look; a transcript that shrank is read again from its start.
func (tracking *shellTracking) readAdded() error {
	file, err := os.Open(tracking.path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	information, err := file.Stat()
	if err != nil {
		return err
	}
	if information.Size() < tracking.offset {
		tracking.offset = 0
		tracking.starting = map[string]trackedShell{}
		tracking.shells = nil
	}
	if information.Size() == tracking.offset {
		return nil
	}
	if _, err := file.Seek(tracking.offset, io.SeekStart); err != nil {
		return err
	}
	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			// A line without its end is still being written.
			return nil
		}
		if err != nil {
			return err
		}
		tracking.offset += int64(len(line))
		tracking.observe(line)
	}
}

// observe follows one line of a Claude Code transcript.
func (tracking *shellTracking) observe(raw []byte) {
	if notified := claudeNotifiedTask.FindSubmatch(raw); notified != nil {
		status := claudeNotifiedStatus.FindSubmatch(raw)
		if status == nil || string(status[1]) != "running" {
			tracking.end(string(notified[1]))
		}
	}
	var line claudeLine
	if json.Unmarshal(raw, &line) != nil || line.IsSidechain || line.Message == nil {
		return
	}
	for _, block := range claudeBlocks(line.Message.Content) {
		switch block.Type {
		case "tool_use":
			tracking.observeCall(block, line.Timestamp)
		case "tool_result":
			shell, found := tracking.starting[block.ToolUseID]
			if !found {
				continue
			}
			delete(tracking.starting, block.ToolUseID)
			result := claudeResultText(block.Content)
			if match := claudeBackgroundID.FindStringSubmatch(result); match != nil && !block.IsError {
				shell.ID = match[1]
				if output := claudeBackgroundOutput.FindStringSubmatch(result); output != nil {
					shell.outputPath = output[1]
				}
				tracking.shells = append(tracking.shells, shell)
			}
		}
	}
}

func (tracking *shellTracking) observeCall(block claudeBlock, timestamp string) {
	var input struct {
		Command     string `json:"command"`
		Description string `json:"description"`
		TaskID      string `json:"task_id"`
		ShellID     string `json:"shell_id"`
	}
	_ = json.Unmarshal(block.Input, &input)
	switch {
	// A command started in the foreground may be moved to the background
	// later, so every call is followed until its result tells.
	case block.Name == "Bash":
		if at, err := time.Parse(time.RFC3339Nano, timestamp); err == nil && at.Before(tracking.since) {
			return
		}
		command := strings.TrimSpace(input.Description)
		if command == "" {
			command = firstLine(input.Command)
		}
		tracking.starting[block.ID] = trackedShell{
			BackgroundShell: domain.BackgroundShell{Command: command},
			script:          strings.TrimSpace(input.Command),
			startedAt:       timestamp,
		}
	case slices.Contains(claudeStopTools, block.Name):
		tracking.end(input.TaskID)
		tracking.end(input.ShellID)
	}
}

func (tracking *shellTracking) end(shellID string) {
	if shellID == "" {
		return
	}
	tracking.shells = slices.DeleteFunc(tracking.shells, func(shell trackedShell) bool {
		return shell.ID == shellID
	})
}

// running returns the commands as the interface lists them.
func (tracking *shellTracking) running() []domain.BackgroundShell {
	shells := make([]domain.BackgroundShell, 0, len(tracking.shells))
	for _, shell := range tracking.shells {
		shells = append(shells, shell.BackgroundShell)
	}
	return shells
}

// BackgroundShells returns the commands the running agents run in the
// background, leaving out the agents without any.
func (service *Service) BackgroundShells() []domain.BackgroundShellsChangedEvent {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	events := []domain.BackgroundShellsChangedEvent{}
	for _, event := range service.shellSnapshots {
		events = append(events, event)
	}
	return events
}

// WatchBackgroundShells follows the background commands of the running
// agents until the context ends, and publishes those of an agent when they
// change.
func WatchBackgroundShells(ctx context.Context, service *Service, agents RunningAgentSource) {
	ticker := time.NewTicker(backgroundShellInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.refreshBackgroundShells(agents)
		}
	}
}

func (service *Service) refreshBackgroundShells(agents RunningAgentSource) {
	running := agents.RunningAgents()
	for terminalID, taskID := range running {
		service.refreshAgentShells(taskID, terminalID)
	}
	// The commands of an agent that stopped ended with it.
	service.mutex.Lock()
	var stopped []*shellTracking
	var stoppedTerminals []string
	for terminalID, tracking := range service.shells {
		if _, found := running[terminalID]; !found {
			stopped = append(stopped, tracking)
			stoppedTerminals = append(stoppedTerminals, terminalID)
			delete(service.shells, terminalID)
		}
	}
	service.mutex.Unlock()
	for index, tracking := range stopped {
		tracking.mutex.Lock()
		count := len(tracking.shells)
		tracking.mutex.Unlock()
		if count > 0 {
			service.publishShells(tracking.taskID, stoppedTerminals[index], nil)
		}
	}
}

func (service *Service) refreshAgentShells(taskID string, terminalID string) {
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil || !found || session.ProviderIdentifier != "claude-code" {
		return
	}
	path := service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)
	if path == "" {
		return
	}
	service.mutex.Lock()
	tracking := service.shells[terminalID]
	service.mutex.Unlock()
	var before []domain.BackgroundShell
	if tracking != nil {
		tracking.mutex.Lock()
		before = tracking.running()
		tracking.mutex.Unlock()
	}
	if tracking == nil || tracking.sessionID != session.ID || tracking.path != path {
		tracking = newShellTracking(taskID, session, path)
	}
	tracking.mutex.Lock()
	defer tracking.mutex.Unlock()
	if tracking.readAdded() != nil {
		return
	}
	service.mutex.Lock()
	service.shells[terminalID] = tracking
	service.mutex.Unlock()
	if after := tracking.running(); !slices.Equal(before, after) {
		service.publishShells(taskID, terminalID, after)
	}
}

// publishShells records the commands of an agent, for BackgroundShells,
// and tells the interface.
func (service *Service) publishShells(taskID string, terminalID string, shells []domain.BackgroundShell) {
	if shells == nil {
		shells = []domain.BackgroundShell{}
	}
	event := domain.BackgroundShellsChangedEvent{TaskID: taskID, TerminalID: terminalID, Shells: shells}
	service.mutex.Lock()
	if len(shells) > 0 {
		service.shellSnapshots[terminalID] = event
	} else {
		delete(service.shellSnapshots, terminalID)
	}
	service.mutex.Unlock()
	if service.publisher != nil {
		service.publisher.Publish(domain.EventBackgroundShellsChanged, event)
	}
}
