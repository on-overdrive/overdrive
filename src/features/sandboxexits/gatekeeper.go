package sandboxexits

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// answerWaitLimit is how long an agent waits for the user before its request
// counts as denied.
const answerWaitLimit = 10 * time.Minute

// Gatekeeper asks the user before a command leaves the sandbox, unless they
// already allowed it for the session or for the project.
type Gatekeeper struct {
	grants    GrantStore
	agents    Agents
	publisher eventbus.Publisher
	waitLimit time.Duration

	mutex   sync.Mutex
	pending map[string]pendingExit
	// sessions holds the commands allowed until the agent of a terminal stops.
	sessions map[string]map[allowedCommand]bool
}

type pendingExit struct {
	exit     Exit
	decision chan Decision
}

type allowedCommand struct{ command, directory string }

// NewGatekeeper returns a gatekeeper with no request pending.
func NewGatekeeper(grants GrantStore, agents Agents, publisher eventbus.Publisher) *Gatekeeper {
	return &Gatekeeper{
		grants: grants, agents: agents, publisher: publisher, waitLimit: answerWaitLimit,
		pending: map[string]pendingExit{}, sessions: map[string]map[allowedCommand]bool{},
	}
}

// Authorize returns once the command is allowed, and fails when the user
// denies it, does not answer in time, or the agent stops waiting.
func (gatekeeper *Gatekeeper) Authorize(ctx context.Context, exit Exit) error {
	if gatekeeper.allowedForSession(exit) {
		return nil
	}
	granted, err := gatekeeper.grants.HasGrant(exit.ProjectID, exit.Command, exit.Directory)
	if err != nil || granted {
		return err
	}
	decision, err := gatekeeper.ask(ctx, exit)
	if err != nil {
		return err
	}
	switch decision {
	case DecisionOnce:
		return nil
	case DecisionSession:
		gatekeeper.allowForSession(exit)
		return nil
	case DecisionProject:
		err := gatekeeper.grants.AddGrant(Grant{
			ID: domain.NewIdentifier(), ProjectID: exit.ProjectID,
			Command: exit.Command, Directory: exit.Directory, CreatedAt: time.Now(),
		})
		// The settings show the new grant.
		gatekeeper.changed(exit)
		return err
	default:
		return failures.New(failures.KindDenied, "the user denied running this command outside the sandbox")
	}
}

func (gatekeeper *Gatekeeper) ask(ctx context.Context, exit Exit) (Decision, error) {
	exit.ID = domain.NewIdentifier()
	exit.RequestedAt = time.Now()
	waiting := pendingExit{exit: exit, decision: make(chan Decision, 1)}
	gatekeeper.mutex.Lock()
	gatekeeper.pending[exit.ID] = waiting
	gatekeeper.mutex.Unlock()
	gatekeeper.changed(exit)
	gatekeeper.agents.SetWaiting(exit.TaskID, exit.TerminalID, true)
	defer gatekeeper.forget(exit)

	timer := time.NewTimer(gatekeeper.waitLimit)
	defer timer.Stop()
	select {
	case decision := <-waiting.decision:
		return decision, nil
	case <-ctx.Done():
		return DecisionDeny, failures.New(failures.KindDenied, "the request to leave the sandbox was withdrawn")
	case <-timer.C:
		return DecisionDeny, failures.New(failures.KindDenied, "the user did not answer the request to leave the sandbox")
	}
}

// Decide answers a pending request.
func (gatekeeper *Gatekeeper) Decide(exitID string, decision Decision) error {
	if !slices.Contains([]Decision{DecisionDeny, DecisionOnce, DecisionSession, DecisionProject}, decision) {
		return failures.New(failures.KindInvalidInput, "unknown decision "+string(decision))
	}
	gatekeeper.mutex.Lock()
	waiting, found := gatekeeper.pending[exitID]
	gatekeeper.mutex.Unlock()
	if !found {
		return failures.New(failures.KindNotFound, "the request is no longer waiting")
	}
	select {
	case waiting.decision <- decision:
	default:
	}
	return nil
}

// Pending returns the requests waiting for an answer, the oldest first.
func (gatekeeper *Gatekeeper) Pending() []Exit {
	gatekeeper.mutex.Lock()
	defer gatekeeper.mutex.Unlock()
	exits := make([]Exit, 0, len(gatekeeper.pending))
	for _, waiting := range gatekeeper.pending {
		exits = append(exits, waiting.exit)
	}
	slices.SortFunc(exits, func(first Exit, second Exit) int { return first.RequestedAt.Compare(second.RequestedAt) })
	return exits
}

// ObserveOutput is not used: only the end of an agent matters.
func (gatekeeper *Gatekeeper) ObserveOutput(string, string, []byte) {}

// ObserveExit forgets what was allowed for the session of an agent that ended.
func (gatekeeper *Gatekeeper) ObserveExit(terminalID string, _ string, _ int) {
	gatekeeper.mutex.Lock()
	defer gatekeeper.mutex.Unlock()
	delete(gatekeeper.sessions, terminalID)
}

func (gatekeeper *Gatekeeper) allowedForSession(exit Exit) bool {
	gatekeeper.mutex.Lock()
	defer gatekeeper.mutex.Unlock()
	return gatekeeper.sessions[exit.TerminalID][allowedCommand{exit.Command, exit.Directory}]
}

func (gatekeeper *Gatekeeper) allowForSession(exit Exit) {
	gatekeeper.mutex.Lock()
	defer gatekeeper.mutex.Unlock()
	if gatekeeper.sessions[exit.TerminalID] == nil {
		gatekeeper.sessions[exit.TerminalID] = map[allowedCommand]bool{}
	}
	gatekeeper.sessions[exit.TerminalID][allowedCommand{exit.Command, exit.Directory}] = true
}

// forget removes a settled request. The agent works again once none of its
// requests waits.
func (gatekeeper *Gatekeeper) forget(exit Exit) {
	gatekeeper.mutex.Lock()
	delete(gatekeeper.pending, exit.ID)
	stillWaiting := false
	for _, waiting := range gatekeeper.pending {
		stillWaiting = stillWaiting || waiting.exit.TerminalID == exit.TerminalID
	}
	gatekeeper.mutex.Unlock()
	gatekeeper.changed(exit)
	if !stillWaiting {
		gatekeeper.agents.SetWaiting(exit.TaskID, exit.TerminalID, false)
	}
}

func (gatekeeper *Gatekeeper) changed(exit Exit) {
	gatekeeper.publisher.Publish(domain.EventSandboxExitsChanged, domain.SandboxExitsChangedEvent{TaskID: exit.TaskID})
}
