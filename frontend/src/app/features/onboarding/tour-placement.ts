export interface Area {
  top: number;
  left: number;
  width: number;
  height: number;
}

export interface Size {
  width: number;
  height: number;
}

/** Room between the card and the element it describes, in pixels. */
const GAP = 14;
/** Room kept between the card and the edges of the window, in pixels. */
const MARGIN = 12;
/** Room between the card and the corner of an element it lies over, in pixels. */
const INSET = 28;

/**
 * Where the card goes: under the element, else above it, always inside the
 * window; in the corner of a whole screen, and in the center without an element.
 */
export function placeCard(
  anchor: Area | undefined,
  card: Size,
  viewport: Size,
): { top: number; left: number } {
  if (!anchor) {
    return {
      top: Math.max(MARGIN, (viewport.height - card.height) / 2),
      left: Math.max(MARGIN, (viewport.width - card.width) / 2),
    };
  }
  const under = anchor.top + anchor.height + GAP;
  const fitsUnder = under + card.height + MARGIN <= viewport.height;
  if (!fitsUnder && anchor.top - GAP - card.height < MARGIN) {
    return {
      top: Math.max(MARGIN, anchor.top + anchor.height - card.height - INSET),
      left: Math.max(MARGIN, anchor.left + anchor.width - card.width - INSET),
    };
  }
  return {
    top: fitsUnder ? under : anchor.top - GAP - card.height,
    left: Math.max(MARGIN, Math.min(anchor.left, viewport.width - card.width - MARGIN)),
  };
}

/** The area of the first of the elements that is on screen. */
export function visibleArea(elements: Iterable<Element>, viewport: Size): Area | undefined {
  for (const element of elements) {
    const { top, left, width, height } = element.getBoundingClientRect();
    const inside =
      top >= 0 && left >= 0 && top + height <= viewport.height && left + width <= viewport.width;
    if (width > 0 && height > 0 && inside) {
      return { top, left, width, height };
    }
  }
  return undefined;
}
