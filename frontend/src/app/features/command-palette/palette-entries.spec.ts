import { describe, expect, it } from 'vitest';
import { filterEntries, type PaletteEntry } from './palette-entries';

const entry = (title: string, detail = ''): PaletteEntry => ({
  identifier: title,
  title,
  detail,
  group: 'Tasks',
  run: () => undefined,
});

describe('filterEntries', () => {
  it('keeps entries containing every word and puts prefix matches first', () => {
    const entries = [
      entry('Fix login redirect', 'awake'),
      entry('Login screen', 'awake'),
      entry('Refactor store', 'verk'),
    ];

    expect(filterEntries(entries, 'login').map((found) => found.title)).toEqual([
      'Login screen',
      'Fix login redirect',
    ]);
    expect(filterEntries(entries, 'login awake fix').map((found) => found.title)).toEqual([
      'Fix login redirect',
    ]);
  });
});
