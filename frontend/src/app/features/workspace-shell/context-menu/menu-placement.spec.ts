import { describe, expect, it } from 'vitest';
import { placeMenu } from './menu-placement';

const WINDOW_HEIGHT = 800;

describe('placeMenu', () => {
  it('opens under its button when it fits', () => {
    expect(placeMenu({ y: 132, anchorTop: 100 }, 300, WINDOW_HEIGHT)).toEqual({
      top: 132,
      maxHeight: 660,
    });
  });

  it('is held by its bottom over a button low in the window, however short it gets', () => {
    expect(placeMenu({ y: 732, anchorTop: 700 }, 540, WINDOW_HEIGHT)).toEqual({
      bottom: 104,
      maxHeight: 688,
    });
  });

  it('stays under its button, shortened, when there is more room there', () => {
    expect(placeMenu({ y: 332, anchorTop: 300 }, 900, WINDOW_HEIGHT)).toEqual({
      top: 332,
      maxHeight: 460,
    });
  });

  it('moves up from the pointer to stay inside the window', () => {
    expect(placeMenu({ y: 700 }, 300, WINDOW_HEIGHT).top).toBe(492);
    expect(placeMenu({ y: 700 }, 2000, WINDOW_HEIGHT).top).toBe(8);
  });
});
