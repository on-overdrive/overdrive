package plugins

import (
	"encoding/json"
	"fmt"
)

// permissionsSettingKey holds what the user decided for the permissions of
// each plugin.
const permissionsSettingKey = "plugins.permissions"

// decisions are the accesses the user chose, by plugin then by permission. A
// permission missing from them was never reviewed, and is denied.
type decisions map[string]map[Permission]Access

// PermissionState is a permission a plugin needs and what the user decided.
type PermissionState struct {
	Name Permission `json:"name"`
	Risk Risk       `json:"risk"`
	// Access is deny until the user reviews the permission.
	Access Access `json:"access"`
	// Reviewed tells that the user decided for this permission.
	Reviewed bool `json:"reviewed"`
	// Askable tells that the permission is checked at each call, so that the
	// user can choose to be asked every time.
	Askable bool `json:"askable"`
}

// loadDecisions reads the decisions; found is false when none was ever
// saved, before plugins asked for permissions. A failed read is an error, so
// that no caller takes it for an empty store and saves over the decisions.
func (service *Service) loadDecisions() (decisions, bool, error) {
	value, found, err := service.settings.Get(permissionsSettingKey)
	if err != nil {
		return decisions{}, false, fmt.Errorf("reading the plugin permissions: %w", err)
	}
	if !found {
		return decisions{}, false, nil
	}
	loaded := decisions{}
	if err := json.Unmarshal([]byte(value), &loaded); err != nil {
		return decisions{}, true, fmt.Errorf("parsing the plugin permissions: %w", err)
	}
	return loaded, true, nil
}

// forget removes what the user decided for a plugin.
func (saved decisions) forget(pluginIdentifier string) {
	delete(saved, pluginIdentifier)
}

func (service *Service) saveDecisions(saved decisions) error {
	encoded, err := json.Marshal(saved)
	if err != nil {
		return fmt.Errorf("encoding the plugin permissions: %w", err)
	}
	if err := service.settings.Set(permissionsSettingKey, string(encoded)); err != nil {
		return fmt.Errorf("saving the plugin permissions: %w", err)
	}
	return nil
}

// access returns what the user decided for a permission of a plugin.
func (saved decisions) access(pluginIdentifier string, permission Permission) (Access, bool) {
	access, found := saved[pluginIdentifier][permission]
	if !found {
		return AccessDeny, false
	}
	return access, true
}

func (saved decisions) set(pluginIdentifier string, permission Permission, access Access) {
	if saved[pluginIdentifier] == nil {
		saved[pluginIdentifier] = map[Permission]Access{}
	}
	saved[pluginIdentifier][permission] = access
}

// permissionStates describes the permissions a plugin needs.
func (saved decisions) permissionStates(pluginIdentifier string, required []Permission) []PermissionState {
	states := make([]PermissionState, 0, len(required))
	for _, permission := range required {
		definition, _ := permission.definition()
		access, reviewed := saved.access(pluginIdentifier, permission)
		states = append(states, PermissionState{
			Name:     permission,
			Risk:     definition.risk,
			Access:   access,
			Reviewed: reviewed,
			Askable:  definition.askable,
		})
	}
	return states
}

// validAccess checks an access the user chose for a permission.
func validAccess(permission Permission, access Access) error {
	definition, found := permission.definition()
	if !found {
		return fmt.Errorf("unknown permission %s", permission)
	}
	switch access {
	case AccessAllow, AccessDeny:
		return nil
	case AccessAsk:
		if definition.askable {
			return nil
		}
		return fmt.Errorf("%s is applied when the plugin loads, so it cannot ask each time", permission)
	default:
		return fmt.Errorf("unknown access %q", access)
	}
}
