package cli

import (
	"context"
	"strings"
)

// Claim is what a command tells of the agent that runs it. Any program of the
// user may write it: only Callers decides what it is worth.
type Claim struct {
	TaskID  string
	AgentID string
}

// Caller is who runs a command, as Overdrive knows it.
type Caller struct {
	// TaskID and AgentID are empty for a command no known agent runs: one typed in
	// a terminal of the user, or by a program that hides where it comes from.
	TaskID  string
	AgentID string
	// Confined tells that the command may come from an agent in a sandbox, so
	// Overdrive runs nothing freer for it without asking the user.
	Confined bool
}

// Callers tells who runs a command.
type Callers interface {
	Identify(claim Claim) (Caller, error)
}

// Action is what a command has Overdrive do once the user agrees.
type Action string

// What the user is asked, the same as in the sandbox exits.
const (
	actionSetup       Action = "setup"
	actionHook        Action = "hook"
	actionGlobalHook  Action = "globalHook"
	actionSchedule    Action = "schedule"
	actionScheduleRun Action = "scheduleRun"
	actionProject     Action = "project"
	actionAgent       Action = "agent"
	actionBotReaction Action = "botReaction"
)

// Question is an action only the user decides.
type Question struct {
	Caller Caller
	Action Action
	// Subject names what it is about, such as a project.
	Subject string
	// ProjectID is the project it acts in, if any.
	ProjectID string
	// Detail is exactly what would run or be kept.
	Detail string
}

// Questions asks the user in the window of Overdrive. No answer counts as no.
type Questions interface {
	Ask(ctx context.Context, question Question) error
}

// askWhenConfined asks the user before something runs freer than the caller,
// or later in its place.
func (operation *commands) askWhenConfined(current *call, question Question) error {
	if !current.caller.Confined {
		return nil
	}
	question.Caller = current.caller
	// Scripts of Windows end their lines with a character nobody sees.
	question.Detail = strings.TrimSpace(strings.ReplaceAll(question.Detail, "\r\n", "\n"))
	return operation.ports.Questions.Ask(current.operationContext, question)
}
