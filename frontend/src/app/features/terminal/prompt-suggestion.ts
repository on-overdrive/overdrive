import type { IBufferCell, IBufferLine, Terminal } from '@xterm/xterm';

/** What starts the prompt of Claude Code, below the rule that opens its field. */
const PROMPT_MARK = '❯';
const RULE = '─';
/** The example of an empty conversation, which takes the place of a suggestion. */
const EXAMPLE = /^Try "/;

/**
 * The next message Claude Code suggests, which it only draws: faint, in its
 * prompt, between two rules. Empty when it suggests none, or when something
 * is typed there.
 */
export function readPromptSuggestion(terminal: Terminal): string {
  const buffer = terminal.buffer.active;
  const lineAt = (row: number) => buffer.getLine(buffer.baseY + row);
  for (let row = terminal.rows - 1; row > 0; row--) {
    if (
      !lineAt(row)?.translateToString().startsWith(PROMPT_MARK) ||
      !lineAt(row - 1)
        ?.translateToString()
        .startsWith(RULE)
    ) {
      continue;
    }
    const parts: string[] = [];
    for (let next = row; next < terminal.rows; next++) {
      const line = lineAt(next);
      if (!line || line.translateToString().startsWith(RULE)) {
        break;
      }
      const text = faintText(line, next === row);
      if (text === undefined) {
        return '';
      }
      parts.push(text);
    }
    const suggestion = parts.filter(Boolean).join(' ');
    return EXAMPLE.test(suggestion) ? '' : suggestion;
  }
  return '';
}

/**
 * The text of a line of the prompt, or undefined when some of it is typed
 * rather than faint. The cursor may cover the first character of the prompt.
 */
function faintText(line: IBufferLine, first: boolean): string | undefined {
  let cell: IBufferCell | undefined;
  let faint = false;
  let text = '';
  for (let column = first ? PROMPT_MARK.length : 0; column < line.length; column++) {
    cell = line.getCell(column, cell);
    const characters = cell?.getChars() ?? '';
    if (characters.trim() !== '') {
      const underCursor = first && text.trim() === '' && !!cell?.isInverse();
      if (!cell?.isDim() && !underCursor) {
        return undefined;
      }
      faint ||= !!cell?.isDim();
    }
    // The second half of a wide character holds nothing.
    text += cell?.getWidth() === 0 ? '' : characters || ' ';
  }
  return faint ? text.trim() : '';
}
