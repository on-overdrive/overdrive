import { MENU_GAP_PIXELS, type OpenMenu } from '@core/dialogs/context-menu-store';

const WINDOW_MARGIN_PIXELS = 8;

/** Where a menu shows: held by its top, or by its bottom when it opens over its button. */
export interface MenuPlacement {
  top?: number;
  bottom?: number;
  maxHeight: number;
}

/**
 * Places a menu of an estimated height inside a window. One opened from a
 * button stays against it, even once a filter makes the menu shorter; one
 * opened at the pointer moves up as much as it needs.
 */
export function placeMenu(
  menu: Pick<OpenMenu, 'y' | 'anchorTop'>,
  height: number,
  windowHeight: number,
): MenuPlacement {
  const below = windowHeight - menu.y - WINDOW_MARGIN_PIXELS;
  if (menu.anchorTop === undefined) {
    return {
      top: Math.max(WINDOW_MARGIN_PIXELS, Math.min(menu.y, menu.y + below - height)),
      maxHeight: windowHeight - 2 * WINDOW_MARGIN_PIXELS,
    };
  }
  const above = menu.anchorTop - MENU_GAP_PIXELS - WINDOW_MARGIN_PIXELS;
  if (height <= below || below >= above) {
    return { top: menu.y, maxHeight: Math.max(below, 0) };
  }
  return { bottom: windowHeight - menu.anchorTop + MENU_GAP_PIXELS, maxHeight: above };
}
