package applicationmenu

import "strings"

// modifierNames gives the modifiers of the interface their name in Wails.
var modifierNames = map[string]string{
	"Mod":     "cmd",
	"Control": "ctrl",
	"Alt":     "alt",
	"Shift":   "shift",
}

// keyNames gives the keys with a name in the browser their name in Wails.
var keyNames = map[string]string{
	"ArrowLeft":  "left",
	"ArrowRight": "right",
	"ArrowUp":    "up",
	"ArrowDown":  "down",
	"Enter":      "enter",
	"Escape":     "escape",
	"Tab":        "tab",
	" ":          "space",
	"Backspace":  "backspace",
	"F1":         "f1", "F2": "f2", "F3": "f3", "F4": "f4", "F5": "f5", "F6": "f6",
	"F7": "f7", "F8": "f8", "F9": "f9", "F10": "f10", "F11": "f11", "F12": "f12",
}

// acceleratorOf writes a shortcut of the interface as Wails reads it. It is
// empty for a key a menu cannot show: the shortcut still works in the page.
func acceleratorOf(shortcut string) string {
	parts := strings.Split(shortcut, "+")
	last := len(parts) - 1
	for index, modifier := range parts[:last] {
		name, known := modifierNames[modifier]
		if !known {
			return ""
		}
		parts[index] = name
	}
	key := parts[last]
	if name, named := keyNames[key]; named {
		parts[last] = name
	} else if len(key) == 1 && key[0] > ' ' && key[0] <= '~' {
		parts[last] = strings.ToLower(key)
	} else {
		return ""
	}
	return strings.Join(parts, "+")
}
