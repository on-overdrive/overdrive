import { describe, expect, it } from 'vitest';
import { parseMarkdownBlocks } from './chat-markdown';

describe('parseMarkdownBlocks', () => {
  it('splits paragraphs, headings, lists, quotes and code', () => {
    const blocks = parseMarkdownBlocks(
      [
        '## Plan',
        'First line',
        'second line',
        '',
        '- one',
        '  continued',
        '- two',
        '1. first',
        '2) second',
        '> quoted',
        '```ts',
        'const a = 1;',
        '',
        '```',
        'After.',
      ].join('\n'),
    );
    expect(blocks).toEqual([
      { kind: 'heading', level: 2, text: 'Plan' },
      { kind: 'paragraph', text: 'First line\nsecond line' },
      { kind: 'list', ordered: false, items: ['one continued', 'two'] },
      { kind: 'list', ordered: true, items: ['first', 'second'] },
      { kind: 'quote', text: 'quoted' },
      { kind: 'code', language: 'ts', text: 'const a = 1;\n' },
      { kind: 'paragraph', text: 'After.' },
    ]);
  });

  it('keeps an unclosed code fence to the end', () => {
    expect(parseMarkdownBlocks('```\nstill writing')).toEqual([
      { kind: 'code', language: '', text: 'still writing' },
    ]);
  });
});
