import type { IconName } from '@shared/icon/icon';
import type { PaletteTab } from '@core/workspace/panels-store';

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

/** The tabs of the palette, in the order they show and Tab goes through them. */
export const PALETTE_TABS: readonly { tab: PaletteTab; label: string }[] = [
  { tab: 'all', label: 'All' },
  { tab: 'tasks', label: 'Tasks' },
  { tab: 'commands', label: 'Commands' },
  { tab: 'scripts', label: 'Scripts' },
  { tab: 'ssh', label: 'SSH' },
  { tab: 'files', label: 'Files' },
];

/** The tab `offset` places after `current`, going round at either end. */
export function neighbourTab(current: PaletteTab, offset: number): PaletteTab {
  const index = PALETTE_TABS.findIndex((entry) => entry.tab === current);
  const count = PALETTE_TABS.length;
  return PALETTE_TABS[(((index + offset) % count) + count) % count].tab;
}
