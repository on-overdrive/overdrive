package domain

import "testing"

func TestLayoutNodeValidate(t *testing.T) {
	pane := LayoutNode{Kind: LayoutNodeKindPane, PaneID: "first"}
	otherPane := LayoutNode{Kind: LayoutNodeKindPane, PaneID: "second"}

	cases := []struct {
		name      string
		node      LayoutNode
		wantError bool
	}{
		{"pane with identifier", pane, false},
		{"pane without identifier", LayoutNode{Kind: LayoutNodeKindPane}, true},
		{"split with matching ratios", LayoutNode{Kind: LayoutNodeKindSplit, Children: []LayoutNode{pane, otherPane}, Ratios: []float64{0.5, 0.5}}, false},
		{"split with missing ratio", LayoutNode{Kind: LayoutNodeKindSplit, Children: []LayoutNode{pane, otherPane}, Ratios: []float64{1}}, true},
		{"split with one child", LayoutNode{Kind: LayoutNodeKindSplit, Children: []LayoutNode{pane}, Ratios: []float64{1}}, true},
		{"unknown kind", LayoutNode{Kind: "tab"}, true},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.node.Validate()
			if (err != nil) != testCase.wantError {
				t.Fatalf("Validate() error = %v, want error %v", err, testCase.wantError)
			}
		})
	}
}

func TestTaskStatusNeedsAttention(t *testing.T) {
	attention := map[TaskStatus]bool{
		TaskStatusCreating:        false,
		TaskStatusIdle:            false,
		TaskStatusRunning:         false,
		TaskStatusWaitingForInput: true,
		TaskStatusCompleted:       true,
		TaskStatusFailed:          true,
	}
	for status, expected := range attention {
		if status.NeedsAttention() != expected {
			t.Errorf("%s.NeedsAttention() = %v, want %v", status, !expected, expected)
		}
	}
}

func TestLayoutWithAFileTabIsValid(t *testing.T) {
	layout := TerminalLayout{TaskID: "task", Tabs: []LayoutTab{{ID: "tab", Title: "main.go", FilePath: "src/main.go"}}}
	if err := layout.Validate(); err != nil {
		t.Fatalf("expected a file tab to be valid, got %v", err)
	}
}

func TestFileTabWithPanesIsInvalid(t *testing.T) {
	pane := LayoutNode{Kind: LayoutNodeKindPane, PaneID: "pane"}
	layout := TerminalLayout{TaskID: "task", Tabs: []LayoutTab{{ID: "tab", FilePath: "a.go", Root: pane}}}
	if layout.Validate() == nil {
		t.Fatal("expected a file tab holding panes to be invalid")
	}
}
