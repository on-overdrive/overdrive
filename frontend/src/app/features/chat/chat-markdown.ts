/** A block of a Markdown message: a paragraph, a heading, a list or code. */
export type MarkdownBlock =
  | { kind: 'paragraph'; text: string }
  | { kind: 'heading'; text: string; level: number }
  | { kind: 'list'; ordered: boolean; items: string[] }
  | { kind: 'code'; language: string; text: string }
  | { kind: 'quote'; text: string };

const FENCE = /^\s*(```|~~~)\s*([\w+#.-]*)\s*$/;
const HEADING = /^(#{1,6})\s+(.*)$/;
const BULLET = /^\s*[-*+]\s+(.*)$/;
const NUMBERED = /^\s*\d+[.)]\s+(.*)$/;
const QUOTE = /^\s*>\s?(.*)$/;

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
      blocks.push({ kind: 'code', language: fence[2], text: code.join('\n') });
      continue;
    }
    const heading = HEADING.exec(line);
    if (heading) {
      flushParagraph();
      blocks.push({ kind: 'heading', level: heading[1].length, text: heading[2].trim() });
      continue;
    }
    const bullet = BULLET.exec(line);
    const numbered = NUMBERED.exec(line);
    if (bullet || numbered) {
      flushParagraph();
      const ordered = !bullet;
      const items = [(bullet ?? numbered)![1]];
      const pattern = ordered ? NUMBERED : BULLET;
      while (index + 1 < lines.length) {
        const next = pattern.exec(lines[index + 1]);
        if (next) {
          items.push(next[1]);
        } else if (/^\s{2,}\S/.test(lines[index + 1])) {
          // An indented line continues the item above it.
          items[items.length - 1] += ' ' + lines[index + 1].trim();
        } else {
          break;
        }
        index++;
      }
      blocks.push({ kind: 'list', ordered, items });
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
