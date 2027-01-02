const BUTTON_GAP_PIXELS = 6;
const WINDOW_MARGIN_PIXELS = 8;

/**
 * Places a popup centered under a button, or over it when the window ends
 * first, moved sideways as much as it needs to stay inside the window.
 */
export function placePopup(
  button: Pick<DOMRect, 'left' | 'right' | 'top' | 'bottom'>,
  size: { width: number; height: number },
  window: { width: number; height: number },
): { left: number; top: number } {
  const centered = (button.left + button.right - size.width) / 2;
  const rightmost = window.width - WINDOW_MARGIN_PIXELS - size.width;
  const below = button.bottom + BUTTON_GAP_PIXELS;
  const fitsBelow = below + size.height + WINDOW_MARGIN_PIXELS <= window.height;
  return {
    left: Math.max(WINDOW_MARGIN_PIXELS, Math.min(centered, rightmost)),
    top: fitsBelow ? below : button.top - BUTTON_GAP_PIXELS - size.height,
  };
}
