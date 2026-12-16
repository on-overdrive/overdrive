package layouts

import (
	"slices"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Terminals tells which terminals exist; the terminals feature implements it.
type Terminals interface {
	// Exists reports whether a terminal runs, or ended with its output kept.
	Exists(terminalID string) bool
}

// withoutLostScripts removes the panes of the scripts and project runs whose
// terminal is gone, as after the application quit: nothing starts them again,
// so they would stay empty. An agent or a shell starts again in its pane.
func withoutLostScripts(layout domain.TerminalLayout, terminals Terminals) domain.TerminalLayout {
	kept := make([]domain.LayoutTab, 0, len(layout.Tabs))
	activeTabID := layout.ActiveTabID
	for _, tab := range layout.Tabs {
		if tab.FilePath == "" {
			root, remains := keepPanes(tab.Root, func(pane domain.LayoutNode) bool {
				return pane.Role != domain.TerminalRoleScript || terminals.Exists(pane.PaneID)
			})
			if !remains {
				// The tab before it shows, as when the user closes it.
				if tab.ID == activeTabID {
					activeTabID = ""
					if len(kept) > 0 {
						activeTabID = kept[len(kept)-1].ID
					}
				}
				continue
			}
			tab.Root = root
		}
		kept = append(kept, tab)
	}
	if activeTabID == "" && len(kept) > 0 {
		activeTabID = kept[0].ID
	}
	layout.Tabs = kept
	layout.ActiveTabID = activeTabID
	return layout
}

// keepPanes returns the tree with the panes to keep, and whether any remains.
// A split left with one child is replaced by that child.
func keepPanes(node domain.LayoutNode, keep func(pane domain.LayoutNode) bool) (domain.LayoutNode, bool) {
	if node.Kind == domain.LayoutNodeKindPane {
		return node, keep(node)
	}
	children := []domain.LayoutNode{}
	ratios := []float64{}
	total := 0.0
	for index, child := range node.Children {
		if remaining, remains := keepPanes(child, keep); remains {
			children = append(children, remaining)
			ratios = append(ratios, node.Ratios[index])
			total += node.Ratios[index]
		}
	}
	switch {
	case len(children) == 0:
		return domain.LayoutNode{}, false
	case len(children) == 1:
		return children[0], true
	case len(children) == len(node.Children):
		ratios = slices.Clone(node.Ratios)
	case total > 0:
		for index := range ratios {
			ratios[index] /= total
		}
	}
	node.Children = children
	node.Ratios = ratios
	return node, true
}
