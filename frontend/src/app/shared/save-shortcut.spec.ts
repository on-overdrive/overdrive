import { describe, expect, it } from 'vitest';
import { isSaveShortcut } from './save-shortcut';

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

describe('isSaveShortcut', () => {
  it('takes Ctrl+S and Command+S only', () => {
    expect(isSaveShortcut(press('s', { ctrlKey: true }))).toBe(true);
    expect(isSaveShortcut(press('S', { metaKey: true }))).toBe(true);
    expect(isSaveShortcut(press('s'))).toBe(false);
    expect(isSaveShortcut(press('s', { metaKey: true, shiftKey: true }))).toBe(false);
  });
});
