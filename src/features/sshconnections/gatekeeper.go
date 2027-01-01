package sshconnections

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

// GrantStore keeps the grants the gatekeeper checks and records.
type GrantStore interface {
	HasGrant(connectionID string, taskID string, projectID string) (bool, error)
	AddGrant(grant Grant) error
}

// Gatekeeper asks the user before an agent uses a connection, unless a grant
// already allows it.
type Gatekeeper struct {
	grants    GrantStore
	publisher eventbus.Publisher
	waitLimit time.Duration

	mutex   sync.Mutex
	pending map[string]pendingRequest
}

type pendingRequest struct {
	request AccessRequest
	answer  chan accessAnswer
}

// accessAnswer is the decision of the user, with the password or the
// passphrase when the request needs one.
type accessAnswer struct {
	decision Decision
	password string
}

// NewGatekeeper returns a gatekeeper with no request pending.
func NewGatekeeper(grants GrantStore, publisher eventbus.Publisher) *Gatekeeper {
	return &Gatekeeper{grants: grants, publisher: publisher, waitLimit: answerWaitLimit, pending: map[string]pendingRequest{}}
}

// Authorize returns once the action is allowed, and fails when the user
// denies it, does not answer in time, or the agent stops waiting. It returns
// the password the user typed when the request needs one, which is asked for
// even when a grant allows the action.
func (gatekeeper *Gatekeeper) Authorize(ctx context.Context, request AccessRequest) (string, error) {
	granted, err := gatekeeper.grants.HasGrant(request.ConnectionID, request.TaskID, request.ProjectID)
	if err != nil || (granted && !request.needsSecret()) {
		return "", err
	}
	request.Granted = granted
	return gatekeeper.ask(ctx, request)
}

// AskPassphrase returns the passphrase the user types for the locked key of an
// action they allowed, and fails as Authorize does.
func (gatekeeper *Gatekeeper) AskPassphrase(ctx context.Context, request AccessRequest, locked lockedKey) (string, error) {
	request.Granted = true
	request.NeedsPassword, request.NeedsPassphrase = false, true
	request.LockedKey, request.PassphraseRefused = locked.path, locked.refused
	return gatekeeper.ask(ctx, request)
}

// ask waits for the answer of the user to a request.
func (gatekeeper *Gatekeeper) ask(ctx context.Context, request AccessRequest) (string, error) {
	request.ID = domain.NewIdentifier()
	request.RequestedAt = time.Now()
	waiting := pendingRequest{request: request, answer: make(chan accessAnswer, 1)}

	gatekeeper.mutex.Lock()
	gatekeeper.pending[request.ID] = waiting
	gatekeeper.mutex.Unlock()
	gatekeeper.publisher.Publish(domain.EventSSHAccessRequested, domain.SSHAccessRequestedEvent{
		RequestID:      request.ID,
		TaskID:         request.TaskID,
		TaskTitle:      request.TaskTitle,
		ConnectionName: request.ConnectionName,
		Action:         string(request.Action),
		Detail:         request.Detail,
	})
	defer gatekeeper.forget(request.ID)

	timer := time.NewTimer(gatekeeper.waitLimit)
	defer timer.Stop()
	select {
	case answer := <-waiting.answer:
		return answer.password, gatekeeper.apply(request, answer.decision)
	case <-ctx.Done():
		return "", failures.New(failures.KindDenied, "the request to use "+request.ConnectionName+" was withdrawn")
	case <-timer.C:
		return "", failures.New(failures.KindDenied, "the user did not answer the request to use "+request.ConnectionName)
	}
}

// needsSecret reports whether the user must type something to allow it.
func (request AccessRequest) needsSecret() bool {
	return request.NeedsPassword || request.NeedsPassphrase
}

// Decide answers a pending request, with the password or the passphrase when
// it needs one.
func (gatekeeper *Gatekeeper) Decide(requestID string, decision Decision, password string) error {
	if !slices.Contains([]Decision{DecisionDeny, DecisionOnce, DecisionTask, DecisionProject}, decision) {
		return failures.New(failures.KindInvalidInput, "unknown decision "+string(decision))
	}
	gatekeeper.mutex.Lock()
	waiting, found := gatekeeper.pending[requestID]
	gatekeeper.mutex.Unlock()
	if !found {
		return failures.New(failures.KindNotFound, "the request is no longer waiting")
	}
	if waiting.request.needsSecret() && decision != DecisionDeny {
		if password == "" && waiting.request.NeedsPassword {
			return failures.New(failures.KindInvalidInput, "type the password")
		}
		if password == "" {
			return failures.New(failures.KindInvalidInput, "type the passphrase")
		}
		if err := validatePassword(password); err != nil {
			return err
		}
	}
	select {
	case waiting.answer <- accessAnswer{decision: decision, password: password}:
	default:
	}
	return nil
}

// Pending returns the requests waiting for an answer, the oldest first.
func (gatekeeper *Gatekeeper) Pending() []AccessRequest {
	gatekeeper.mutex.Lock()
	defer gatekeeper.mutex.Unlock()
	requests := make([]AccessRequest, 0, len(gatekeeper.pending))
	for _, waiting := range gatekeeper.pending {
		requests = append(requests, waiting.request)
	}
	slices.SortFunc(requests, func(first AccessRequest, second AccessRequest) int {
		return first.RequestedAt.Compare(second.RequestedAt)
	})
	return requests
}

func (gatekeeper *Gatekeeper) apply(request AccessRequest, decision Decision) error {
	grant := Grant{ID: domain.NewIdentifier(), ConnectionID: request.ConnectionID, CreatedAt: time.Now()}
	switch decision {
	case DecisionOnce:
		return nil
	case DecisionTask:
		grant.TaskID = request.TaskID
	case DecisionProject:
		grant.ProjectID = request.ProjectID
	default:
		return failures.New(failures.KindDenied, "the user denied the use of "+request.ConnectionName)
	}
	return gatekeeper.grants.AddGrant(grant)
}

func (gatekeeper *Gatekeeper) forget(requestID string) {
	gatekeeper.mutex.Lock()
	delete(gatekeeper.pending, requestID)
	gatekeeper.mutex.Unlock()
	gatekeeper.publisher.Publish(domain.EventSSHAccessDecided, domain.SSHAccessDecidedEvent{RequestID: requestID})
}
