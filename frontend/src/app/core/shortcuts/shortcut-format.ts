import { onMacOS } from '@core/runtime/desktop-host';

const ARROW_SYMBOLS: Record<string, string> = {
  ArrowLeft: '←',
  ArrowRight: '→',
  ArrowUp: '↑',
  ArrowDown: '↓',
};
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
  Escape: 'Esc',
  ...ARROW_SYMBOLS,
};
const OTHER_SYMBOLS: Record<string, string> = {
  Mod: 'Ctrl',
  Shift: 'Shift',
  Alt: 'Alt',
  Control: 'Ctrl',
  Enter: 'Enter',
  Escape: 'Esc',
  ...ARROW_SYMBOLS,
};

/** Splits a shortcut into the labels of its keys. */
export function formatShortcut(shortcut: string): string[] {
  const symbols = onMacOS() ? MAC_SYMBOLS : OTHER_SYMBOLS;
  return shortcut.split('+').map((key) => symbols[key] ?? key.toUpperCase());
}

/** Writes a shortcut as the `aria-keyshortcuts` attribute expects it. */
export function ariaShortcut(shortcut: string): string {
  const modifier = onMacOS() ? 'Meta' : 'Control';
  return shortcut
    .split('+')
    .map((key) => (key === 'Mod' ? modifier : key))
    .join('+');
}

const LETTER_OR_DIGIT = /^[a-z0-9]$/i;
const PLAIN_CHARACTER = /^[!-~]$/;

/**
 * The key an event presses. On macOS, Option changes the character: N gives
 * "~", and F gives "ƒ". The former `keyCode` still has the letter of the
 * user's layout, AZERTY too, which `code` has not. It has it no more when
 * Option gives a plain character such as "~": `code` then tells the letter.
 */
function keyOf(event: KeyboardEvent): string {
  if (!onMacOS() || !event.altKey || LETTER_OR_DIGIT.test(event.key)) {
    return event.key;
  }
  // The codes of the other keys give no capital letter and no digit.
  const typed = String.fromCharCode(event.keyCode);
  if (/^[A-Z0-9]$/.test(typed)) {
    return typed;
  }
  const place = /^Key([A-Z])$/.exec(event.code)?.[1];
  return place && PLAIN_CHARACTER.test(event.key) ? place : event.key;
}

function writtenKey(key: string): string {
  return key.length === 1 ? key.toUpperCase() : key;
}

/** Whether a shortcut was recorded with the character Option gave, as it once was. */
function isFormerKey(event: KeyboardEvent, key: string): boolean {
  return !LETTER_OR_DIGIT.test(key) && writtenKey(event.key) === key;
}

/** Reports whether a keyboard event matches a shortcut. */
export function matchesShortcut(event: KeyboardEvent, shortcut: string): boolean {
  const parts = shortcut.split('+');
  const key = parts[parts.length - 1];
  const wantsMod = parts.includes('Mod');
  const wantsControl = parts.includes('Control');
  // Control is its own key on macOS only; elsewhere it is the Mod key.
  const modifiersMatch = onMacOS()
    ? event.metaKey === wantsMod && event.ctrlKey === wantsControl
    : event.ctrlKey === (wantsMod || wantsControl);
  return (
    (keyOf(event).toLowerCase() === key.toLowerCase() || isFormerKey(event, key)) &&
    modifiersMatch &&
    event.shiftKey === parts.includes('Shift') &&
    event.altKey === parts.includes('Alt')
  );
}

const MODIFIER_KEYS = new Set(['Control', 'Shift', 'Alt', 'Meta']);

/**
 * Writes the shortcut a keyboard event presses, or nothing while only
 * modifiers are down. A plus cannot be told from the separator: it is refused.
 */
export function shortcutOf(event: KeyboardEvent): string | undefined {
  const key = keyOf(event);
  if (MODIFIER_KEYS.has(key) || key === '+') {
    return undefined;
  }
  const macOS = onMacOS();
  const modifiers = [
    (macOS ? event.metaKey : event.ctrlKey) && 'Mod',
    macOS && event.ctrlKey && 'Control',
    event.altKey && 'Alt',
    event.shiftKey && 'Shift',
  ].filter((modifier): modifier is string => modifier !== false);
  return [...modifiers, writtenKey(key)].join('+');
}
