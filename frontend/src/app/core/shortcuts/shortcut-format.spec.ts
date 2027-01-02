import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ariaShortcut, formatShortcut, matchesShortcut, shortcutOf } from './shortcut-format';

function press(key: string, modifiers: Partial<KeyboardEvent> = {}): KeyboardEvent {
  return {
    key,
    ctrlKey: false,
    metaKey: false,
    altKey: false,
    shiftKey: false,
    ...modifiers,
  } as KeyboardEvent;
}

describe('shortcutOf', () => {
  it('writes a shortcut the same keys match again', () => {
    const event = press('b', { ctrlKey: true, altKey: true });
    const shortcut = shortcutOf(event);
    expect(shortcut).toBe('Mod+Alt+B');
    expect(matchesShortcut(event, shortcut!)).toBe(true);
    expect(matchesShortcut(press('b', { ctrlKey: true }), shortcut!)).toBe(false);
  });

  it('waits for a key other than a modifier, and refuses the plus', () => {
    expect(shortcutOf(press('Control', { ctrlKey: true }))).toBeUndefined();
    expect(shortcutOf(press('+', { ctrlKey: true }))).toBeUndefined();
  });
});

describe('the texts of a shortcut', () => {
  it('names the keys as the attribute of the accessibility does', () => {
    expect(ariaShortcut('Mod+Shift+K')).toBe('Control+Shift+K');
    expect(ariaShortcut('Escape')).toBe('Escape');
  });

  it('shortens Escape as keyboards do', () => {
    expect(formatShortcut('Escape')).toEqual(['Esc']);
  });

  it('draws the arrows, which keep their name for the accessibility', () => {
    const arrows = ['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'];
    expect(arrows.flatMap(formatShortcut)).toEqual(['←', '→', '↑', '↓']);
    expect(ariaShortcut('Mod+Alt+ArrowLeft')).toBe('Control+Alt+ArrowLeft');
  });
});

