package domain

import (
	"fmt"
	"strings"
)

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
	TerminalRoleAgent  TerminalRole = "agent"
	TerminalRoleShell  TerminalRole = "shell"
	TerminalRoleSetup  TerminalRole = "setup"
	TerminalRoleScript TerminalRole = "script"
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
	// ProviderIdentifier is the agent of an agent pane; empty means the
	// agent of the task.
	ProviderIdentifier string `json:"providerIdentifier,omitempty"`
	// ShellIdentifier is the shell of a shell pane; empty means the default
	// shell.
	ShellIdentifier string `json:"shellIdentifier,omitempty"`
}

// LayoutTab is a tab of a workspace, holding its own panes or, when FilePath
// is set, an open file and no pane.
type LayoutTab struct {
	ID    string     `json:"id"`
	Title string     `json:"title"`
	Root  LayoutNode `json:"root"`
	// FilePath is the file of a file tab, relative to the workspace folder
	// with forward slashes.
	FilePath string `json:"filePath,omitempty"`
}

// TerminalLayout is the arrangement of the terminals of a task: tabs, each
// splitting its space into panes.
type TerminalLayout struct {
	TaskID      string      `json:"taskId"`
	Tabs        []LayoutTab `json:"tabs"`
	ActiveTabID string      `json:"activeTabId"`
}

// SingleTabLayout is a layout of one tab holding one pane.
func SingleTabLayout(taskID string, title string, pane LayoutNode) TerminalLayout {
	tab := LayoutTab{ID: NewIdentifier(), Title: title, Root: pane}
	return TerminalLayout{TaskID: taskID, Tabs: []LayoutTab{tab}, ActiveTabID: tab.ID}
}

// Validate reports whether every tab holds a valid tree of panes.
func (layout TerminalLayout) Validate() error {
	for _, tab := range layout.Tabs {
		if tab.ID == "" {
			return fmt.Errorf("layout tab without identifier")
		}
		if err := tab.validateContent(); err != nil {
			return err
		}
	}
	return nil
}

func (tab LayoutTab) validateContent() error {
	if tab.FilePath == "" {
		return tab.Root.Validate()
	}
	if tab.Root.Kind != "" {
		return fmt.Errorf("layout file tab %q cannot hold panes", tab.ID)
	}
	return nil
}

// agentTerminalInfix marks the terminals running agents.
const agentTerminalInfix = ":agent"

// AgentTerminalID is the terminal, and pane, identifier of the first agent of
// a task. It stays the same across agent runs so the layout keeps its place.
func AgentTerminalID(taskID string) string {
	return taskID + agentTerminalInfix
}

// NewAgentTerminalID returns the identifier of another agent of a task, such
// as an agent opened in a new tab.
func NewAgentTerminalID(taskID string) string {
	return taskID + agentTerminalInfix + ":" + NewIdentifier()
}

// IsAgentTerminal reports whether the terminal runs an agent of the task.
func IsAgentTerminal(taskID string, terminalID string) bool {
	return taskID != "" && strings.HasPrefix(terminalID, taskID+agentTerminalInfix)
}

// SetupTerminalID is the terminal, and pane, identifier of the setup script
// of a task.
func SetupTerminalID(taskID string) string {
	return taskID + ":setup"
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
