package conversations

import (
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	// workingFrame, blockedSite and allowedSite are what Claude Code 2.1.358
	// draws one after the other, recorded on macOS, with shorter rules: the
	// band takes the place of its spinner, then is written over.
	workingFrame = "⏺ Done.\r\r\n\r\r\n✢ Undulating…\r\r\n\r\r\n" +
		"──────────\r\r\n❯\u00a0\r\r\n──────────\r\r\n  esc to interrupt\r\r\n\x1b[3G\x1b[3A"
	blockedSite = "\x1b[3B\r\x1b[K\x1b[6A\x1b[38;2;168;168;168m✻ \x1b[3GCooked for 2s\x1b[m\x1b[K\r\r\n\r\n" +
		"\x1b[38;2;168;168;168m╭ \x1b[3G\x1b[38;2;255;193;7mAllow api.github.com in the sandbox?\x1b[m\x1b[K\r\r\n" +
		"\x1b[38;2;168;168;168m╰ \x1b[3Gctrl+x y always · \x1b[21Gctrl+x o this session · \x1b[45Gctrl+x d deny · " +
		"\x1b[61G\x1b]8;id=a;https://code.claude.com/docs/en/sandboxing\x07https://code.claude.com/docs/en/sandboxing\x1b]8;;\x07\r\r\n" +
		"\x1b[m\x1b[K\r\r\n──────────\r\r\n\x1b[m❯\u00a0\r\r\n──────────\x1b[m\r\r\n  ? for shortcuts\x1b[K\r\r\n\x1b[3G\x1b[3A"
	allowedSite = "\x1b[3B\r\x1b[7A✶ \x1b[3GUnraveling…\x1b[m\x1b[K\r\r\n  ⎿ \x1b[5G\u00a0Tip: use /statusline\x1b[m\x1b[K\r\x1b[3B❯\u00a0\x1b[K"
)

func TestPermissionBandOf(t *testing.T) {
	answers := []string{"always", "this session", "deny"}
	cases := []struct {
		name     string
		output   string
		question string
		labels   []string
	}{
		{"asked", workingFrame + blockedSite, "Allow api.github.com in the sandbox?", answers},
		{"answered", workingFrame + blockedSite + allowedSite, "", nil},
		{"asked under a tool, with the reply going on", "⏺ Bash(curl)\r\n  ╭ Allow a.com in the sandbox?\r\n  ╰ ctrl+x y always · ctrl+x d deny\r\n\r\n⏺ It was blocked.\r\n\r\n❯ \r\n", "Allow a.com in the sandbox?", []string{"always", "deny"}},
		{"wrapped in a narrow terminal", "╭ Allow a.com in the\r\n│ sandbox?\r\n╰ ctrl+x y always · ctrl+x o this\r\n  session · ctrl+x d deny\r\n\r\n", "Allow a.com in the sandbox?", answers},
		{"the last of two", "╭ Allow a.com in the sandbox?\r\n╰ ctrl+x y always · ctrl+x d deny\r\n\r\n╭ Allow b.com in the sandbox?\r\n╰ ctrl+x y always · ctrl+x d deny\r\n", "Allow b.com in the sandbox?", []string{"always", "deny"}},
		{"a box without answers", "╭ Welcome\r\n╰ ctrl+o to expand · ctrl+x r to report\r\n", "", nil},
		{"quoted by the agent", "⏺ Press ctrl+x y always · ctrl+x d deny\r\n╰ done\r\n", "", nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			band := permissionBandOf([]byte(testCase.output))
			if testCase.labels == nil {
				if band != nil {
					t.Fatalf("band = %+v, want none", band)
				}
				return
			}
			if band == nil {
				t.Fatal("no band read")
			}
			labels := []string{}
			for _, option := range band.Options {
				labels = append(labels, option.Label)
			}
			if band.Question != testCase.question || !slices.Equal(labels, testCase.labels) || !band.AsksPermission {
				t.Fatalf("band = %+v", band)
			}
		})
	}
}

func TestAnswerTerminalMenuTypesTheKeysOfABand(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	terminal := &rewindTerminal{printed: workingFrame + blockedSite}
	service := NewService(fakeSessions{}, fakeTranscripts{}, terminal, fakeWorktrees{}, nil)
	if err := service.AnswerTerminalMenu("task", terminalID, "Allow another.com in the sandbox?", 0); err == nil {
		t.Fatal("answered a question that took the place of the one read")
	}
	if len(terminal.writes) != 0 {
		t.Fatalf("typed %q", terminal.writes)
	}
	if err := service.AnswerTerminalMenu("task", terminalID, "Allow api.github.com in the sandbox?", 1); err != nil {
		t.Fatal(err)
	}
	if typed := strings.Join(terminal.writes, ""); typed != "\x18o" {
		t.Fatalf("typed %q", typed)
	}
}
