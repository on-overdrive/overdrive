import { EditorState } from '@codemirror/state';
import { unifiedMergeView } from '@codemirror/merge';
import { describe, expect, it } from 'vitest';
import { changeBetween, currentLineOfBase } from './merge-editor-setup';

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

describe('currentLineOfBase', () => {
  function stateOf(base: string, current: string): EditorState {
    return EditorState.create({ doc: current, extensions: unifiedMergeView({ original: base }) });
  }

  it('follows the lines added or removed above', () => {
    const state = stateOf('a\nb\nc\nd', 'a\nnew\nnew\nb\nc\nd');
    expect(currentLineOfBase(state, 1)).toBe(1);
    expect(currentLineOfBase(state, 3)).toBe(5);
    expect(currentLineOfBase(stateOf('a\nb\nc\nd', 'a\nd'), 4)).toBe(2);
  });

  it('puts a removed line where it stood', () => {
    expect(currentLineOfBase(stateOf('a\nb\nc\nd', 'a\nd'), 2)).toBe(2);
  });
});
