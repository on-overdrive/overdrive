/**
 * A run of text inside a line of Markdown, with the formatting it carries. A
 * code span or a link inside bold or italic text carries that style too.
 */
export type InlineSegment =
  | { kind: 'text'; text: string }
  | { kind: 'code'; text: string; strong?: boolean; emphasis?: boolean }
  | { kind: 'strong'; text: string }
  | { kind: 'emphasis'; text: string }
  | { kind: 'link'; text: string; href: string; strong?: boolean; emphasis?: boolean };

const INLINE_PATTERN =
  /`([^`]+)`|\*\*([^*]+)\*\*|__([^_]+)__|\*([^*\s](?:[^*]*[^*\s])?)\*|(?<![\w])_([^_\s](?:[^_]*[^_\s])?)_(?![\w])|\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)|(https?:\/\/[^\s)<>]+[^\s)<>.,;:!?'"])/g;

/**
 * Splits a line of Markdown into its inline formats: code spans, bold and
 * italic text, and links. Everything else stays plain text, so the result
 * renders through bindings, never as HTML. Only http and https links are kept.
 */
export function parseInlineMarkdown(source: string): InlineSegment[] {
  const segments: InlineSegment[] = [];
  let cursor = 0;
  const pushText = (text: string) => {
    if (text) {
      segments.push({ kind: 'text', text });
    }
  };

  for (const match of source.matchAll(INLINE_PATTERN)) {
    const start = match.index ?? 0;
    pushText(source.slice(cursor, start));
    const [whole, code, strong, underlined, starred, underscored, label, href, bareUrl] = match;
    if (code !== undefined) {
      segments.push({ kind: 'code', text: code });
    } else if (strong !== undefined || underlined !== undefined) {
      segments.push(...styled(strong ?? underlined, 'strong'));
    } else if (starred !== undefined || underscored !== undefined) {
      segments.push(...styled(starred ?? underscored, 'emphasis'));
    } else if (label !== undefined) {
      segments.push({ kind: 'link', text: label, href });
    } else {
      segments.push({ kind: 'link', text: bareUrl, href: bareUrl });
    }
    cursor = start + whole.length;
  }
  pushText(source.slice(cursor));
  return segments;
}

/**
 * The segments of bold or italic text: its plain text takes the style, and
 * the code spans and links inside it keep their kind and carry the style.
 */
function styled(text: string, style: 'strong' | 'emphasis'): InlineSegment[] {
  return parseInlineMarkdown(text).map((segment) => {
    switch (segment.kind) {
      case 'text':
        return { kind: style, text: segment.text };
      case 'code':
      case 'link':
        return { ...segment, [style]: true };
      default:
        return segment;
    }
  });
}

const BYTE_UNITS = ['B', 'KB', 'MB', 'GB'];
const BYTES_PER_UNIT = 1024;

/** Formats a byte count such as 12.4 MB. */
export function formatBytes(bytes: number): string {
  let value = Math.max(0, bytes);
  let unit = 0;
  while (value >= BYTES_PER_UNIT && unit < BYTE_UNITS.length - 1) {
    value /= BYTES_PER_UNIT;
    unit++;
  }
  const digits = unit === 0 || value >= 100 ? 0 : 1;
  return `${value.toFixed(digits)} ${BYTE_UNITS[unit]}`;
}
