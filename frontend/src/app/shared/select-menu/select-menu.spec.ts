import { describe, expect, it } from 'vitest';
import { nextEnabled, placeList } from './select-menu';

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

describe('placeList', () => {
  const window = { width: 1000, height: 800 };
  const buttonAt = (top: number) => ({ left: 100, top, bottom: top + 28, width: 200 });

  it('opens under the button when the list fits', () => {
    const placement = placeList(buttonAt(100), window, 240);
    expect(placement.top).toBe(132);
    expect(placement.bottom).toBeUndefined();
  });

  it('opens over the button when there is more room above', () => {
    const placement = placeList(buttonAt(700), window, 240);
    expect(placement.bottom).toBe(104);
    expect(placement.top).toBeUndefined();
    expect(placement.maxHeight).toBe(688);
  });

  it('shortens the list under the button when neither side fits it but below has more', () => {
    const placement = placeList(buttonAt(100), { width: 1000, height: 260 }, 240);
    expect(placement.top).toBe(132);
    expect(placement.maxHeight).toBe(120);
  });

  it('keeps the list inside the window sideways', () => {
    const placement = placeList({ left: 900, top: 10, bottom: 38, width: 200 }, window, 100);
    expect(placement.left + placement.width).toBeLessThanOrEqual(992);
  });
});
