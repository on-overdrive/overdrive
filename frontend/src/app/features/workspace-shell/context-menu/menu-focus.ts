/** The items of a menu the keyboard can reach. */
function itemsOf(menu: HTMLElement): HTMLElement[] {
  return [...menu.querySelectorAll<HTMLElement>('[role="menuitem"]:not(:disabled)')];
}

export function focusFirstItem(menu: HTMLElement | undefined): void {
  if (menu) {
    itemsOf(menu)[0]?.focus();
  }
}

/**
 * Moves the focus along a menu with the arrows, Home and End; around its ends.
 * The search field of a menu keeps its own keys.
 */
export function moveFocus(event: KeyboardEvent): void {
  if (event.target instanceof HTMLInputElement) {
    return;
  }
  const items = itemsOf(event.currentTarget as HTMLElement);
  const position = items.indexOf(document.activeElement as HTMLElement);
  const targets: Record<string, number> = {
    ArrowDown: position + 1,
    ArrowUp: position < 0 ? -1 : position - 1,
    Home: 0,
    End: -1,
  };
  if (event.key in targets && items.length > 0) {
    event.preventDefault();
    items.at(targets[event.key] % items.length)?.focus();
  }
}
