package layouts

import (
	"reflect"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

// existingTerminals are the terminals that still exist.
type existingTerminals map[string]bool

func (terminals existingTerminals) Exists(terminalID string) bool {
	return terminals[terminalID]
}

func pane(identifier string, role domain.TerminalRole) domain.LayoutNode {
	return domain.LayoutNode{Kind: domain.LayoutNodeKindPane, PaneID: identifier, Role: role}
}

func split(ratios []float64, children ...domain.LayoutNode) domain.LayoutNode {
	return domain.LayoutNode{
		Kind: domain.LayoutNodeKindSplit, Direction: domain.SplitDirectionHorizontal, Ratios: ratios, Children: children,
	}
}

func TestWithoutLostScripts(t *testing.T) {
	agent := pane("agent", domain.TerminalRoleAgent)
	shell := pane("shell", domain.TerminalRoleShell)
	run := pane("run", domain.TerminalRoleScript)
	agentTab := domain.LayoutTab{ID: "agent-tab", Title: "Agent", Root: agent}
	runTab := domain.LayoutTab{ID: "run-tab", Title: "Run", Root: run}
	fileTab := domain.LayoutTab{ID: "file-tab", Title: "main.go", FilePath: "main.go"}

	tests := []struct {
		name       string
		tabs       []domain.LayoutTab
		active     string
		terminals  existingTerminals
		want       []domain.LayoutTab
		wantActive string
	}{
		{
			name: "a lost run leaves, the tab before it shows",
			tabs: []domain.LayoutTab{agentTab, fileTab, runTab}, active: "run-tab",
			want: []domain.LayoutTab{agentTab, fileTab}, wantActive: "file-tab",
		},
		{
			name: "a lost run before every tab leaves, the next one shows",
			tabs: []domain.LayoutTab{runTab, agentTab}, active: "run-tab",
			want: []domain.LayoutTab{agentTab}, wantActive: "agent-tab",
		},
		{
			name: "a run whose terminal exists stays",
			tabs: []domain.LayoutTab{agentTab, runTab}, active: "run-tab", terminals: existingTerminals{"run": true},
			want: []domain.LayoutTab{agentTab, runTab}, wantActive: "run-tab",
		},
		{
			name: "the only tab leaves",
			tabs: []domain.LayoutTab{runTab}, active: "run-tab",
			want: []domain.LayoutTab{}, wantActive: "",
		},
		{
			name: "a split of two becomes its other pane",
			tabs: []domain.LayoutTab{{ID: "split", Root: split([]float64{0.5, 0.5}, agent, run)}}, active: "split",
			want: []domain.LayoutTab{{ID: "split", Root: agent}}, wantActive: "split",
		},
		{
			name: "a larger split shares the room again",
			tabs: []domain.LayoutTab{{ID: "split", Root: split([]float64{0.25, 0.5, 0.25}, agent, run, shell)}}, active: "split",
			want: []domain.LayoutTab{{ID: "split", Root: split([]float64{0.5, 0.5}, agent, shell)}}, wantActive: "split",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			layout := withoutLostScripts(domain.TerminalLayout{TaskID: "task", Tabs: test.tabs, ActiveTabID: test.active}, test.terminals)
			if !reflect.DeepEqual(layout.Tabs, test.want) || layout.ActiveTabID != test.wantActive {
				t.Fatalf("withoutLostScripts() = %+v", layout)
			}
		})
	}
}
