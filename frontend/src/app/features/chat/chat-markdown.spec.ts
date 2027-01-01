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
      {
        kind: 'list',
        ordered: false,
        items: [
          { text: 'one continued', depth: 0, ordered: false, number: undefined },
          { text: 'two', depth: 0, ordered: false, number: undefined },
        ],
      },
      {
        kind: 'list',
        ordered: true,
        items: [
          { text: 'first', depth: 0, ordered: true, number: 1 },
          { text: 'second', depth: 0, ordered: true, number: 2 },
        ],
      },
      { kind: 'quote', text: 'quoted' },
      { kind: 'code', language: 'ts', text: 'const a = 1;\n' },
      { kind: 'paragraph', text: 'After.' },
    ]);
  });

  it('keeps an unclosed code fence to the end', () => {
    expect(parseMarkdownBlocks('```\nstill writing')).toEqual([
      { kind: 'code', language: '', text: 'still writing', unfinished: true },
    ]);
  });

  it('nests the items by their indentation', () => {
    const [list] = parseMarkdownBlocks(
      [
        '- A setting:',
        '  - off for A',
        '  - on for B',
        '- Two groups:',
        '  1. P1',
        '  2. P2',
        '- Last',
      ].join('\n'),
    );
    expect(list.kind === 'list' && list.items.map((item) => [item.text, item.depth])).toEqual([
      ['A setting:', 0],
      ['off for A', 1],
      ['on for B', 1],
      ['Two groups:', 0],
      ['P1', 1],
      ['P2', 1],
      ['Last', 0],
    ]);
  });

  it('reads a table, its alignments and its escaped pipes', () => {
    const blocks = parseMarkdownBlocks(
      [
        '| # | Action | Result |',
        '|---|:---:|--:|',
        '| A1 | Open `a \\| b` | Shown |',
        '| A2 | Close |',
        'After.',
      ].join('\n'),
    );
    expect(blocks).toEqual([
      {
        kind: 'table',
        header: ['#', 'Action', 'Result'],
        alignments: ['', 'center', 'right'],
        rows: [
          ['A1', 'Open `a | b`', 'Shown'],
          ['A2', 'Close', ''],
        ],
      },
      { kind: 'paragraph', text: 'After.' },
    ]);
  });
});
