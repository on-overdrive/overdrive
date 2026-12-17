import { describe, expect, it } from 'vitest';
import { linkTarget, markdownHtml, sectionName } from './markdown-html';

describe('markdownHtml', () => {
  it('draws tables, and the boxes of tasks as characters', () => {
    expect(markdownHtml('| a |\n| - |\n| 1 |')).toContain('<td>1</td>');
    const tasks = markdownHtml('- [x] done\n- [ ] left');
    expect(tasks).toContain('☑ done');
    expect(tasks).toContain('☐ left');
  });

  it('shows the properties at the top as code, and a rule elsewhere as a rule', () => {
    const html = markdownHtml('---\nname: skill\n---\n\n# Title\n\n---\n');
    expect(html).toContain('<code class="language-yaml">name: skill');
    expect(html).toContain('<h1>Title</h1>');
    expect(html.match(/<hr>/g)).toHaveLength(1);
  });
});

describe('linkTarget', () => {
  it('tells the web, the sections and the files apart', () => {
    expect(linkTarget('https://example.com/a', 'README.md')).toEqual({
      kind: 'web',
      url: 'https://example.com/a',
    });
    expect(linkTarget('#mise-%C3%A0-jour', 'README.md')).toEqual({
      kind: 'section',
      name: 'mise-à-jour',
    });
    expect(linkTarget('../a%20b.md#part', 'docs/guide/start.md')).toEqual({
      kind: 'file',
      path: 'docs/a b.md',
    });
    expect(linkTarget('/LICENSE', 'docs/start.md')).toEqual({ kind: 'file', path: 'LICENSE' });
  });

  it('never leaves the workspace nor follows another scheme', () => {
    expect(linkTarget('../../../secret', 'docs/start.md')).toEqual({
      kind: 'file',
      path: 'secret',
    });
    expect(linkTarget('unsafe:javascript:alert(1)', 'a.md').kind).toBe('none');
    expect(linkTarget('//server/share', 'a.md').kind).toBe('none');
    expect(linkTarget('%E0%A4%A', 'a.md').kind).toBe('none');
  });
});

it('names the sections as GitHub does', () => {
  expect(sectionName('Getting started: the `CLI`!')).toBe('getting-started-the-cli');
  expect(sectionName('Mise à jour')).toBe('mise-à-jour');
});
