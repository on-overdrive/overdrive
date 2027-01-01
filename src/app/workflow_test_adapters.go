package app

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/codereview"
	"github.com/overdrive-app/overdrive/src/features/diffs"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/workflows"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

// testWritingTimeout leaves the agent time to read the files of a large change.
const testWritingTimeout = 10 * time.Minute

// usualRemotePrefix starts the name of a branch as its remote has it.
const usualRemotePrefix = "origin/"

// workflowTesters has an agent that did not do the work write what the user
// tests: on its own, reading the worktree without changing it.
type workflowTesters struct {
	agents   assistantAgents
	tasks    *tasks.Repository
	sessions *sessions.Repository
	prompts  interface {
		FirstPrompt(providerIdentifier string, providerSessionIdentifier string) string
	}
	gate interface {
		Paused(providerIdentifier string) (string, bool)
	}
	bases workflowChecks
}

func (adapter workflowTesters) Change(ctx context.Context, taskID string, since string) (workflows.TestedChange, error) {
	task, err := adapter.tasks.Find(taskID)
	if err != nil {
		return workflows.TestedChange{}, err
	}
	changes, err := adapter.changesOf(ctx, task)
	if err != nil {
		return workflows.TestedChange{}, err
	}
	if len(changes) == 0 {
		return workflows.TestedChange{}, failures.New(failures.KindInvalidInput, "the branch of this task has no change to test yet")
	}
	encoded, err := json.Marshal(changes)
	if err != nil {
		return workflows.TestedChange{}, fmt.Errorf("reading the changes to test: %w", err)
	}
	commit, err := gitcommand.NewRunner(task.WorktreePath).Run(ctx, "rev-parse", "HEAD")
	if err != nil {
		return workflows.TestedChange{}, fmt.Errorf("reading the commit to test: %w", err)
	}
	fingerprint := sha256.Sum256(encoded)
	change := workflows.TestedChange{
		Title: task.Title, Request: adapter.requestOf(taskID), Diff: codereview.WriteDiff(changes),
		Commit: strings.TrimSpace(commit), Fingerprint: hex.EncodeToString(fingerprint[:]),
	}
	if since != "" {
		// A commit that is gone, after a rebase, tells nothing: every case is then
		// to check again.
		if changes, err := diffs.AgainstBase(ctx, task.WorktreePath, since); err == nil {
			change.Since = codereview.WriteDiff(changes)
		}
	}
	return change, nil
}

// changesOf compares the worktree with the surest base there is.
func (adapter workflowTesters) changesOf(ctx context.Context, task domain.Task) ([]domain.FileChange, error) {
	bases, err := adapter.bases.basesOf(task, false)
	if err != nil {
		return nil, err
	}
	problem := errors.New("no base to compare the branch with")
	for _, branch := range bases.Branches {
		if branch == "" || branch == task.Branch {
			continue
		}
		for _, base := range []string{usualRemotePrefix + branch, branch} {
			changes, err := diffs.AgainstBase(ctx, task.WorktreePath, base)
			if err == nil {
				return changes, nil
			}
			problem = err
		}
	}
	return nil, problem
}

// requestOf is the first thing the user asked in the task; empty for an agent
// whose conversations cannot be read.
func (adapter workflowTesters) requestOf(taskID string) string {
	listed, err := adapter.sessions.List(taskID)
	if err != nil {
		return ""
	}
	for index := len(listed) - 1; index >= 0; index-- {
		session := listed[index]
		if session.TerminalID != domain.AgentTerminalID(taskID) || session.ProviderSessionIdentifier == "" {
			continue
		}
		if request := adapter.prompts.FirstPrompt(session.ProviderIdentifier, session.ProviderSessionIdentifier); request != "" {
			return request
		}
	}
	return ""
}

func (adapter workflowTesters) Write(ctx context.Context, question workflows.TestQuestion) (workflows.WrittenTests, error) {
	task, err := adapter.tasks.Find(question.TaskID)
	if err != nil {
		return workflows.WrittenTests{}, err
	}
	// The default agent, or that of the task when it cannot answer alone.
	writer := cmp.Or(adapter.agents.options.DefaultAgent(), task.ProviderIdentifier)
	command, err := adapter.agents.Command(writer)
	if err != nil && writer != task.ProviderIdentifier {
		writer = task.ProviderIdentifier
		command, err = adapter.agents.Command(writer)
	}
	if err != nil {
		return workflows.WrittenTests{}, err
	}
	if reason, paused := adapter.gate.Paused(writer); paused && !question.Asked {
		return workflows.WrittenTests{}, workflows.PausedError{Reason: "automatic work is paused: " + reason}
	}
	command.Arguments = append(command.Arguments, readingArguments(writer, question.Screenshots)...)
	reply, err := oneshot.Run(ctx, command, task.WorktreePath, question.Text, testWritingTimeout)
	return workflows.WrittenTests{Writer: writer, Reply: reply}, err
}

// readingArguments lets an agent open the files of a folder out of the
// worktree. Claude Code alone asks for it, and nobody answers it here.
func readingArguments(writer string, directory string) []string {
	if writer != claudecode.Identifier {
		return nil
	}
	if _, err := os.Stat(directory); err != nil {
		return nil
	}
	return []string{"--add-dir", directory}
}
