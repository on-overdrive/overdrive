package plugins

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// Permission names a capability a plugin asks for: something it adds to the
// application, or a method of the plugin API its code calls.
type Permission string

// The permissions of the catalogue. A network permission is written
// "network:" followed by the origin it reaches, such as
// "network:https://api.github.com"; a session permission "session:"
// followed by the origin of the web application the user signs in to.
const (
	PermissionThemes          Permission = "themes"
	PermissionAgents          Permission = "agents"
	PermissionContextProfiles Permission = "contextProfiles"
	PermissionStyles          Permission = "interface.styles"
	PermissionStatusBar       Permission = "interface.statusBar"
	PermissionCommands        Permission = "interface.commands"
	PermissionPanels          Permission = "interface.panels"
	PermissionBackground      Permission = "background"
	PermissionNotifications   Permission = "notifications"
	PermissionProjectsRead    Permission = "projects.read"
	PermissionTasksRead       Permission = "tasks.read"
	PermissionIssuesRead      Permission = "issues.read"
	PermissionTasksCreate     Permission = "tasks.create"
	PermissionProcessRun      Permission = "process.run"
)

// maximumDetailPart bounds each part of what a call shows the user when it
// asks, such as the input of a command or the body of a request.
const maximumDetailPart = 2000

// detailPart shortens a part of a call shown to the user, saying so.
func detailPart(text string) string {
	if runes := []rune(text); len(runes) > maximumDetailPart {
		return string(runes[:maximumDetailPart]) + fmt.Sprintf("\n… (%d more characters)", len(runes)-maximumDetailPart)
	}
	return text
}

// networkPermissionPrefix starts the permission reaching an origin.
const networkPermissionPrefix = "network:"

// sessionPermissionPrefix starts the permission using the session the user
// opens in a web application.
const sessionPermissionPrefix = "session:"

// Risk tells how much harm a permission can do in the wrong hands.
type Risk string

// The risks, from the least to the most harmful.
const (
	RiskLow    Risk = "low"
	RiskMedium Risk = "medium"
	RiskHigh   Risk = "high"
)

// Access is what the user decided for a permission of a plugin.
type Access string

// The accesses. Ask applies only to the permissions checked at each call:
// the user is asked every time, and can then allow the call once or always.
const (
	AccessAllow Access = "allow"
	AccessAsk   Access = "ask"
	AccessDeny  Access = "deny"
)

// permissionDefinition is what the application knows of a permission.
type permissionDefinition struct {
	risk Risk
	// askable permissions are checked at each call, so the user can be asked
	// then; the others are applied when the plugins load.
	askable bool
}

var permissionCatalogue = map[Permission]permissionDefinition{
	PermissionThemes:          {risk: RiskLow},
	PermissionAgents:          {risk: RiskHigh},
	PermissionContextProfiles: {risk: RiskMedium},
	PermissionStyles:          {risk: RiskMedium},
	PermissionStatusBar:       {risk: RiskLow},
	PermissionCommands:        {risk: RiskLow},
	PermissionPanels:          {risk: RiskLow},
	PermissionBackground:      {risk: RiskLow},
	PermissionNotifications:   {risk: RiskLow},
	PermissionProjectsRead:    {risk: RiskMedium},
	PermissionTasksRead:       {risk: RiskMedium},
	PermissionIssuesRead:      {risk: RiskMedium},
	PermissionTasksCreate:     {risk: RiskHigh, askable: true},
	PermissionProcessRun:      {risk: RiskHigh, askable: true},
}

// definition returns what the application knows of a permission; a network
// permission is checked at each call.
func (permission Permission) definition() (permissionDefinition, bool) {
	if _, isNetwork := permission.networkOrigin(); isNetwork {
		return permissionDefinition{risk: RiskHigh, askable: true}, true
	}
	if _, isSession := strings.CutPrefix(string(permission), sessionPermissionPrefix); isSession {
		return permissionDefinition{risk: RiskHigh, askable: true}, true
	}
	definition, found := permissionCatalogue[permission]
	return definition, found
}

// networkOrigin returns the origin a network permission reaches.
func (permission Permission) networkOrigin() (string, bool) {
	origin, found := strings.CutPrefix(string(permission), networkPermissionPrefix)
	return origin, found
}

// defaultAccess is the access a permission gets when the user approves a
// plugin without choosing: the permissions checked at each call ask first.
func (permission Permission) defaultAccess() Access {
	definition, _ := permission.definition()
	if definition.askable {
		return AccessAsk
	}
	return AccessAllow
}

// parsePermission checks a permission a manifest declares, normalizing the
// origin of a network permission.
func parsePermission(raw string) (Permission, error) {
	raw = strings.TrimSpace(raw)
	for _, prefix := range []string{networkPermissionPrefix, sessionPermissionPrefix} {
		if address, found := strings.CutPrefix(raw, prefix); found {
			origin, err := originOf(address)
			if err != nil {
				return "", fmt.Errorf("permission %s: %w", raw, err)
			}
			return Permission(prefix + origin), nil
		}
	}
	if _, found := permissionCatalogue[Permission(raw)]; !found {
		return "", fmt.Errorf("unknown permission %q", raw)
	}
	return Permission(raw), nil
}

// originOf returns the scheme, host and port of an http or https address.
func originOf(address string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("%q is not an http or https address", address)
	}
	if parsed.User != nil {
		return "", fmt.Errorf("%q cannot hold a user name", address)
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host), nil
}

// requiredPermissions returns the permissions a plugin needs: the ones it
// declares and the ones its contributions imply, sorted.
func requiredPermissions(manifest Manifest) []Permission {
	contributions := manifest.Contributes
	required := map[Permission]bool{}
	for _, permission := range manifest.permissions {
		required[permission] = true
	}
	implied := []struct {
		present    bool
		permission Permission
	}{
		{len(contributions.Themes) > 0, PermissionThemes},
		{len(contributions.AgentProviders) > 0, PermissionAgents},
		{len(contributions.ContextProfiles) > 0, PermissionContextProfiles},
		{len(contributions.Stylesheets) > 0, PermissionStyles},
		{len(contributions.StatusBarItems) > 0, PermissionStatusBar},
		{len(contributions.Commands) > 0, PermissionCommands},
		{len(contributions.Panels) > 0, PermissionPanels},
		{manifest.Main != "", PermissionBackground},
	}
	for _, entry := range implied {
		if entry.present {
			required[entry.permission] = true
		}
	}
	permissions := make([]Permission, 0, len(required))
	for permission := range required {
		permissions = append(permissions, permission)
	}
	sort.Slice(permissions, func(first int, second int) bool { return permissions[first] < permissions[second] })
	return permissions
}
