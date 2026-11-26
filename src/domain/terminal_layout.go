package domain

import "fmt"

// LayoutNodeKind tells whether a layout node splits the space or shows a
// terminal.
type LayoutNodeKind string

// Layout node kinds.
const (
	LayoutNodeKindSplit LayoutNodeKind = "split"
	LayoutNodeKindPane  LayoutNodeKind = "pane"
)

// SplitDirection tells how a split arranges its children.
type SplitDirection string

// Split directions: horizontal places children side by side, vertical stacks
// them.
const (
	SplitDirectionHorizontal SplitDirection = "horizontal"
	SplitDirectionVertical   SplitDirection = "vertical"
)

// TerminalRole tells what runs in a pane.
type TerminalRole string

// Terminal roles.
const (
	TerminalRoleAgent TerminalRole = "agent"
	TerminalRoleShell TerminalRole = "shell"
	TerminalRoleSetup TerminalRole = "setup"
)

// LayoutNode is a node of the tree of terminal panes of a task.
type LayoutNode struct {
	Kind      LayoutNodeKind `json:"kind"`
	Direction SplitDirection `json:"direction,omitempty"`
	// Ratios holds the share of each child, summing to one.
	Ratios   []float64    `json:"ratios,omitempty"`
	Children []LayoutNode `json:"children,omitempty"`
	PaneID   string       `json:"paneId,omitempty"`
	Role     TerminalRole `json:"role,omitempty"`
}

// TerminalLayout is the arrangement of the terminal panes of a task.
type TerminalLayout struct {
	TaskID string     `json:"taskId"`
	Root   LayoutNode `json:"root"`
}

// DefaultTerminalLayout shows only the agent terminal.
func DefaultTerminalLayout(taskID string) TerminalLayout {
	return TerminalLayout{
		TaskID: taskID,
		Root:   LayoutNode{Kind: LayoutNodeKindPane, PaneID: NewIdentifier(), Role: TerminalRoleAgent},
	}
}

// Validate reports whether every split has as many ratios as children and
// every pane has an identifier.
func (node LayoutNode) Validate() error {
	switch node.Kind {
	case LayoutNodeKindPane:
		if node.PaneID == "" {
			return fmt.Errorf("layout pane without identifier")
		}
		return nil
	case LayoutNodeKindSplit:
		if len(node.Children) < 2 || len(node.Ratios) != len(node.Children) {
			return fmt.Errorf("layout split needs at least two children and one ratio per child")
		}
		for _, child := range node.Children {
			if err := child.Validate(); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown layout node kind %q", node.Kind)
	}
}
