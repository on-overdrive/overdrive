package tasks

import (
	"runtime"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

// agentPaneRatio is the share of the agent pane above the setup pane.
const agentPaneRatio = 0.7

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
	return domain.TerminalLayout{
		TaskID: taskID,
		Root:   domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: domain.NewIdentifier(), Role: domain.TerminalRoleShell},
	}
}

// setupLayout shows the setup script under the agent.
func setupLayout(taskID string) domain.TerminalLayout {
	return domain.TerminalLayout{
		TaskID: taskID,
		Root: domain.LayoutNode{
			Kind:      domain.LayoutNodeKindSplit,
			Direction: domain.SplitDirectionVertical,
			Ratios:    []float64{agentPaneRatio, 1 - agentPaneRatio},
			Children: []domain.LayoutNode{
				{Kind: domain.LayoutNodeKindPane, PaneID: domain.AgentTerminalID(taskID), Role: domain.TerminalRoleAgent},
				{Kind: domain.LayoutNodeKindPane, PaneID: domain.SetupTerminalID(taskID), Role: domain.TerminalRoleSetup},
			},
		},
	}
}
