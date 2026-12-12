import { describe, expect, it } from 'vitest';
import { SendNowShortcut } from './send-now-shortcut';

function press(key: string, timeStamp: number, modifiers: Partial<KeyboardEvent> = {}) {
  return {
    key,
    timeStamp,
    ctrlKey: false,
    altKey: false,
    metaKey: false,
    shiftKey: false,
    ...modifiers,
  } as KeyboardEvent;
}
const control = { ctrlKey: true };

describe('SendNowShortcut', () => {
  it('takes Control+X then S, with Control held or not', () => {
    const shortcut = new SendNowShortcut();
    expect(shortcut.press(press('x', 0, control), false)).toBe('started');
    expect(shortcut.press(press('s', 300), false)).toBe('completed');
    expect(shortcut.press(press('x', 1000, control), false)).toBe('started');
    expect(shortcut.press(press('Control', 1100, control), false)).toBe('none');
    expect(shortcut.press(press('s', 1200, control), false)).toBe('completed');
  });

  it('takes Control+Enter', () => {
    expect(new SendNowShortcut().press(press('Enter', 0, control), false)).toBe('completed');
  });

  it('leaves the letters of a message alone', () => {
    const shortcut = new SendNowShortcut();
    expect(shortcut.press(press('s', 0), false)).toBe('none');
    shortcut.press(press('x', 100, control), false);
    expect(shortcut.press(press('a', 200), false)).toBe('none');
    expect(shortcut.press(press('s', 300), false)).toBe('none');
    shortcut.press(press('x', 1000, control), false);
    expect(shortcut.press(press('s', 5000), false)).toBe('none');
  });

  it('leaves Control+X to cut a selected text', () => {
    const shortcut = new SendNowShortcut();
    expect(shortcut.press(press('x', 0, control), true)).toBe('none');
    expect(shortcut.press(press('s', 100), false)).toBe('none');
  });
});
