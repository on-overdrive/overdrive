package applicationmenu

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// nativeRoles gives the roles their entry in Wails, with its action and its
// usual shortcut.
var nativeRoles = map[Role]application.Role{
	RoleServices:        application.ServicesMenu,
	RoleAbout:           application.About,
	RoleHide:            application.Hide,
	RoleHideOthers:      application.HideOthers,
	RoleShowAll:         application.ShowAll,
	RoleQuit:            application.Quit,
	RoleCloseWindow:     application.CloseWindow,
	RoleUndo:            application.Undo,
	RoleRedo:            application.Redo,
	RoleCut:             application.Cut,
	RoleCopy:            application.Copy,
	RolePaste:           application.Paste,
	RoleDelete:          application.Delete,
	RoleSelectAll:       application.SelectAll,
	RoleReload:          application.Reload,
	RoleFullScreen:      application.ToggleFullscreen,
	RoleMinimize:        application.Minimise,
	RoleZoom:            application.Zoom,
	RoleBringAllToFront: application.BringAllToFront,
}

// SystemMenuBar is the menu bar of macOS. Windows and Linux would draw the
// menus in the window, whose title bar has its own buttons.
type SystemMenuBar struct {
	root *application.Menu
	// commands are the drawn entries that run a command, in order.
	commands []*application.MenuItem
}

// Supported tells whether the system has a menu bar outside the windows.
func (menuBar *SystemMenuBar) Supported() bool {
	return runtime.GOOS == "darwin"
}

// Replace draws the menus anew.
func (menuBar *SystemMenuBar) Replace(menus []Item, choose func(command string)) {
	if menuBar.root == nil {
		menuBar.root = application.NewMenu()
	}
	menuBar.root.Clear()
	menuBar.commands = nil
	menuBar.root.Append(menuBar.build(menus, choose))
	application.Get().Menu.Set(menuBar.root)
}

// Enable changes what is enabled in the menus last drawn.
func (menuBar *SystemMenuBar) Enable(menus []Item) {
	for index, item := range commandItems(menus) {
		if drawn := menuBar.commands[index]; drawn.Enabled() != item.Enabled {
			drawn.SetEnabled(item.Enabled)
		}
	}
}

func (menuBar *SystemMenuBar) build(items []Item, choose func(command string)) *application.Menu {
	menu := application.NewMenu()
	for _, item := range items {
		menu.Append(application.NewMenuFromItems(menuBar.entry(item, choose)))
	}
	return menu
}

func (menuBar *SystemMenuBar) entry(item Item, choose func(command string)) *application.MenuItem {
	if item.Role == RoleSeparator {
		return application.NewMenuItemSeparator()
	}
	if len(item.Items) > 0 {
		submenu := application.NewSubmenu(item.Label, menuBar.build(item.Items, choose))
		if item.Role == RoleWindowMenu {
			submenu.SetRole(application.WindowMenu)
		}
		return submenu
	}
	if role, native := nativeRoles[item.Role]; native {
		return application.NewRole(role).SetLabel(item.Label)
	}
	entry := application.NewMenuItem(item.Label).SetEnabled(item.Enabled)
	entry.OnClick(func(*application.Context) { choose(item.Command) })
	if accelerator := acceleratorOf(item.Shortcut); accelerator != "" {
		entry.SetAccelerator(accelerator)
	}
	menuBar.commands = append(menuBar.commands, entry)
	return entry
}

// commandItems lists the entries that run a command, in the order drawn.
func commandItems(items []Item) []Item {
	var commands []Item
	for _, item := range items {
		switch {
		case len(item.Items) > 0:
			commands = append(commands, commandItems(item.Items)...)
		case item.Role == "":
			commands = append(commands, item)
		}
	}
	return commands
}
