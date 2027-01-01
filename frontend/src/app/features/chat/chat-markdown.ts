/** An item of a list, with how deep it is nested and, numbered, its number. */
export interface ListItem {
  text: string;
  depth: number;
  ordered: boolean;
  number?: number;
}

/** How a column of a table aligns its cells. */
export type ColumnAlignment = 'left' | 'center' | 'right' | '';

/** A block of a Markdown message: a paragraph, a heading, a list, a table or code. */
export type MarkdownBlock =
  | { kind: 'paragraph'; text: string }
  | { kind: 'heading'; text: string; level: number }
  | { kind: 'list'; ordered: boolean; items: ListItem[] }
  | { kind: 'table'; header: string[]; alignments: ColumnAlignment[]; rows: string[][] }
  /** Unfinished until its fence closes, as at the end of an answer being written. */
  | { kind: 'code'; language: string; text: string; unfinished?: true }
  | { kind: 'quote'; text: string };

const FENCE = /^\s*(```|~~~)\s*([\w+#.-]*)\s*$/;
const HEADING = /^(#{1,6})\s+(.*)$/;
const LIST_ITEM = /^(\s*)(?:([-*+])|(\d+)[.)])\s+(.*)$/;
const QUOTE = /^\s*>\s?(.*)$/;
const TABLE_ROW = /^\s*\|.*\|\s*$/;
const TABLE_DELIMITER = /^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$/;

/** The cells of a table row, split on the pipes no backslash escapes. */
function cellsOf(line: string): string[] {
  const inner = line.trim().replace(/^\|/, '').replace(/\|$/, '');
  return inner.split(/(?<!\\)\|/).map((cell) => cell.trim().replace(/\\\|/g, '|'));
}

function alignmentOf(cell: string): ColumnAlignment {
  const [left, right] = [cell.startsWith(':'), cell.endsWith(':')];
  return left && right ? 'center' : right ? 'right' : left ? 'left' : '';
}

/** The width of the indentation of a line, a tab counting as four spaces. */
function indentOf(spaces: string): number {
  return spaces.replace(/\t/g, '    ').length;
}

/**
 * Splits the Markdown an agent writes into blocks, rendered through
 * bindings rather than as HTML. Inline formats stay in the text, for
 * `parseInlineMarkdown`. An unclosed code fence runs to the end, as an
 * answer still being written has one.
 */
export function parseMarkdownBlocks(source: string): MarkdownBlock[] {
  const blocks: MarkdownBlock[] = [];
  const lines = source.replace(/\r\n/g, '\n').split('\n');
  let paragraph: string[] = [];
  const flushParagraph = () => {
    if (paragraph.length > 0) {
      blocks.push({ kind: 'paragraph', text: paragraph.join('\n') });
      paragraph = [];
    }
  };

  for (let index = 0; index < lines.length; index++) {
    const line = lines[index];
    const fence = FENCE.exec(line);
    if (fence) {
      flushParagraph();
      const code: string[] = [];
      index++;
      while (index < lines.length && !lines[index].trim().startsWith(fence[1])) {
        code.push(lines[index]);
        index++;
      }
      const block = { kind: 'code', language: fence[2], text: code.join('\n') } as const;
      blocks.push(index < lines.length ? block : { ...block, unfinished: true });
      continue;
    }
    const heading = HEADING.exec(line);
    if (heading) {
      flushParagraph();
      blocks.push({ kind: 'heading', level: heading[1].length, text: heading[2].trim() });
      continue;
    }
    const first = LIST_ITEM.exec(line);
    if (first) {
      flushParagraph();
      const ordered = first[3] !== undefined;
      const items: ListItem[] = [];
      // The indentations of the levels open, the outermost first.
      const levels = [indentOf(first[1])];
      // A nested item of any kind belongs to the list; at its own level, one
      // of the other kind starts another list.
      const belongs = (item: RegExpExecArray) =>
        indentOf(item[1]) > levels[0] || (item[3] !== undefined) === ordered;
      let match: RegExpExecArray | null = first;
      while (match) {
        const indent = indentOf(match[1]);
        while (levels.length > 1 && indent < levels[levels.length - 1]) {
          levels.pop();
        }
        if (indent > levels[levels.length - 1]) {
          levels.push(indent);
        }
        const number = match[3] === undefined ? undefined : Number(match[3]);
        items.push({
          text: match[4],
          depth: levels.length - 1,
          ordered: number !== undefined,
          number,
        });
        match = null;
        while (index + 1 < lines.length) {
          const nextLine = lines[index + 1];
          const next = LIST_ITEM.exec(nextLine);
          if (next) {
            if (belongs(next)) {
              match = next;
              index++;
            }
            break;
          }
          if (!/^\s{2,}\S/.test(nextLine)) {
            break;
          }
          // An indented line continues the item above it.
          items[items.length - 1].text += ' ' + nextLine.trim();
          index++;
        }
      }
      blocks.push({ kind: 'list', ordered, items });
      continue;
    }
    if (TABLE_ROW.test(line) && TABLE_DELIMITER.test(lines[index + 1] ?? '')) {
      flushParagraph();
      const header = cellsOf(line);
      const alignments = cellsOf(lines[index + 1]).map(alignmentOf);
      const rows: string[][] = [];
      index += 2;
      while (index < lines.length && TABLE_ROW.test(lines[index])) {
        const cells = cellsOf(lines[index]);
        rows.push(header.map((_, column) => cells[column] ?? ''));
        index++;
      }
      index--;
      blocks.push({ kind: 'table', header, alignments, rows });
      continue;
    }
    const quote = QUOTE.exec(line);
    if (quote) {
      flushParagraph();
      const quoted = [quote[1]];
      while (index + 1 < lines.length && QUOTE.test(lines[index + 1])) {
        quoted.push(QUOTE.exec(lines[++index])![1]);
      }
      blocks.push({ kind: 'quote', text: quoted.join('\n') });
      continue;
    }
    if (line.trim() === '') {
      flushParagraph();
    } else {
      paragraph.push(line);
    }
  }
  flushParagraph();
  return blocks;
}
