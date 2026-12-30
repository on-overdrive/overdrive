package conversations

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

// Limits of the menu an agent shows at the end of its terminal.
const (
	// menuLinesRead is how far back from the end the menu is looked for.
	menuLinesRead = 60
	// menuQuestionLines bounds the question read above the options.
	menuQuestionLines = 5
	// menuFooterLines and menuFooterLength bound what the menu prints below
	// its options, a hint such as "enter to confirm · esc to cancel": more
	// means the agent went on, and the menu is only an old frame.
	menuFooterLines  = 4
	menuFooterLength = 300
	downKey          = "\x1b[B"
	escapeCharacter  = 0x1b
	// finalByteFirst and finalByteLast bound the byte that ends a control sequence.
	finalByteFirst = 0x40
	finalByteLast  = 0x7e
)

var (
	// menuOption reads an option, "❯ 2. Yes, manually approve edits", the
	// arrow marking the selected one.
	menuOption = regexp.MustCompile(`^\s*(❯\s*)?(\d+)\.\s*(\S.*?)\s*$`)
	// menuCheckbox marks the options of a menu with several choices, which
	// Enter does not answer.
	menuCheckbox = regexp.MustCompile(`^\[[ x✓✔]\]|^[☐☒✓✔]`)
	// menuSeparator is a rule the agent draws around a menu.
	menuSeparator = regexp.MustCompile(`^[\s─━╌┄-]+$`)
)

// TerminalMenu is a menu an agent shows in its terminal and waits on, such as
// the approval of a plan or a model switch, that the chat answers in its place.
type TerminalMenu struct {
	// Question is what the agent asks, as written above the options.
	Question string               `json:"question"`
	Options  []TerminalMenuOption `json:"options"`
	// Selected is the option the arrow of the menu is on.
	Selected int `json:"selected"`
	// AsksPermission tells that the agent asks for a permission while its
	// prompt stays open: every answer is an option, answered by its own keys.
	AsksPermission bool `json:"asksPermission"`
}

// TerminalMenuOption is an answer of a terminal menu, with the hint printed
// below it.
type TerminalMenuOption struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
	// keys answer the option at once, when the menu has no arrow to move.
	keys string
}

// asksInTerminal reads the menu at the end of what the terminal of the agent
// shows, if it waits on one.
func (service *Service) asksInTerminal(terminalID string) *TerminalMenu {
	output, _, err := service.terminals.Output(terminalID)
	if err != nil {
		return nil
	}
	if request := permissionBandOf(output); request != nil {
		return request
	}
	return terminalMenuOf(shownText(output))
}

// shownText is the text of the output of a terminal. The cursor moves that
// skip forward along a line, which a program may draw in place of spaces,
// are read as the spaces they leave.
func shownText(output []byte) string {
	return terminaltext.Plain(withSkipsAsSpaces(output))
}

// withSkipsAsSpaces writes spaces in place of the moves forward of the
// cursor within a line: by some columns, to a column, or to a position.
func withSkipsAsSpaces(output []byte) []byte {
	result := make([]byte, 0, len(output))
	column := 0
	for index := 0; index < len(output); {
		character := output[index]
		switch {
		case character == escapeCharacter && index+1 < len(output) && output[index+1] == '[':
			end := index + 2
			for end < len(output) && (output[end] < finalByteFirst || output[end] > finalByteLast) {
				end++
			}
			if end >= len(output) {
				return append(result, output[index:]...)
			}
			target := skipTarget(string(output[index+2:end]), output[end], column)
			if target > column {
				result = append(result, strings.Repeat(" ", target-column)...)
				column = target
			} else {
				result = append(result, output[index:end+1]...)
			}
			index = end + 1
		case character == '\r' || character == '\n':
			column = 0
			result = append(result, character)
			index++
		default:
			_, size := utf8.DecodeRune(output[index:])
			if character >= ' ' {
				column++
			}
			result = append(result, output[index:index+size]...)
			index += size
		}
	}
	return result
}

// skipTarget is the column a control sequence moves the cursor to along its
// line, or the column it is on when it does not move it forward.
func skipTarget(parameters string, final byte, column int) int {
	numbers := strings.Split(parameters, ";")
	number := func(position int, fallback int) int {
		if position >= len(numbers) {
			return fallback
		}
		value, err := strconv.Atoi(numbers[position])
		if err != nil || value < 1 {
			return fallback
		}
		return value
	}
	switch final {
	case 'C':
		return column + number(0, 1)
	case 'G':
		return number(0, 1) - 1
	case 'H', 'f':
		return number(1, 1) - 1
	}
	return column
}

