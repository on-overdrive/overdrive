import { Marked } from 'marked';

/** The properties some tools read at the top of a file, between two rules. */
const FRONT_MATTER = /^---\n([\s\S]*?)\n---(?:\n|$)/;

const marked = new Marked({
  gfm: true,
  renderer: {
    // Angular drops form fields from the HTML, the box of a task included.
    checkbox: ({ checked }) => (checked ? '☑ ' : '☐ '),
  },
});

/** The HTML of a Markdown text, not safe until Angular sanitizes it. */
export function markdownHtml(source: string): string {
  const text = source.replace(FRONT_MATTER, (_, properties: string) => {
    return `~~~~yaml\n${properties}\n~~~~\n`;
  });
  return marked.parse(text, { async: false });
}

/** What a link of a Markdown file leads to. */
export type LinkTarget =
  | { kind: 'web'; url: string }
  | { kind: 'section'; name: string }
  | { kind: 'file'; path: string }
  | { kind: 'none' };

/** Reads a link of a file: relative to its folder, or to the workspace when it starts with a slash. */
export function linkTarget(href: string, filePath: string): LinkTarget {
  if (/^https?:\/\//i.test(href)) {
    return { kind: 'web', url: href };
  }
  try {
    if (href.startsWith('#')) {
      return { kind: 'section', name: decodeURIComponent(href.slice(1)) };
    }
    if (href === '' || href.startsWith('//') || /^[a-z][a-z\d+.-]*:/i.test(href)) {
      return { kind: 'none' };
    }
    const base = new URL(filePath.split('/').map(encodeURIComponent).join('/'), 'file:///');
    return { kind: 'file', path: decodeURIComponent(new URL(href, base).pathname.slice(1)) };
  } catch {
    return { kind: 'none' };
  }
}

/** The name links give to a heading, as on GitHub. */
export function sectionName(heading: string): string {
  return heading
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, '')
    .replace(/\s/g, '-');
}
