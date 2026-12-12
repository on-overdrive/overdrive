package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"

	"github.com/overdrive-app/overdrive/src/features/notifications"
	"github.com/overdrive-app/overdrive/src/features/projectruns"
	"github.com/overdrive-app/overdrive/src/features/scripts"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

const handoverFileMode = 0o600

// handover is what an application restarting into an update passes to the
// next one, along with the terminals it leaves running.
type handover struct {
	Hooks   notifications.HookIdentity            `json:"hooks"`
	Tasks   tasks.Handover                        `json:"tasks"`
	Scripts map[string]scripts.RunningScript      `json:"scripts"`
	Runs    map[string]projectruns.RunningProject `json:"runs"`
	Working []notifications.WorkingAgent          `json:"working"`
	// Terminals maps each terminal left running to the agent detected in it.
	Terminals map[string]string `json:"terminals"`
}

// leaveRunning detaches from the terminals and writes the handover. On
// failure the terminals stop with the application, as when it quits.
func (featureServices *services) leaveRunning() {
	// Closed first: later hook reports are kept for the next application.
	hooks := featureServices.hookListener.Identity()
	featureServices.hookListener.Stop()

	kept, err := featureServices.terminalManager.Detach()
	if err != nil {
		slog.Error("restarting with the terminals", "error", err)
		return
	}
	if len(kept) == 0 {
		return
	}
	content, err := json.Marshal(handover{
		Hooks:     hooks,
		Tasks:     featureServices.orchestrator.HandOver(),
		Scripts:   scripts.HandOver(featureServices.Scripts),
		Runs:      projectruns.HandOver(featureServices.ProjectRuns),
		Working:   featureServices.activityDetector.HandOver(),
		Terminals: kept,
	})
	if err == nil {
		err = os.WriteFile(featureServices.paths.HandoverFile(), content, handoverFileMode)
	}
	if err != nil {
		slog.Error("writing the handover", "error", err)
	}
}

// readHandover returns what the previous application left, once.
func (featureServices *services) readHandover() (handover, bool) {
	path := featureServices.paths.HandoverFile()
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return handover{}, false
	}
	// It holds the hook token, and serves one launch only.
	_ = os.Remove(path)
	var left handover
	if err == nil {
		err = json.Unmarshal(content, &left)
	}
	if err != nil {
		slog.Error("reading the handover", "error", err)
		return handover{}, false
	}
	return left, true
}

// takeOver finds the terminals left running and restores what is known of
// them. The returned function starts following them, once the rest of the
// state is recovered.
func (featureServices *services) takeOver(left handover) func() {
	terminals, follow, err := featureServices.terminalManager.Reattach(left.Terminals)
	if err != nil {
		slog.Error("restarting with the terminals", "error", err)
	}
	featureServices.orchestrator.TakeOver(left.Tasks, terminals)
	scripts.TakeOver(featureServices.Scripts, left.Scripts, terminals)
	projectruns.TakeOver(featureServices.ProjectRuns, left.Runs, terminals)
	featureServices.activityDetector.TakeOver(left.Working, terminals)
	return follow
}
