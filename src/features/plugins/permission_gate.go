package plugins

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// permissionAnswerWaitLimit is how long a call waits for the user before it
// counts as denied.
const permissionAnswerWaitLimit = 5 * time.Minute

// Decision answers a plugin asking to use a permission.
type Decision string

// The decisions.
const (
	// DecisionDeny refuses the call.
	DecisionDeny Decision = "deny"
	// DecisionOnce allows only the call asked for.
	DecisionOnce Decision = "once"
	// DecisionAlways allows the call and every later use of the permission.
	DecisionAlways Decision = "always"
)

// PermissionRequest is a call of a plugin waiting for the user to allow it.
type PermissionRequest struct {
	ID               string     `json:"id"`
	PluginIdentifier string     `json:"pluginIdentifier"`
	PluginName       string     `json:"pluginName"`
	Permission       Permission `json:"permission"`
	// Detail is what the call does, such as the command it runs.
	Detail      string    `json:"detail"`
	RequestedAt time.Time `json:"requestedAt"`
}

// permissionGate holds the calls waiting for the user.
type permissionGate struct {
	publisher eventbus.Publisher
	waitLimit time.Duration

	mutex   sync.Mutex
	pending map[string]pendingPermission
}

type pendingPermission struct {
	request  PermissionRequest
	decision chan Decision
}

func newPermissionGate(publisher eventbus.Publisher) *permissionGate {
	return &permissionGate{publisher: publisher, waitLimit: permissionAnswerWaitLimit, pending: map[string]pendingPermission{}}
}

// ask waits for the user to answer a request, and returns the decision; a
// request left unanswered or withdrawn is denied.
func (gate *permissionGate) ask(ctx context.Context, request PermissionRequest) Decision {
	request.ID = domain.NewIdentifier()
	request.RequestedAt = time.Now()
	waiting := pendingPermission{request: request, decision: make(chan Decision, 1)}

	gate.mutex.Lock()
	gate.pending[request.ID] = waiting
	gate.mutex.Unlock()
	gate.publisher.Publish(domain.EventPluginPermissionRequested, domain.PluginPermissionRequestedEvent{RequestID: request.ID})
	defer gate.forget(request.ID)

	timer := time.NewTimer(gate.waitLimit)
	defer timer.Stop()
	select {
	case decision := <-waiting.decision:
		return decision
	case <-ctx.Done():
		return DecisionDeny
	case <-timer.C:
		return DecisionDeny
	}
}

// decide answers a pending request.
func (gate *permissionGate) decide(requestID string, decision Decision) error {
	if !slices.Contains([]Decision{DecisionDeny, DecisionOnce, DecisionAlways}, decision) {
		return failures.New(failures.KindInvalidInput, "unknown decision "+string(decision))
	}
	gate.mutex.Lock()
	waiting, found := gate.pending[requestID]
	gate.mutex.Unlock()
	if !found {
		return failures.New(failures.KindNotFound, "the request is no longer waiting")
	}
	select {
	case waiting.decision <- decision:
	default:
	}
	return nil
}

// list returns the requests waiting for an answer, the oldest first.
func (gate *permissionGate) list() []PermissionRequest {
	gate.mutex.Lock()
	defer gate.mutex.Unlock()
	requests := make([]PermissionRequest, 0, len(gate.pending))
	for _, waiting := range gate.pending {
		requests = append(requests, waiting.request)
	}
	slices.SortFunc(requests, func(first PermissionRequest, second PermissionRequest) int {
		return first.RequestedAt.Compare(second.RequestedAt)
	})
	return requests
}

func (gate *permissionGate) forget(requestID string) {
	gate.mutex.Lock()
	delete(gate.pending, requestID)
	gate.mutex.Unlock()
	gate.publisher.Publish(domain.EventPluginPermissionDecided, domain.PluginPermissionDecidedEvent{RequestID: requestID})
}

// PermissionRequests returns the calls of plugins waiting for the user, the
// oldest first.
func (service *Service) PermissionRequests() []PermissionRequest {
	return service.gate.list()
}

// DecidePermission answers a call of a plugin waiting for the user.
func (service *Service) DecidePermission(requestID string, decision Decision) error {
	return service.gate.decide(requestID, decision)
}

// authorize returns once a plugin may use a permission: when it is allowed,
// or asked and allowed by the user, who may then allow it for good.
func (service *Service) authorize(ctx context.Context, plugin loadedPlugin, permission Permission, detail string) error {
	identifier := plugin.manifest.Identifier
	denied := failures.New(failures.KindDenied, plugin.manifest.Name+" may not use "+string(permission))
	if !slices.Contains(plugin.required, permission) {
		return failures.New(failures.KindDenied, plugin.manifest.Name+" did not ask for "+string(permission)+" in its manifest")
	}
	saved, _, err := service.loadDecisions()
	if err != nil {
		return err
	}
	access, _ := saved.access(identifier, permission)
	switch access {
	case AccessAllow:
		return nil
	case AccessAsk:
	default:
		return denied
	}
	decision := service.gate.ask(ctx, PermissionRequest{
		PluginIdentifier: identifier,
		PluginName:       plugin.manifest.Name,
		Permission:       permission,
		Detail:           detail,
	})
	switch decision {
	case DecisionOnce:
		return nil
	case DecisionAlways:
		service.mutex.Lock()
		defer service.mutex.Unlock()
		saved, _, err := service.loadDecisions()
		if err != nil {
			return err
		}
		saved.set(identifier, permission, AccessAllow)
		if err := service.saveDecisions(saved); err != nil {
			return err
		}
		service.refreshPermissionStates(identifier, saved)
		return nil
	default:
		return failures.New(failures.KindDenied, "the user denied "+plugin.manifest.Name+" the use of "+string(permission))
	}
}

// refreshPermissionStates updates the permissions shown for a plugin after a
// decision taken at call time, without reloading its frames.
func (service *Service) refreshPermissionStates(identifier string, saved decisions) {
	plugin, found := service.plugins[identifier]
	if !found {
		return
	}
	for index := range service.descriptions {
		if service.descriptions[index].Identifier == identifier {
			service.descriptions[index].Permissions = saved.permissionStates(identifier, plugin.required)
		}
	}
	service.publisher.Publish(domain.EventPluginsChanged, domain.PluginsChangedEvent{})
}