/** What WebKit gives on macOS, read from a web view for the US and French layouts. */
describe('the shortcuts of macOS', () => {
  const command = { metaKey: true };
  const option = { metaKey: true, altKey: true };
  const shift = { metaKey: true, shiftKey: true };
  const optionShift = { metaKey: true, altKey: true, shiftKey: true };

  beforeEach(() => {
    vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Macintosh; Intel Mac OS X 10_15_7');
  });
  afterEach(() => vi.restoreAllMocks());

  const keys = [
    { name: 'US and French N', key: '~', code: 'KeyN', keyCode: 192, modifiers: option, is: 'N' },
    { name: 'US F', key: 'ƒ', code: 'KeyF', keyCode: 70, modifiers: option, is: 'F' },
    { name: 'US P', key: 'π', code: 'KeyP', keyCode: 80, modifiers: option, is: 'P' },
    { name: 'US B', key: '∫', code: 'KeyB', keyCode: 66, modifiers: option, is: 'B' },
    { name: 'French B', key: 'ß', code: 'KeyB', keyCode: 66, modifiers: option, is: 'B' },
    { name: 'French O', key: 'œ', code: 'KeyO', keyCode: 79, modifiers: option, is: 'O' },
    { name: 'French A', key: 'æ', code: 'KeyQ', keyCode: 65, modifiers: option, is: 'A' },
    { name: 'French Q', key: '‡', code: 'KeyA', keyCode: 81, modifiers: option, is: 'Q' },
    { name: 'French Z', key: 'Â', code: 'KeyW', keyCode: 90, modifiers: option, is: 'Z' },
    { name: 'French W', key: '‹', code: 'KeyZ', keyCode: 87, modifiers: option, is: 'W' },
    { name: 'French M', key: 'µ', code: 'Semicolon', keyCode: 77, modifiers: option, is: 'M' },
    { name: 'US 5', key: '∞', code: 'Digit5', keyCode: 53, modifiers: option, is: '5' },
    { name: 'US ]', key: ']', code: 'BracketRight', keyCode: 221, modifiers: shift, is: ']' },
    { name: 'US [', key: '[', code: 'BracketLeft', keyCode: 219, modifiers: shift, is: '[' },
    { name: 'US =', key: '=', code: 'Equal', keyCode: 187, modifiers: command, is: '=' },
    { name: 'French =', key: '=', code: 'Slash', keyCode: 187, modifiers: command, is: '=' },
    { name: 'French A alone', key: 'a', code: 'KeyQ', keyCode: 65, modifiers: command, is: 'A' },
    { name: 'French W alone', key: 'w', code: 'KeyZ', keyCode: 87, modifiers: command, is: 'W' },
  ];
  for (const { name, key, code, keyCode, modifiers, is } of keys) {
    it(`read ${name} as ${is}`, () => {
      const event = press(key, { code, keyCode, ...modifiers });
      const shortcut = [
        'Mod',
        'altKey' in modifiers && 'Alt',
        'shiftKey' in modifiers && 'Shift',
        is,
      ]
        .filter(Boolean)
        .join('+');
      expect(shortcutOf(event)).toBe(shortcut);
      expect(matchesShortcut(event, shortcut)).toBe(true);
    });
  }

  // From the sources of WebKit: Option leaves the arrows their name.
  const arrows = [
    { key: 'ArrowLeft', keyCode: 37, symbol: '←' },
    { key: 'ArrowUp', keyCode: 38, symbol: '↑' },
    { key: 'ArrowRight', keyCode: 39, symbol: '→' },
    { key: 'ArrowDown', keyCode: 40, symbol: '↓' },
  ];
  for (const { key, keyCode, symbol } of arrows) {
    it(`read ${key} with Option, and show it as ${symbol}`, () => {
      const event = press(key, { code: key, keyCode, ...option });
      const shortcut = `Mod+Alt+${key}`;
      expect(shortcutOf(event)).toBe(shortcut);
      expect(matchesShortcut(event, shortcut)).toBe(true);
      expect(matchesShortcut(press(key, { code: key, keyCode, ...command }), shortcut)).toBe(false);
      expect(formatShortcut(shortcut)).toEqual(['⌘', '⌥', symbol]);
      expect(ariaShortcut(shortcut)).toBe(`Meta+Alt+${key}`);
    });
  }

  it('never take a letter for the one at its place on another layout', () => {
    const a = press('æ', { code: 'KeyQ', keyCode: 65, ...option });
    expect(matchesShortcut(a, 'Mod+Alt+Q')).toBe(false);
    const comma = press('∞', { code: 'KeyM', keyCode: 188, ...option });
    expect(matchesShortcut(comma, 'Mod+Alt+M')).toBe(false);
    const n = press('ı', { code: 'KeyN', keyCode: 78, ...optionShift });
    expect(matchesShortcut(n, 'Mod+Alt+Shift+I')).toBe(false);
  });

  it('read Option alone, whose dead keys give no character', () => {
    const event = press('Dead', { code: 'KeyN', keyCode: 78, altKey: true });
    expect(shortcutOf(event)).toBe('Alt+N');
  });

  it('still match what was recorded with the character of Option', () => {
    const saved = [
      { shortcut: 'Mod+Alt+~', key: '~', code: 'KeyN', keyCode: 192 },
      { shortcut: 'Mod+Alt+Ƒ', key: 'ƒ', code: 'KeyF', keyCode: 70 },
      { shortcut: 'Mod+Alt+SS', key: 'ß', code: 'KeyB', keyCode: 66 },
      { shortcut: 'Mod+Alt+Μ', key: 'µ', code: 'Semicolon', keyCode: 77 },
    ];
    for (const { shortcut, key, code, keyCode } of saved) {
      expect(matchesShortcut(press(key, { code, keyCode, ...option }), shortcut)).toBe(true);
    }
  });
});

it('leaves the characters of AltGr alone, which Windows and Linux read as Ctrl+Alt', () => {
  const typed = press('ń', { code: 'KeyN', keyCode: 78, ctrlKey: true, altKey: true });
  expect(matchesShortcut(typed, 'Mod+Alt+N')).toBe(false);
  const arobase = press('@', { code: 'KeyQ', keyCode: 81, ctrlKey: true, altKey: true });
  expect(matchesShortcut(arobase, 'Mod+Alt+Q')).toBe(false);
});
