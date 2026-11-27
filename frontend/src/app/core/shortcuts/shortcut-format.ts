import { onMacOS } from '@core/runtime/desktop-host';

/**
 * Shortcuts are written like "Mod+Shift+K": Mod is Command on macOS and
 * Control elsewhere.
 */
const MAC_SYMBOLS: Record<string, string> = {
  Mod: '⌘',
  Shift: '⇧',
  Alt: '⌥',
  Control: '⌃',
  Enter: '↵',
};
const OTHER_SYMBOLS: Record<string, string> = {
  Mod: 'Ctrl',
  Shift: 'Shift',
  Alt: 'Alt',
  Control: 'Ctrl',
  Enter: 'Enter',
};

/** Splits a shortcut into the labels of its keys. */
export function formatShortcut(shortcut: string): string[] {
  const symbols = onMacOS() ? MAC_SYMBOLS : OTHER_SYMBOLS;
  return shortcut.split('+').map((key) => symbols[key] ?? key.toUpperCase());
}

/** Reports whether a keyboard event matches a shortcut. */
export function matchesShortcut(event: KeyboardEvent, shortcut: string): boolean {
  const parts = shortcut.split('+');
  const key = parts[parts.length - 1].toLowerCase();
  const wantsMod = parts.includes('Mod');
  const modPressed = onMacOS() ? event.metaKey : event.ctrlKey;
  return (
    event.key.toLowerCase() === key &&
    modPressed === wantsMod &&
    event.shiftKey === parts.includes('Shift') &&
    event.altKey === parts.includes('Alt')
  );
}
