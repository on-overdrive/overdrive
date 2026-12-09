import { describe, expect, it } from 'vitest';
import { changeBetween } from './merge-editor-setup';

function apply(text: string, change: { from: number; to: number; insert: string }): string {
  return text.slice(0, change.from) + change.insert + text.slice(change.to);
}

describe('changeBetween', () => {
  it('replaces only the lines that differ', () => {
    const previous = 'one\ntwo\nthree\n';
    const next = 'one\n2\nthree\n';
    const change = changeBetween(previous, next);

    expect(change).toEqual({ from: 4, to: 7, insert: '2' });
    expect(apply(previous, change)).toBe(next);
  });

  it('handles insertions, deletions and repeated characters', () => {
    for (const [previous, next] of [
      ['aaa', 'aaaa'],
      ['abcabc', 'abc'],
      ['', 'text'],
      ['text', ''],
    ]) {
      expect(apply(previous, changeBetween(previous, next))).toBe(next);
    }
  });
});
