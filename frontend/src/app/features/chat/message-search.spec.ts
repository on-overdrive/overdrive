import { describe, expect, it } from 'vitest';
import { findInMessages } from './message-search';

function found(html: string, query: string): string[] {
  const root = document.createElement('div');
  root.innerHTML = `<app-chat-message>${html}</app-chat-message>`;
  return findInMessages(root, query).map((match) => match.toString());
}

describe('findInMessages', () => {
  const cases: [name: string, html: string, query: string, expected: string[]][] = [
    ['nothing for a blank search', '<p>a b</p>', ' ', []],
    ['every match, whatever its case', '<p>Test the test</p>', 'TEST', ['Test', 'test']],
    [
      'a match across inline elements',
      '<p>run <strong>all</strong> tests</p>',
      'run all t',
      ['run all t'],
    ],
    ['no match across paragraphs', '<p>run</p><p>all</p>', 'runall', []],
    ['special characters as typed', '<p>a.b(c) aXb(c)</p>', 'a.b(c)', ['a.b(c)']],
    ['a space as a line break', '<pre>one\ntwo</pre>', 'one two', ['one\ntwo']],
    ['text after letters that change length in lower case', '<p>İİ end</p>', 'end', ['end']],
    ['no date nor icon', '<app-icon>x</app-icon><time class="sent-at">x</time>', 'x', []],
  ];

  for (const [name, html, query, expected] of cases) {
    it(`finds ${name}`, () => expect(found(html, query)).toEqual(expected));
  }

  it('looks only in the messages', () => {
    const root = document.createElement('div');
    root.innerHTML = '<p>working</p>';
    expect(findInMessages(root, 'working')).toEqual([]);
  });
});
