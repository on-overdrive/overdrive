package conversations

import "testing"

const planMenu = `╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 1. Read the files
 2. Write the plan
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌

 Would you like to proceed?

 ❯ 1. Yes, and use auto mode
   2. Yes, manually approve edits
   3. Tell Claude what to change
      shift+tab to approve with this feedback

 ctrl+g to edit in VS Code · ~/.claude/plans/plan.md
`

const modelSwitchMenu = ` Switch model?
 Your next response will be slower and use more tokens

 This conversation is cached for the current model. Switching to Sonnet 5.5 means the full history gets re-read.

 ❯ 1. Yes, switch to Sonnet 5.5
   2. No, go back

 enter to confirm · esc to cancel
`

func TestTerminalMenuOf(t *testing.T) {
	cases := []struct {
		name     string
		shown    string
		question string
		labels   []string
		detail   string
		selected int
	}{
		{"a plan", planMenu, "Would you like to proceed?", []string{"Yes, and use auto mode", "Yes, manually approve edits", "Tell Claude what to change"}, "shift+tab to approve with this feedback", 0},
		{"a model switch", modelSwitchMenu, "Switch model?\nYour next response will be slower and use more tokens\nThis conversation is cached for the current model. Switching to Sonnet 5.5 means the full history gets re-read.", []string{"Yes, switch to Sonnet 5.5", "No, go back"}, "", 0},
		{"drawn without its spaces", "Wouldyouliketoproceed?\n\n❯\u00a01.Yes,andusautomode\n2.Yes,manuallyapproveedits\n3.TellClaudewhattochange\nshift+tabtoapprovewiththisfeedback\n\nctrl+gtoeditinVSCode\n", "Wouldyouliketoproceed?", []string{"Yes,andusautomode", "Yes,manuallyapproveedits", "TellClaudewhattochange"}, "shift+tabtoapprovewiththisfeedback", 0},
		{"the arrow moved", " Do you want to proceed?\n   1. Yes\n ❯ 2. No\n\n Esc to cancel\n", "Do you want to proceed?", []string{"Yes", "No"}, "", 1},
		{"an answered menu", modelSwitchMenu + "\n Set model to Sonnet 5.5\n\n────────\n❯ \n────────\n  ? for shortcuts\n", "", nil, "", 0},
		{"a numbered list of the agent", " Here is the plan:\n 1. Read\n 2. Write\n\n────────\n❯ \n", "", nil, "", 0},
		{"several choices", " Which ones?\n ❯ 1. [ ] Go\n   2. [ ] Rust\n\n Enter to submit\n", "", nil, "", 0},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			menu := terminalMenuOf(testCase.shown)
			if testCase.labels == nil {
				if menu != nil {
					t.Fatalf("menu = %+v, want none", menu)
				}
				return
			}
			if menu == nil {
				t.Fatal("no menu read")
			}
			if menu.Question != testCase.question || menu.Selected != testCase.selected || len(menu.Options) != len(testCase.labels) {
				t.Fatalf("menu = %+v", menu)
			}
			for index, label := range testCase.labels {
				if menu.Options[index].Label != label {
					t.Fatalf("option %d = %q, want %q", index, menu.Options[index].Label, label)
				}
			}
			if last := menu.Options[len(menu.Options)-1]; last.Detail != testCase.detail {
				t.Fatalf("detail = %q, want %q", last.Detail, testCase.detail)
			}
		})
	}
}

func TestShownTextReadsCursorMovesAsSpaces(t *testing.T) {
	cases := []struct {
		name   string
		output string
		shown  string
	}{
		{"by some columns", "❯\x1b[1C1.\x1b[2CYes", "❯ 1.  Yes"},
		{"to a column", "\x1b[3G1.\x1b[6GYes,\x1b[11Gand", "  1. Yes, and"},
		{"to a position", "\x1b[12;3H2.\x1b[12;6HNo", "  2. No"},
		{"back to the start of a line", "abc\r\x1b[1Gdef", "def"},
		{"colors kept out", "\x1b[1mYes,\x1b[22m\x1b[1Cand", "Yes, and"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := shownText([]byte(testCase.output)); got != testCase.shown {
				t.Fatalf("shown = %q, want %q", got, testCase.shown)
			}
		})
	}
}
