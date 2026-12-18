package plugins

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// fakeSessions records what the plugins ask of the sessions.
type fakeSessions struct {
	connections []SessionConnection
	requests    []SessionRequest
	ended       []string
}

func (fake *fakeSessions) Connect(_ context.Context, connection SessionConnection) error {
	fake.connections = append(fake.connections, connection)
	return nil
}

func (fake *fakeSessions) Fetch(_ context.Context, request SessionRequest) (SessionResponse, error) {
	fake.requests = append(fake.requests, request)
	return SessionResponse{Status: 200, Body: "[]"}, nil
}

func (fake *fakeSessions) Status(string) SessionStatus {
	return SessionStatus{Connected: true, Supported: true}
}

func (fake *fakeSessions) Disconnect(origin string) { fake.ended = append(fake.ended, origin) }

func sessionPluginService(t *testing.T, sessions WebSessions) *Service {
	t.Helper()
	root := t.TempDir()
	writePlugin(t, root, "timesheet", map[string]string{
		ManifestFileName: `{"apiVersion":2,"identifier":"timesheet","name":"Timesheet","main":"main.js",
			"permissions":["session:https://ERP.example.com/app"]}`,
		"main.js": `overdrive.ready();`,
	})
	sinks := &recordingSinks{themes: map[string][]domain.Theme{}, agents: map[string][]domain.CustomAgentDefinition{}, profiles: map[string][]domain.ContextProfile{}}
	service := NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, memorySettings{permissionsSettingKey: `{}`}, discarding(), Workspace{Sessions: sessions})
	service.Reload()
	if _, err := service.SetPermissions("timesheet", map[Permission]Access{
		PermissionBackground: AccessAllow, "session:https://erp.example.com": AccessAllow,
	}); err != nil {
		t.Fatal(err)
	}
	return service
}

func TestAPluginUsesTheSessionOfTheOriginItDeclares(t *testing.T) {
	sessions := &fakeSessions{}
	service := sessionPluginService(t, sessions)

	if _, err := service.Call("timesheet", "sessions.connect", `{"url":"https://erp.example.com/app/","readyUrl":"https://erp.example.com/app/"}`); err != nil {
		t.Fatal(err)
	}
	if len(sessions.connections) != 1 || sessions.connections[0].Title != "Timesheet" {
		t.Fatalf("connections = %+v", sessions.connections)
	}
	result, err := service.Call("timesheet", "sessions.fetch", `{"url":"https://erp.example.com/rest/entries","method":"POST","body":"{}"}`)
	var response SessionResponse
	if err != nil || json.Unmarshal([]byte(result), &response) != nil || response.Status != 200 {
		t.Fatalf("fetch = %s, %v", result, err)
	}
	if _, err := service.Call("timesheet", "sessions.status", `{"url":"https://erp.example.com"}`); err != nil {
		t.Fatal(err)
	}

	for method, parameters := range map[string]string{
		"sessions.connect": `{"url":"https://other.example.com/"}`,
		"sessions.fetch":   `{"url":"https://other.example.com/rest"}`,
		"sessions.status":  `{"url":"https://other.example.com"}`,
	} {
		if _, err := service.Call("timesheet", method, parameters); !failures.Is(err, failures.KindDenied) {
			t.Fatalf("%s on an undeclared origin = %v", method, err)
		}
	}
	if len(sessions.requests) != 1 || len(sessions.connections) != 1 {
		t.Fatal("nothing reaches an undeclared origin")
	}
}

func TestSessionPermissionsNameAnOrigin(t *testing.T) {
	permission, err := parsePermission("session:https://ERP.example.com/erp/apps")
	if err != nil || permission != "session:https://erp.example.com" {
		t.Fatalf("parsePermission = %q, %v", permission, err)
	}
	if definition, _ := permission.definition(); !definition.askable || definition.risk != RiskHigh {
		t.Fatalf("definition = %+v", definition)
	}
	if _, err := parsePermission("session:erp.example.com"); err == nil {
		t.Fatal("a session needs an address")
	}
}