// terminalMenuOf reads the menu that ends the text a terminal shows.
func terminalMenuOf(shown string) *TerminalMenu {
	// The arrow of a prompt or a menu is followed by a no-break space.
	shown = strings.ReplaceAll(shown, "\u00a0", " ")
	lines := strings.Split(strings.TrimRight(shown, "\n"), "\n")
	if len(lines) > menuLinesRead {
		lines = lines[len(lines)-menuLinesRead:]
	}
	selectedLine := -1
	for index := len(lines) - 1; index >= 0; index-- {
		if match := menuOption.FindStringSubmatch(lines[index]); match != nil && match[1] != "" {
			selectedLine = index
			break
		}
	}
	if selectedLine < 0 {
		return nil
	}
	first := firstOptionLine(lines, selectedLine)
	if first < 0 {
		return nil
	}
	menu, end := readOptions(lines, first)
	if menu == nil || end <= selectedLine || !isFooter(lines[end:]) {
		return nil
	}
	menu.Question = questionAbove(lines, first)
	return menu
}

// firstOptionLine finds the first option of the menu whose selected option
// is on the given line. The hints below the options may have lost their
// indentation, drawn as cursor moves: any line but a blank one may be one.
func firstOptionLine(lines []string, selectedLine int) int {
	for index := selectedLine; index >= 0 && selectedLine-index <= menuLinesRead/4; index-- {
		line := lines[index]
		if strings.TrimSpace(line) == "" {
			return -1
		}
		if match := menuOption.FindStringSubmatch(line); match != nil && match[2] == "1" {
			return index
		}
	}
	return -1
}

// readOptions reads the options from the first one down, and returns the
// line after them.
func readOptions(lines []string, first int) (*TerminalMenu, int) {
	menu := &TerminalMenu{Selected: -1}
	index := first
	for ; index < len(lines); index++ {
		line := lines[index]
		match := menuOption.FindStringSubmatch(line)
		if match != nil {
			number, _ := strconv.Atoi(match[2])
			if number != len(menu.Options)+1 || menuCheckbox.MatchString(match[3]) {
				return nil, 0
			}
			if match[1] != "" {
				menu.Selected = len(menu.Options)
			}
			menu.Options = append(menu.Options, TerminalMenuOption{Label: match[3]})
			continue
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		last := &menu.Options[len(menu.Options)-1]
		last.Detail = strings.TrimSpace(last.Detail + " " + strings.TrimSpace(line))
	}
	if len(menu.Options) < 2 || menu.Selected < 0 {
		return nil, 0
	}
	return menu, index
}

// isFooter tells whether what follows the options is only the hint of the
// menu, not what the agent printed since.
func isFooter(lines []string) bool {
	count, length := 0, 0
	for _, line := range lines {
		text := strings.TrimSpace(line)
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "❯") || strings.HasPrefix(text, ">") {
			return false
		}
		count++
		length += len([]rune(text))
	}
	return count <= menuFooterLines && length <= menuFooterLength
}

// questionAbove reads the question over the options: the paragraphs up to
// the one that asks, or a rule.
func questionAbove(lines []string, first int) string {
	collected := []string{}
	asked := false
	for index := first - 1; index >= 0 && len(collected) < menuQuestionLines; index-- {
		text := strings.TrimSpace(lines[index])
		if menuSeparator.MatchString(lines[index]) && text != "" {
			break
		}
		if text == "" {
			if asked {
				break
			}
			continue
		}
		collected = append([]string{text}, collected...)
		if strings.HasSuffix(text, "?") {
			asked = true
		}
	}
	return strings.Join(collected, "\n")
}

// AnswerTerminalMenu chooses an option of the menu the agent shows in its
// terminal: the arrows move to it, and Enter answers, unless it has its own keys.
// The question is the one the user read: another may have taken its place.
func (service *Service) AnswerTerminalMenu(taskID string, terminalID string, question string, option int) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	menu := service.asksInTerminal(terminalID)
	if menu == nil || menu.Question != question {
		return failures.New(failures.KindConflict, "the agent no longer asks in its terminal")
	}
	if option < 0 || option >= len(menu.Options) {
		return failures.New(failures.KindInvalidInput, "the menu has no such option")
	}
	if keys := menu.Options[option].keys; keys != "" {
		return service.terminals.Write(terminalID, keys)
	}
	moves := strings.Repeat(downKey, max(option-menu.Selected, 0)) + strings.Repeat(upKey, max(menu.Selected-option, 0))
	return service.terminals.Write(terminalID, moves+enterKey)
}
