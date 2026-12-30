package applicationmenu

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type recordingMenuBar struct {
	unsupported       bool
	replaced, enabled int
	choose            func(string)
}

func (menuBar *recordingMenuBar) Supported() bool { return !menuBar.unsupported }

func (menuBar *recordingMenuBar) Replace(_ []Item, choose func(string)) {
	menuBar.replaced++
	menuBar.choose = choose
}

func (menuBar *recordingMenuBar) Enable([]Item) { menuBar.enabled++ }

type recordingPublisher struct{ events []any }

func (publisher *recordingPublisher) Publish(_ string, payload any) {
	publisher.events = append(publisher.events, payload)
}

func fileMenu(shortcut string, enabled bool) []Item {
	return []Item{{Label: "File", Items: []Item{
		{Label: "New agent", Command: "workspace.newAgent", Shortcut: shortcut, Enabled: enabled},
		{Role: RoleSeparator},
		{Label: "Close", Role: RoleCloseWindow},
	}}}
}

func TestShowDrawsTheMenusAgainOnlyWhenTheirEntriesChange(t *testing.T) {
	menuBar := &recordingMenuBar{}
	service := NewService(menuBar, &recordingPublisher{})
	service.Show(fileMenu("Mod+N", true))
	service.Show(fileMenu("Mod+N", false))
	if menuBar.replaced != 1 || menuBar.enabled != 1 {
		t.Errorf("replaced %d times and enabled %d times, want 1 and 1", menuBar.replaced, menuBar.enabled)
	}
	service.Show(fileMenu("Mod+E", false))
	if menuBar.replaced != 2 {
		t.Errorf("a new shortcut should draw the menus again")
	}
}

func TestShowLeavesSystemsWithoutAMenuBarAlone(t *testing.T) {
	menuBar := &recordingMenuBar{unsupported: true}
	NewService(menuBar, &recordingPublisher{}).Show(fileMenu("Mod+N", true))
	if menuBar.replaced != 0 {
		t.Error("nothing should be drawn")
	}
}

func TestAChosenEntryPublishesItsCommand(t *testing.T) {
	menuBar, publisher := &recordingMenuBar{}, &recordingPublisher{}
	NewService(menuBar, publisher).Show(fileMenu("Mod+N", true))
	menuBar.choose("workspace.newAgent")
	want := domain.MenuCommandChosenEvent{Command: "workspace.newAgent"}
	if len(publisher.events) != 1 || publisher.events[0] != want {
		t.Errorf("published %v, want %v", publisher.events, want)
	}
}

func TestEnableReachesTheEntryOfEachCommand(t *testing.T) {
	menuBar := &SystemMenuBar{}
	menu := menuBar.build(fileMenu("Mod+N", true), func(string) {})
	entry := menu.FindByLabel("New agent")
	if entry == nil || entry.GetAccelerator() == "" || !entry.Enabled() {
		t.Fatalf("the entry should be enabled, with its shortcut: %v", entry)
	}
	if menu.FindByRole(application.CloseWindow) == nil {
		t.Error("the entry that closes the window is missing")
	}
	menuBar.Enable(fileMenu("Mod+N", false))
	if entry.Enabled() {
		t.Error("the entry should be disabled")
	}
}

func TestAcceleratorOf(t *testing.T) {
	for shortcut, want := range map[string]string{
		"Mod+K":             "cmd+k",
		"Mod+Alt+ArrowDown": "cmd+alt+down",
		"Control+Shift+Tab": "ctrl+shift+tab",
		"Mod+,":             "cmd+,",
		"F5":                "f5",
		"Mod+É":             "",
		"Mod+MediaPlay":     "",
		"Hyper+K":           "",
		"":                  "",
	} {
		if got := acceleratorOf(shortcut); got != want {
			t.Errorf("acceleratorOf(%q) = %q, want %q", shortcut, got, want)
		}
	}
}
