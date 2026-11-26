package tasks

import (
	"runtime"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

// setupCommand runs the script through the user's login shell, so it finds
// the same tools as in a terminal.
func setupCommand(script string) []string {
	if runtime.GOOS == "windows" {
		return []string{executablelookup.DefaultShell(), "-NoLogo", "-Command", script}
	}
	return []string{executablelookup.DefaultShell(), "-l", "-c", script}
}

// shellLayout shows one shell, for a main workspace without an agent yet.
func shellLayout(taskID string) domain.TerminalLayout {
	return domain.SingleTabLayout(taskID, "Terminal",
		domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: domain.NewIdentifier(), Role: domain.TerminalRoleShell})
}

// setupLayout shows the agent in a first tab and the setup script in a
// second one.
func setupLayout(taskID string) domain.TerminalLayout {
	layout := domain.SingleTabLayout(taskID, "Agent",
		domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: domain.AgentTerminalID(taskID), Role: domain.TerminalRoleAgent})
	layout.Tabs = append(layout.Tabs, domain.LayoutTab{
		ID:    domain.NewIdentifier(),
		Title: "Setup",
		Root:  domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: domain.SetupTerminalID(taskID), Role: domain.TerminalRoleSetup},
	})
	return layout
}
