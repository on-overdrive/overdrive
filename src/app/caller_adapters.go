package app

import (
	"context"
	"os"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// commandLineCallers tells who runs a command of Overdrive: from the token its
// agent got when it started, not from what the command says.
type commandLineCallers struct {
	sessions *sessions.Repository
}

func (adapter commandLineCallers) Identify(claim cli.Claim) (cli.Caller, error) {
	if claim.Proof != "" {
		session, err := adapter.sessions.ProvenBy(claim.Proof)
		if err == nil {
			return cli.Caller{
				TaskID: session.TaskID, AgentID: session.TerminalID, Proven: true, Confined: session.Sandbox == domain.SandboxChoiceOn,
			}, nil
		}
		if !failures.Is(err, failures.KindNotFound) {
			return cli.Caller{}, err
		}
	}
	caller := cli.Caller{}
	if claim.Proof == "" && claim.TaskID != "" {
		// An agent kept running through the update that brought the tokens.
		session, err := adapter.sessions.WithoutProof(claim.TaskID, claim.AgentID)
		if err == nil {
			caller.TaskID, caller.AgentID = session.TaskID, claim.AgentID
		} else if !failures.Is(err, failures.KindNotFound) {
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
	if exit.Action == sandboxexits.ActionSetup && question.Caller.Proven {
		return adapter.broker.AllowSetup(ctx, exit)
	}
	return adapter.broker.Confirm(ctx, exit)
}

// forgetCallingAgent keeps the identity of the agent that started this
// application, as when it develops Overdrive, out of what the application runs.
func forgetCallingAgent() {
	for _, name := range []string{domain.AgentProofVariable, "OVERDRIVE_TASK_ID", "OVERDRIVE_AGENT_ID"} {
		_ = os.Unsetenv(name)
	}
}
