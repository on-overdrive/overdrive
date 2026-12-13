// Package kimi adapts the Kimi Code command line interface of Moonshot AI
// (https://www.kimi.com/code).
package kimi

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// Identifier names this agent among the agents.
const Identifier = identifier

const (
	identifier = "kimi"
	executable = "kimi"
	// AgentRelativePath is where the agent definition carrying the task
	// context is written in the worktree, out of .kimi-code so that Kimi Code
	// loads it only when overdrive passes it.
	AgentRelativePath = ".overdrive/kimi-agent.md"

	agentFlag     = "--agent"
	agentFileFlag = "--agent-file"
)

// Provider launches Kimi Code. Kimi Code chooses its session identifier,
// found afterwards in its session index. It takes hooks from the
// configuration of the user alone, so its state comes from the activity
// detector, and it takes no first instruction in an interactive session.
type Provider struct {
	dataDirectory string
}

// New returns the Kimi Code provider reading sessions from the data folder of
// Kimi Code.
func New() *Provider {
	return &Provider{dataDirectory: dataDirectory()}
}

// Descriptor describes Kimi Code.
func (provider *Provider) Descriptor() agents.Descriptor {
	return agents.Descriptor{
		Identifier:     identifier,
		DisplayName:    "Kimi Code",
		Executable:     executable,
		SupportsResume: true,
		SupportsHooks:  false,
		SupportsPrompt: false,
		Source:         agents.SourceBuiltIn,
	}
}

// Launch starts a new Kimi Code session. An agent the user chose in the extra
// flags wins over the one carrying the task context: Kimi Code takes only one.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	arguments := []string{executable}
	var files []agents.GeneratedFile
	if hasContext(request) && !slices.ContainsFunc(request.ExtraArguments, choosesAgent) {
		file := agentFile(request)
		files = append(files, file)
		arguments = append(arguments, agentFileFlag, file.Path)
	}
	return agents.Launch{Arguments: append(arguments, request.ExtraArguments...), Files: files}, nil
}

// Resume continues an earlier Kimi Code session, or the most recent one of
// the directory when the identifier is unknown. Kimi Code restores the agent
// of the session by itself, and refuses to be given one.
func (provider *Provider) Resume(request agents.LaunchRequest, sessionIdentifier string) (agents.Launch, error) {
	arguments := []string{executable, "--continue"}
	if sessionIdentifier != "" {
		arguments = []string{executable, "--session", sessionIdentifier}
	}
	return agents.Launch{
		Arguments:         append(arguments, withoutAgent(request.ExtraArguments)...),
		SessionIdentifier: sessionIdentifier,
	}, nil
}

// DiscoverSession reads the session index of Kimi Code for the session of the
// working directory used after the launch.
func (provider *Provider) DiscoverSession(_ context.Context, workingDirectory string, startedAfter time.Time) (string, error) {
	return findSession(filepath.Join(provider.dataDirectory, sessionIndexName), workingDirectory, startedAfter)
}

func hasContext(request agents.LaunchRequest) bool {
	if request.ContextFile == "" {
		return false
	}
	_, err := os.Stat(request.ContextFile)
	return err == nil
}

// agentFile defines an agent that keeps the default system prompt of Kimi
// Code and points at the context file. The context is not copied: Kimi Code
// would replace the ${...} it holds, and a resumed session reads it afresh.
func agentFile(request agents.LaunchRequest) agents.GeneratedFile {
	return agents.GeneratedFile{
		Path: filepath.Join(request.WorkingDirectory, AgentRelativePath),
		Content: `---
name: overdrive
description: The default agent, with the context of the Overdrive task
---
${base_prompt}

Before you answer the first message of the user, read ` + request.ContextFile + `: it holds the instructions and context of this task.
`,
	}
}

func choosesAgent(argument string) bool {
	name, _, _ := strings.Cut(argument, "=")
	return name == agentFlag || name == agentFileFlag
}

// withoutAgent drops the flags choosing an agent, with their values.
func withoutAgent(arguments []string) []string {
	kept := make([]string, 0, len(arguments))
	for index := 0; index < len(arguments); index++ {
		if !choosesAgent(arguments[index]) {
			kept = append(kept, arguments[index])
			continue
		}
		if !strings.Contains(arguments[index], "=") {
			index++
		}
	}
	return kept
}
