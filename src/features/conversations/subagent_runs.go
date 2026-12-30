package conversations

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// silentSubagentDelay is how long a subagent may write nothing before it is
// taken as gone: its agent was closed before it could tell its end. A command
// of Claude Code lasts ten minutes at most.
const silentSubagentDelay = 15 * time.Minute

// Files Claude Code keeps for each subagent, beside the transcript of its
// agent: what it is, and what it did.
const (
	subagentsDirectory          = "subagents"
	subagentDescriptionSuffix   = ".meta.json"
	subagentTranscriptSuffix    = ".jsonl"
	subagentFilePrefix          = "agent-"
	subagentDescriptionsPattern = subagentFilePrefix + "*" + subagentDescriptionSuffix
)

// SubagentRun is what a subagent really runs with, which the call that
// started it does not tell.
type SubagentRun struct {
	// CallID is the call of the agent that started the subagent.
	CallID string `json:"callId"`
	// SubagentID is what the agent calls it, to stop it.
	SubagentID string `json:"subagentId"`
	Model      string `json:"model"`
	// Effort is empty until the first answer, and for the models without any.
	Effort  string `json:"effort"`
	Running bool   `json:"running"`
	// Tokens are those it used so far, its cache included.
	Tokens SubagentTokens `json:"tokens"`
}

// subagentModel is the model and the effort of the answers of a subagent.
type subagentModel struct{ model, effort string }

// SubagentRuns returns the subagents of the agent of a terminal, those in the
// background included. Only Claude Code keeps what tells them.
func (service *Service) SubagentRuns(taskID string, terminalID string) ([]SubagentRun, error) {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return nil, failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return nil, err
	}
	if !found || session.ProviderIdentifier != "claude-code" {
		return []SubagentRun{}, nil
	}
	transcript := service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)
	if transcript == "" {
		return []SubagentRun{}, nil
	}
	directory := filepath.Join(strings.TrimSuffix(transcript, subagentTranscriptSuffix), subagentsDirectory)
	return service.subagentRunsIn(directory, session.StartedAt, time.Now()), nil
}

// subagentRunsIn reads the subagents of a directory. Those that wrote nothing
// since the agent started belong to an earlier run of it.
func (service *Service) subagentRunsIn(directory string, startedAt time.Time, now time.Time) []SubagentRun {
	runs := []SubagentRun{}
	descriptions, _ := filepath.Glob(filepath.Join(directory, subagentDescriptionsPattern))
	for _, path := range descriptions {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var description struct {
			CallID   string `json:"toolUseId"`
			Model    string `json:"model"`
			Finished bool   `json:"finished"`
		}
		// One being written is read again the next time.
		if json.Unmarshal(content, &description) != nil || description.CallID == "" {
			continue
		}
		base := strings.TrimSuffix(path, subagentDescriptionSuffix)
		run := SubagentRun{
			CallID:     description.CallID,
			SubagentID: strings.TrimPrefix(filepath.Base(base), subagentFilePrefix),
			Model:      description.Model,
			Tokens:     service.subagentTokensOf(base + subagentTranscriptSuffix),
		}
		if answered := service.subagentModelOf(base + subagentTranscriptSuffix); answered.model != "" {
			run.Model, run.Effort = answered.model, answered.effort
		}
		if !description.Finished {
			lastSign := lastChange(path, base+subagentTranscriptSuffix)
			run.Running = lastSign.After(startedAt) && now.Sub(lastSign) < silentSubagentDelay
		}
		runs = append(runs, run)
	}
	return runs
}

// subagentModelOf reads the model and the effort of the first answer of a
// subagent, which keeps them, and remembers them.
func (service *Service) subagentModelOf(path string) subagentModel {
	service.mutex.Lock()
	known, found := service.subagentModels[path]
	service.mutex.Unlock()
	if found {
		return known
	}
	file, err := os.Open(path)
	if err != nil {
		return subagentModel{}
	}
	defer func() { _ = file.Close() }()
	answered := readSubagentModel(file)
	if answered.model != "" {
		service.mutex.Lock()
		service.subagentModels[path] = answered
		service.mutex.Unlock()
	}
	return answered
}

func readSubagentModel(reader io.Reader) subagentModel {
	lines := bufio.NewReader(reader)
	for {
		raw, err := lines.ReadBytes('\n')
		var line struct {
			Type    string `json:"type"`
			Effort  string `json:"effort"`
			Message struct {
				Model string `json:"model"`
			} `json:"message"`
		}
		// The errors Claude Code writes itself name no real model.
		if json.Unmarshal(raw, &line) == nil && line.Type == "assistant" && line.Message.Model != "" && line.Message.Model != "<synthetic>" {
			return subagentModel{model: line.Message.Model, effort: line.Effort}
		}
		if err != nil {
			return subagentModel{}
		}
	}
}

func lastChange(paths ...string) time.Time {
	var latest time.Time
	for _, path := range paths {
		if information, err := os.Stat(path); err == nil && information.ModTime().After(latest) {
			latest = information.ModTime()
		}
	}
	return latest
}
