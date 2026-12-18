package plugins

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// WebSessions keeps the sessions the user opens in web applications, in a
// window of the application, and sends requests through them.
type WebSessions interface {
	Connect(ctx context.Context, connection SessionConnection) error
	Fetch(ctx context.Context, request SessionRequest) (SessionResponse, error)
	Status(origin string) SessionStatus
	Disconnect(origin string)
}

// SessionConnection opens the session of a web application: the window
// shows url and the user is signed in once it reaches readyUrl.
type SessionConnection struct {
	Title          string   `json:"title"`
	URL            string   `json:"url"`
	ReadyURL       string   `json:"readyUrl"`
	CaptureHeaders []string `json:"captureHeaders"`
}

// SessionRequest is a request sent through a session.
type SessionRequest struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// SessionResponse is the answer to a request sent through a session.
type SessionResponse struct {
	Status    int               `json:"status"`
	Headers   map[string]string `json:"headers"`
	Body      string            `json:"body"`
	SignedOut bool              `json:"signedOut"`
}

// SessionStatus tells whether the session of an origin is open.
type SessionStatus struct {
	Connected bool `json:"connected"`
	Supported bool `json:"supported"`
}

// sessionOrigin returns the session permission an address needs.
func sessionOrigin(address string) (Permission, string, error) {
	origin, err := originOf(address)
	if err != nil {
		return "", "", err
	}
	return Permission(sessionPermissionPrefix + origin), origin, nil
}

func sessionConnectionPermission(raw json.RawMessage) (Permission, string, error) {
	connection, err := decodeParameters[SessionConnection](raw)
	if err != nil {
		return "", "", err
	}
	permission, origin, err := sessionOrigin(connection.URL)
	if err != nil {
		return "", "", err
	}
	return permission, "Sign in to " + origin, nil
}

func connectSession(ctx context.Context, service *Service, plugin loadedPlugin, raw json.RawMessage) (any, error) {
	sessions, err := service.webSessions()
	if err != nil {
		return nil, err
	}
	connection, err := decodeParameters[SessionConnection](raw)
	if err != nil {
		return nil, err
	}
	connection.Title = plugin.manifest.Name
	return nil, sessions.Connect(ctx, connection)
}

func sessionRequestPermission(raw json.RawMessage) (Permission, string, error) {
	request, err := decodeParameters[fetchRequest](raw)
	if err != nil {
		return "", "", err
	}
	permission, _, err := sessionOrigin(request.URL)
	if err != nil {
		return "", "", err
	}
	_, detail, err := fetchPermission(raw)
	return permission, detail, err
}

func sessionFetch(ctx context.Context, service *Service, _ loadedPlugin, raw json.RawMessage) (any, error) {
	sessions, err := service.webSessions()
	if err != nil {
		return nil, err
	}
	request, err := decodeParameters[SessionRequest](raw)
	if err != nil {
		return nil, err
	}
	return sessions.Fetch(ctx, request)
}

// The status and the end of a session reveal and risk nothing: the plugin
// only has to declare the session.
func sessionStatus(_ context.Context, service *Service, plugin loadedPlugin, raw json.RawMessage) (any, error) {
	sessions, origin, err := service.declaredSession(plugin, raw)
	if err != nil {
		return nil, err
	}
	return sessions.Status(origin), nil
}

func disconnectSession(_ context.Context, service *Service, plugin loadedPlugin, raw json.RawMessage) (any, error) {
	sessions, origin, err := service.declaredSession(plugin, raw)
	if err != nil {
		return nil, err
	}
	sessions.Disconnect(origin)
	return nil, nil
}

func (service *Service) webSessions() (WebSessions, error) {
	if service.workspace.Sessions == nil {
		return nil, failures.New(failures.KindNotFound, "web sessions are not available")
	}
	return service.workspace.Sessions, nil
}

func (service *Service) declaredSession(plugin loadedPlugin, raw json.RawMessage) (WebSessions, string, error) {
	sessions, err := service.webSessions()
	if err != nil {
		return nil, "", err
	}
	parameters, err := decodeParameters[struct {
		URL string `json:"url"`
	}](raw)
	if err != nil {
		return nil, "", err
	}
	permission, origin, err := sessionOrigin(parameters.URL)
	if err != nil {
		return nil, "", failures.Wrap(failures.KindInvalidInput, err.Error(), err)
	}
	if !slices.Contains(plugin.required, permission) {
		return nil, "", failures.New(failures.KindDenied, plugin.manifest.Name+" does not declare "+string(permission))
	}
	return sessions, origin, nil
}
