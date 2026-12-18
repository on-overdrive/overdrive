package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// apiMethod is a method of the plugin API answered by the backend.
type apiMethod struct {
	// permission returns the permission a call needs, nothing for a method
	// any enabled plugin may call, and what the call does for the user.
	permission func(parameters json.RawMessage) (Permission, string, error)
	run        func(ctx context.Context, service *Service, plugin loadedPlugin, parameters json.RawMessage) (any, error)
}

// fixedPermission is a method needing the same permission at each call.
func fixedPermission(permission Permission) func(json.RawMessage) (Permission, string, error) {
	return func(json.RawMessage) (Permission, string, error) { return permission, "", nil }
}

// noPermission is a method any enabled plugin may call.
func noPermission(json.RawMessage) (Permission, string, error) { return "", "", nil }

var apiMethods = map[string]apiMethod{
	"storage.get":         {permission: noPermission, run: storageGet},
	"storage.set":         {permission: noPermission, run: storageSet},
	"storage.delete":      {permission: noPermission, run: storageDelete},
	"storage.keys":        {permission: noPermission, run: storageKeys},
	"settings.get":        {permission: noPermission, run: getSettings},
	"projects.list":       {permission: fixedPermission(PermissionProjectsRead), run: listProjects},
	"tasks.list":          {permission: fixedPermission(PermissionTasksRead), run: listTasks},
	"issues.get":          {permission: fixedPermission(PermissionIssuesRead), run: getIssue},
	"tasks.create":        {permission: taskCreationPermission, run: createTask},
	"tasks.startAgent":    {permission: agentStartPermission, run: startAgent},
	"process.run":         {permission: processPermission, run: runProcess},
	"network.fetch":       {permission: fetchPermission, run: fetch},
	"sessions.connect":    {permission: sessionConnectionPermission, run: connectSession},
	"sessions.fetch":      {permission: sessionRequestPermission, run: sessionFetch},
	"sessions.status":     {permission: noPermission, run: sessionStatus},
	"sessions.disconnect": {permission: noPermission, run: disconnectSession},
}

// Call runs a method of the plugin API for the code of a plugin, once its
// permissions allow it. Parameters and result are JSON. The frontend calls
// it on behalf of the sandboxed frame the call came from.
func (service *Service) Call(pluginIdentifier string, method string, parameters string) (string, error) {
	return service.call(context.Background(), pluginIdentifier, method, parameters)
}

func (service *Service) call(ctx context.Context, pluginIdentifier string, method string, parameters string) (string, error) {
	definition, found := apiMethods[method]
	if !found {
		return "", failures.New(failures.KindNotFound, "the plugin API has no method "+method)
	}
	service.mutex.Lock()
	plugin, found := service.plugins[pluginIdentifier]
	service.mutex.Unlock()
	if !found || !plugin.enabled {
		return "", failures.New(failures.KindNotFound, "no enabled plugin "+pluginIdentifier)
	}
	if !service.mayRunCode(plugin) {
		return "", failures.New(failures.KindDenied, plugin.manifest.Name+" may not run code")
	}
	raw := json.RawMessage(parameters)
	if strings.TrimSpace(parameters) == "" {
		raw = json.RawMessage("{}")
	}
	permission, detail, err := definition.permission(raw)
	if err != nil {
		return "", failures.Wrap(failures.KindInvalidInput, method+": "+err.Error(), err)
	}
	if permission != "" {
		if err := service.authorize(ctx, plugin, permission, detail); err != nil {
			return "", err
		}
	}
	result, err := definition.run(ctx, service, plugin, raw)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("encoding the result of %s: %w", method, err)
	}
	return string(encoded), nil
}

// mayRunCode tells that the plugin has code the user allowed to run: its
// main script or its panels.
func (service *Service) mayRunCode(plugin loadedPlugin) bool {
	saved, _, err := service.loadDecisions()
	if err != nil {
		return false
	}
	background, _ := saved.access(plugin.manifest.Identifier, PermissionBackground)
	panels, _ := saved.access(plugin.manifest.Identifier, PermissionPanels)
	return (plugin.manifest.Main != "" && background == AccessAllow) ||
		(len(plugin.manifest.Contributes.Panels) > 0 && panels == AccessAllow)
}

// decodeParameters reads the parameters of a call.
func decodeParameters[Parameters any](raw json.RawMessage) (Parameters, error) {
	var parameters Parameters
	if err := json.Unmarshal(raw, &parameters); err != nil {
		return parameters, failures.Wrap(failures.KindInvalidInput, "invalid parameters: "+err.Error(), err)
	}
	return parameters, nil
}

func listProjects(_ context.Context, service *Service, _ loadedPlugin, _ json.RawMessage) (any, error) {
	if service.workspace.Projects == nil {
		return nil, failures.New(failures.KindNotFound, "projects are not available")
	}
	return service.workspace.Projects.List()
}

func listTasks(_ context.Context, service *Service, _ loadedPlugin, _ json.RawMessage) (any, error) {
	if service.workspace.Tasks == nil {
		return nil, failures.New(failures.KindNotFound, "tasks are not available")
	}
	return service.workspace.Tasks.List()
}

func taskCreationPermission(raw json.RawMessage) (Permission, string, error) {
	request, err := decodeParameters[TaskCreation](raw)
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(request.ProjectID) == "" || strings.TrimSpace(request.Prompt) == "" ||
		strings.TrimSpace(request.ProviderIdentifier) == "" {
		// Checked before asking, so that the user never allows a call that fails.
		return "", "", fmt.Errorf("a task needs a projectId, a providerIdentifier and a prompt")
	}
	detail := request.Prompt
	if request.Title != "" {
		detail = request.Title + "\n\n" + request.Prompt
	}
	return PermissionTasksCreate, detail, nil
}

func createTask(_ context.Context, service *Service, _ loadedPlugin, raw json.RawMessage) (any, error) {
	if service.workspace.Tasks == nil {
		return nil, failures.New(failures.KindNotFound, "tasks are not available")
	}
	request, err := decodeParameters[TaskCreation](raw)
	if err != nil {
		return nil, err
	}
	return service.workspace.Tasks.Create(request)
}

func agentStartPermission(raw json.RawMessage) (Permission, string, error) {
	request, err := decodeParameters[AgentStart](raw)
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(request.TaskID) == "" || strings.TrimSpace(request.TerminalID) == "" ||
		strings.TrimSpace(request.Prompt) == "" {
		return "", "", fmt.Errorf("an agent needs a taskId, a terminalId and a prompt")
	}
	return PermissionTasksCreate, request.Prompt, nil
}

func startAgent(_ context.Context, service *Service, _ loadedPlugin, raw json.RawMessage) (any, error) {
	if service.workspace.Tasks == nil {
		return nil, failures.New(failures.KindNotFound, "tasks are not available")
	}
	request, err := decodeParameters[AgentStart](raw)
	if err != nil {
		return nil, err
	}
	return nil, service.workspace.Tasks.StartAgent(request)
}
