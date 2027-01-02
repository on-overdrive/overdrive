package app

import (
	"context"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// commandLineCallers tells who runs a command of Overdrive.
type commandLineCallers struct {
	sessions *sessions.Repository
}

func (adapter commandLineCallers) Identify(claim cli.Claim) (cli.Caller, error) {
	caller := cli.Caller{TaskID: claim.TaskID, AgentID: claim.AgentID}
	if claim.TaskID != "" && claim.AgentID != "" {
		session, err := adapter.sessions.LatestForAgent(claim.TaskID, claim.AgentID)
		if err == nil {
			caller.Confined = session.Sandbox == domain.SandboxChoiceOn
			return caller, nil
		}
		if !failures.Is(err, failures.KindNotFound) {
			return cli.Caller{}, err
		}
	}
	// It may be an agent in a sandbox that does not tell, if there ever was one.
	var err error
	caller.Confined, err = adapter.sessions.Sandboxed("")
	return caller, err
}

// commandLineQuestions asks the user, in the window, what a command may have
// Overdrive do.
type commandLineQuestions struct {
	broker *sandboxexits.Broker
}

func (adapter commandLineQuestions) Ask(ctx context.Context, question cli.Question) error {
	exit := sandboxexits.Exit{
		TaskID: question.Caller.TaskID, TerminalID: question.Caller.AgentID, ProjectID: question.ProjectID,
		Action: sandboxexits.Action(question.Action), Subject: question.Subject, Command: question.Detail, Directory: worktreeRoot,
	}
	if exit.Action == sandboxexits.ActionSetup {
		return adapter.broker.AllowSetup(ctx, exit)
	}
	return adapter.broker.Confirm(ctx, exit)
}
