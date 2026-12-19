/** Where an item dropped on another one lands. */
export type DropPlace = 'before' | 'after';

/** The ids with one moved next to another; an unknown target puts it last. */
export function moveNextTo(ids: string[], id: string, target: string, place: DropPlace): string[] {
  const others = ids.filter((candidate) => candidate !== id);
  const position = others.indexOf(target);
  if (position < 0) {
    return [...others, id];
  }
  const at = position + (place === 'after' ? 1 : 0);
  return [...others.slice(0, at), id, ...others.slice(at)];
}

/**
 * The id a dragged item goes before, to drop it next to a target; empty when
 * it goes last.
 */
export function beforeIdOf(
  ids: string[],
  dragged: string,
  target: string,
  place: DropPlace,
): string {
  const others = ids.filter((candidate) => candidate !== dragged);
  const position = others.indexOf(target);
  if (position < 0) {
    return '';
  }
  return place === 'before' ? target : (others[position + 1] ?? '');
}
