/** Where a bot dropped on another one lands. */
export type DropPlace = 'before' | 'after';

/** The order of the bots the user chose, and those they pinned, each in its own order. */
export interface BotOrdering {
  order: string[];
  pinned: string[];
}

/** The ids with one moved next to another; an unknown target puts it last. */
export function moveNextTo(ids: string[], id: string, target: string, place: DropPlace): string[] {
  const others = ids.filter((candidate) => candidate !== id);
  const position = others.indexOf(target);
  if (position < 0) {
    return [...others, id];
  }
  return [
    ...others.slice(0, position + (place === 'after' ? 1 : 0)),
    id,
    ...others.slice(position + (place === 'after' ? 1 : 0)),
  ];
}

/** The items in the order of the ids; the ones without an id come last, as given. */
export function inOrderOf<Item extends { id: string }>(items: Item[], ids: string[]): Item[] {
  const rank = (item: Item): number => {
    const position = ids.indexOf(item.id);
    return position < 0 ? ids.length : position;
  };
  return [...items].sort((first, second) => rank(first) - rank(second));
}

/** The bots split into the pinned ones and the others, each in its order. */
export function arrangeBots<Bot extends { id: string }>(
  bots: Bot[],
  ordering: BotOrdering,
): { pinned: Bot[]; others: Bot[] } {
  const pinned = new Set(ordering.pinned);
  return {
    pinned: inOrderOf(
      bots.filter((bot) => pinned.has(bot.id)),
      ordering.pinned,
    ),
    others: inOrderOf(
      bots.filter((bot) => !pinned.has(bot.id)),
      ordering.order,
    ),
  };
}

/** Drops a bot next to another: next to a pinned one it is pinned, next to another it is not. */
export function dropBot(
  ordering: BotOrdering,
  id: string,
  target: string,
  place: DropPlace,
): BotOrdering {
  if (id === target) {
    return ordering;
  }
  if (ordering.pinned.includes(target)) {
    return {
      order: ordering.order.filter((candidate) => candidate !== id),
      pinned: moveNextTo(ordering.pinned, id, target, place),
    };
  }
  return {
    order: moveNextTo(ordering.order, id, target, place),
    pinned: ordering.pinned.filter((candidate) => candidate !== id),
  };
}

/** Pins a bot, last of the pinned ones, or unpins it, back first of the others. */
export function togglePin(ordering: BotOrdering, id: string): BotOrdering {
  return ordering.pinned.includes(id)
    ? {
        order: [id, ...ordering.order.filter((candidate) => candidate !== id)],
        pinned: ordering.pinned.filter((candidate) => candidate !== id),
      }
    : {
        order: ordering.order.filter((candidate) => candidate !== id),
        pinned: [...ordering.pinned, id],
      };
}
