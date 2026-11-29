import { describe, expect, it } from 'vitest';
import { nextEnabled } from './select-menu';

describe('nextEnabled', () => {
  const options = [
    { value: 'a', label: 'A' },
    { value: 'b', label: 'B', disabled: true },
    { value: 'c', label: 'C' },
  ];

  it('skips disabled options and goes around the list', () => {
    expect(nextEnabled(options, 0, 1)).toBe(2);
    expect(nextEnabled(options, 2, 1)).toBe(0);
    expect(nextEnabled(options, 0, -1)).toBe(2);
    expect(nextEnabled(options, 2, -1)).toBe(0);
  });
});
