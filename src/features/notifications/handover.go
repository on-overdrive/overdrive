package notifications

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// WorkingAgent is an agent without hooks seen working when the application
// restarted.
type WorkingAgent struct {
	TerminalID string `json:"terminalId"`
	TaskID     string `json:"taskId"`
}

// HandOver returns the agents seen working.
func (detector *ActivityDetector) HandOver() []WorkingAgent {
	detector.mutex.Lock()
	defer detector.mutex.Unlock()
	working := []WorkingAgent{}
	for _, state := range detector.activities {
		if state.working {
			working = append(working, WorkingAgent{TerminalID: state.terminalID, TaskID: state.taskID})
		}
	}
	return working
}

// TakeOver keeps watching the agents found again, so one that finished during
// the restart is reported once it stays silent.
func (detector *ActivityDetector) TakeOver(working []WorkingAgent, terminals map[string]bool) {
	detector.mutex.Lock()
	defer detector.mutex.Unlock()
	for _, agent := range working {
		if terminals[agent.TerminalID] {
			state := detector.activityOf(agent.TerminalID, agent.TaskID)
			state.working, state.lastOutput = true, detector.now()
		}
	}
}

// HookIdentity is where agents report and with which token. Agents left
// running keep it in their environment, so the next application takes it.
type HookIdentity struct {
	Address string `json:"address"`
	Token   string `json:"token"`
}

// Identity returns where the listener receives the reports.
func (listener *HookListener) Identity() HookIdentity {
	identity := HookIdentity{Token: listener.token}
	if listener.listener != nil {
		identity.Address = listener.listener.Addr().String()
	}
	return identity
}

// TakeOver uses the identity of the previous application. It comes before
// Start.
func (listener *HookListener) TakeOver(identity HookIdentity) {
	if identity.Token != "" {
		listener.address, listener.token = identity.Address, identity.Token
	}
}

const (
	spoolDirectoryMode = 0o700
	spoolFileMode      = 0o600
	spoolExtension     = ".json"
)

// SetSpoolDirectory sets where agents leave the reports nobody receives,
// while the application restarts.
func (listener *HookListener) SetSpoolDirectory(directory string) {
	listener.spoolDirectory = directory
}

// ReplaySpool receives the reports left while the application restarted, in
// the order they were made.
func (listener *HookListener) ReplaySpool() {
	// The names start with the time of the report, and come sorted.
	entries, err := os.ReadDir(listener.spoolDirectory)
	if err != nil {
		return
	}
	for _, entry := range entries {
		path := filepath.Join(listener.spoolDirectory, entry.Name())
		if filepath.Ext(path) != spoolExtension {
			continue
		}
		content, err := os.ReadFile(path)
		var report HookReport
		if err == nil && json.Unmarshal(content, &report) == nil {
			listener.dispatch(report)
		}
		_ = os.Remove(path)
	}
}

// DiscardSpool drops the reports of agents that no longer run.
func (listener *HookListener) DiscardSpool() {
	if listener.spoolDirectory != "" {
		_ = os.RemoveAll(listener.spoolDirectory)
	}
}

// spool leaves a report for the next application.
func spool(directory string, report []byte) {
	if err := os.MkdirAll(directory, spoolDirectoryMode); err != nil {
		slog.Error("keeping a hook report", "error", err)
		return
	}
	// Written aside then renamed, so a partial report is never read.
	partial, err := os.CreateTemp(directory, strconv.FormatInt(time.Now().UnixNano(), 10)+"-*")
	if err != nil {
		slog.Error("keeping a hook report", "error", err)
		return
	}
	_, err = partial.Write(report)
	if closeError := partial.Close(); err == nil {
		err = closeError
	}
	if err == nil {
		err = os.Chmod(partial.Name(), spoolFileMode)
	}
	if err == nil {
		err = os.Rename(partial.Name(), partial.Name()+spoolExtension)
	}
	if err != nil {
		_ = os.Remove(partial.Name())
		slog.Error("keeping a hook report", "error", err)
	}
}
