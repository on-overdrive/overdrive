import type { IconName } from '@shared/icon';

/** A line of the palette: a task to jump to or a command to run. */
export interface PaletteEntry {
  identifier: string;
  title: string;
  detail: string;
  group: string;
  icon?: IconName;
  shortcut?: string;
  run: () => void;
}

/**
 * Keeps the entries whose title or detail contains every word of the query,
 * in order; titles starting with the query come first.
 */
export function filterEntries(entries: PaletteEntry[], query: string): PaletteEntry[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) {
    return entries;
  }
  const normalizedQuery = query.toLowerCase().trim();
  return entries
    .filter((entry) => {
      const text = `${entry.title} ${entry.detail}`.toLowerCase();
      return words.every((word) => text.includes(word));
    })
    .sort((first, second) => {
      const firstStarts = first.title.toLowerCase().startsWith(normalizedQuery) ? 0 : 1;
      const secondStarts = second.title.toLowerCase().startsWith(normalizedQuery) ? 0 : 1;
      return firstStarts - secondStarts;
    });
}
