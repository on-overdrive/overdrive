package app

import (
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/services/dock"
)

// badgeSystem is the system whose Dock shows a badge on the application.
const badgeSystem = "darwin"

// dockBadge writes on the icon of the application in the Dock.
type dockBadge struct {
	dock *dock.DockService
}

func (badge dockBadge) Show(count int) error {
	if count == 0 {
		return badge.dock.RemoveBadge()
	}
	return badge.dock.SetBadge(strconv.Itoa(count))
}
