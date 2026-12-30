// Package applicationmenu fills the menu bar of macOS with the commands of the
// application, next to the entries every application has.
package applicationmenu

// Role names an entry macOS runs itself, or a menu it completes.
type Role string

// The roles of the entries; an entry without a role runs a command.
const (
	RoleSeparator       Role = "separator"
	RoleServices        Role = "services"
	RoleWindowMenu      Role = "windowMenu"
	RoleAbout           Role = "about"
	RoleHide            Role = "hide"
	RoleHideOthers      Role = "hideOthers"
	RoleShowAll         Role = "showAll"
	RoleQuit            Role = "quit"
	RoleCloseWindow     Role = "closeWindow"
	RoleUndo            Role = "undo"
	RoleRedo            Role = "redo"
	RoleCut             Role = "cut"
	RoleCopy            Role = "copy"
	RolePaste           Role = "paste"
	RoleDelete          Role = "delete"
	RoleSelectAll       Role = "selectAll"
	RoleReload          Role = "reload"
	RoleFullScreen      Role = "fullScreen"
	RoleMinimize        Role = "minimize"
	RoleZoom            Role = "zoom"
	RoleBringAllToFront Role = "bringAllToFront"
)

// Item is an entry of the menu bar, or a menu when it has items.
type Item struct {
	Label string `json:"label"`
	Role  Role   `json:"role"`
	// Command is the command of the interface the entry runs.
	Command string `json:"command"`
	// Shortcut is written as the interface does, such as "Mod+Shift+K".
	Shortcut string `json:"shortcut"`
	Enabled  bool   `json:"enabled"`
	Items    []Item `json:"items"`
}

// sameEntries tells whether two menus differ at most by what is enabled.
func sameEntries(first, second []Item) bool {
	if len(first) != len(second) {
		return false
	}
	for index, item := range first {
		other := second[index]
		if item.Label != other.Label || item.Role != other.Role || item.Command != other.Command ||
			item.Shortcut != other.Shortcut || !sameEntries(item.Items, other.Items) {
			return false
		}
	}
	return true
}
