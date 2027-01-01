import { describe, expect, it } from 'vitest';
import { placeMenu, placeSubmenu } from './menu-placement';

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

describe('placeSubmenu', () => {
  const window = { width: 1200, height: WINDOW_HEIGHT };
  const size = { width: 240, height: 200 };

  it('opens on the right of its item, its first item level with it', () => {
    expect(placeSubmenu({ left: 100, right: 340, top: 300 }, size, window, 4)).toEqual({
      left: 344,
      top: 296,
      maxHeight: 784,
    });
  });

  it('opens on the left when the window ends on the right', () => {
    const placement = placeSubmenu({ left: 900, right: 1140, top: 300 }, size, window, 4);
    expect(placement.left).toBeUndefined();
    expect(placement.right).toBe(304);
  });

  it('moves up to stay inside the window', () => {
    expect(placeSubmenu({ left: 100, right: 340, top: 750 }, size, window, 4).top).toBe(592);
    expect(
      placeSubmenu({ left: 100, right: 340, top: 750 }, { width: 240, height: 2000 }, window, 4)
        .top,
    ).toBe(8);
  });
});
