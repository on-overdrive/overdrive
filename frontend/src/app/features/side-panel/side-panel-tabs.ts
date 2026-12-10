/** The order and the hidden tabs of the side panel, as the user arranged them. */
export interface TabArrangement {
  order: string[];
  hidden: string[];
}

/**
 * The tabs available, in the user's order, those the arrangement does not
 * know yet at the end, the hidden ones left out. If every tab would be
 * hidden, they all show: the panel never stays without one.
 */
export function arrangeTabs(available: readonly string[], arrangement: TabArrangement): string[] {
  const known = arrangement.order.filter((identifier) => available.includes(identifier));
  const ordered = [...known, ...available.filter((identifier) => !known.includes(identifier))];
  const visible = ordered.filter((identifier) => !arrangement.hidden.includes(identifier));
  return visible.length > 0 ? visible : ordered;
}

/**
 * The full order after the visible tabs were reordered: they take the
 * places they had among all the tabs, hidden ones staying where they are.
 */
export function reorderTabs(order: readonly string[], visibleOrder: readonly string[]): string[] {
  const full = [...order, ...visibleOrder.filter((identifier) => !order.includes(identifier))];
  const queue = [...visibleOrder];
  return full.map((identifier) =>
    visibleOrder.includes(identifier) ? queue.shift()! : identifier,
  );
}

/** Moves a tab before another one, or to the end without one. */
export function moveTab(
  order: readonly string[],
  moved: string,
  before: string | undefined,
): string[] {
  const without = order.filter((identifier) => identifier !== moved);
  const index = before === undefined ? without.length : without.indexOf(before);
  return [
    ...without.slice(0, index < 0 ? without.length : index),
    moved,
    ...without.slice(index < 0 ? without.length : index),
  ];
}
