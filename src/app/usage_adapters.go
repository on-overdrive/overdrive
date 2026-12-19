package app

import (
	"fmt"
	"math"
	"path/filepath"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/agents/codex"
	"github.com/overdrive-app/overdrive/src/features/agents/opencode"
	"github.com/overdrive-app/overdrive/src/features/agents/pi"
	"github.com/overdrive-app/overdrive/src/features/bots"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/reviews"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/features/usage"
)

// claudeSessions lists the Claude Code sessions whose prompt cache the usage
// reads.
type claudeSessions struct {
	repository *sessions.Repository
}

func (adapter claudeSessions) ClaudeSessionsSince(since time.Time) []domain.AgentSession {
	list, err := adapter.repository.WithProviderSessionSince(claudecode.Identifier, since)
	if err != nil {
		return nil
	}
	return list
}

// taskTitles names the tasks of the conversations the usage alerts point at.
type taskTitles struct {
	repository *tasks.Repository
	projects   *projects.Repository
}

func (adapter taskTitles) TaskTitle(taskID string) string {
	task, err := adapter.repository.Find(taskID)
	if err != nil {
		return ""
	}
	return task.Title
}

func (adapter taskTitles) TaskProject(taskID string) string {
	task, err := adapter.repository.Find(taskID)
	if err != nil {
		return ""
	}
	project, err := adapter.projects.Find(task.ProjectID)
	if err != nil {
		return ""
	}
	return project.Name
}

// agentConversations reads the conversations of the agents from where each
// keeps them, for the token savings of the tasks.
type agentConversations struct {
	launcher         agentLauncher
	claudeProjects   string
	openCodeDatabase string
	// usage estimates the share of the plan limits of Claude a resume uses.
	usage *usage.Tracker
}

func (adapter agentConversations) Conversation(providerIdentifier string, sessionIdentifier string) (tasks.ConversationState, bool) {
	var conversation usage.Conversation
	var found bool
	switch providerIdentifier {
	case claudecode.Identifier:
		// The folder of the Claude account that ran the session holds it.
		projects := adapter.claudeProjects
		if transcript := adapter.launcher.Transcript(providerIdentifier, sessionIdentifier); transcript != "" {
			projects = filepath.Dir(filepath.Dir(transcript))
		}
		conversation, found = usage.ReadConversation(projects, sessionIdentifier)
	case codex.Identifier:
		conversation, found = usage.ReadCodexConversation(adapter.launcher.Transcript(providerIdentifier, sessionIdentifier))
	case pi.Identifier:
		conversation, found = usage.ReadPiConversation(adapter.launcher.Transcript(providerIdentifier, sessionIdentifier))
	case opencode.Identifier:
		conversation, found = usage.ReadOpenCodeConversation(adapter.openCodeDatabase, sessionIdentifier)
	}
	state := tasks.ConversationState{
		CacheExpiresAt: conversation.CacheExpiresAt,
		ContextTokens:  conversation.ContextTokens,
		ContextWindow:  conversation.ContextWindow,
	}
	// Only the limits of Claude are known, so only Claude Code tells its share.
	if found && providerIdentifier == claudecode.Identifier && adapter.usage != nil && conversation.ContextTokens > 0 {
		cacheWarm := conversation.CacheExpiresAt.After(time.Now())
		state.PlanShare = adapter.usage.ResumeShare(conversation.Model, conversation.ContextTokens, cacheWarm, conversation.LongCache)
	}
	return state, found
}

func (adapter agentConversations) Digest(providerIdentifier string, sessionIdentifier string) (string, bool) {
	if providerIdentifier == opencode.Identifier {
		texts, found := usage.OpenCodeDigestTexts(adapter.openCodeDatabase, sessionIdentifier)
		if !found {
			return "", false
		}
		messages := make([]conversations.Message, 0, len(texts))
		for _, text := range texts {
			role := conversations.RoleAssistant
			if text[0] == "user" {
				role = conversations.RoleUser
			}
			messages = append(messages, conversations.Message{Role: role, Parts: []conversations.Part{{Kind: conversations.PartText, Text: text[1]}}})
		}
		return conversations.DigestOf(messages)
	}
	return conversations.Digest(providerIdentifier, adapter.launcher.Transcript(providerIdentifier, sessionIdentifier))
}

// automaticWorkGate holds back the work agents start without the user while
// a usage limit of the account is nearly used up, as the token savings say.
// Only the limits of Claude are known, so only Claude Code waits.
type automaticWorkGate struct {
	savings interface{ TokenSavings() tasks.TokenSavings }
	usage   *usage.Tracker
}

func (gate automaticWorkGate) Paused(providerIdentifier string) (string, bool) {
	threshold := gate.savings.TokenSavings().PauseAutomaticWorkAtPercentage
	if threshold <= 0 || providerIdentifier != claudecode.Identifier || gate.usage == nil {
		return "", false
	}
	account := gate.usage.Snapshot().Account
	limits := []struct {
		name   string
		window *domain.UsageWindow
	}{{"5-hour", account.FiveHour}, {"7-day", account.SevenDay}}
	for _, limit := range limits {
		if limit.window != nil && limit.window.UsedPercentage >= float64(threshold) {
			return fmt.Sprintf("the %s usage of Claude is at %d%%", limit.name, int(math.Round(limit.window.UsedPercentage))), true
		}
	}
	return "", false
}

// mergeRecorder notes the pull requests the tasks merged, for their cost.
type mergeRecorder struct {
	ledger *usage.Ledger
}

func (adapter mergeRecorder) RecordMerge(taskID string, pullRequest reviews.PullRequest) error {
	mergedAt, err := time.Parse(time.RFC3339, pullRequest.MergedAt)
	if err != nil {
		return fmt.Errorf("reading when the pull request was merged: %w", err)
	}
	return adapter.ledger.RecordMerge(taskID, usage.MergedPullRequest{
		Number: pullRequest.Number, URL: pullRequest.URL, MergedAt: mergedAt,
	})
}

// budgetedAgents gives the budgets the agents of Claude Code at work, the
// only ones whose spending can be read.
type budgetedAgents struct {
	orchestrator *tasks.Orchestrator
	repository   *tasks.Repository
	terminals    *terminals.Manager
	bots         *bots.Service
}

func (adapter budgetedAgents) RunningAgents() []usage.RunningAgent {
	running := []usage.RunningAgent{}
	for _, agent := range adapter.orchestrator.RunningConversations() {
		if agent.ProviderIdentifier != claudecode.Identifier {
			continue
		}
		task, err := adapter.repository.Find(agent.TaskID)
		if err != nil {
			continue
		}
		running = append(running, usage.RunningAgent{
			TaskID: agent.TaskID, TerminalID: agent.TerminalID, Conversation: agent.Conversation, StartedAt: agent.StartedAt,
			Unattended: agent.Unattended || bots.WorksAlone(adapter.bots, agent.TerminalID),
			Main:       task.IsMain(),
		})
	}
	return running
}

func (adapter budgetedAgents) Stop(terminalID string) error {
	return adapter.terminals.Close(terminalID)
}
