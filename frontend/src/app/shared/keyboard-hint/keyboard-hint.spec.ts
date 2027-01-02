import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { KeyboardHint } from './keyboard-hint';

describe('the keys of a command', () => {
  afterEach(() => localStorage.clear());

  it('follow the shortcut of the user, and go with it', async () => {
    const registry = TestBed.inject(CommandRegistry);
    registry.register({
      identifier: 'palette.open',
      title: 'Open',
      group: 'General',
      shortcut: 'Mod+K',
      run: () => undefined,
    });
    const fixture = TestBed.createComponent(KeyboardHint);
    fixture.componentRef.setInput('command', 'palette.open');
    const keys = async () => {
      await fixture.whenStable();
      const elements = (fixture.nativeElement as HTMLElement).querySelectorAll('kbd');
      return [...elements].map((key) => key.textContent);
    };

    expect(await keys()).toEqual(['Ctrl', 'K']);
    registry.changeShortcut('palette.open', 'Mod+P');
    expect(await keys()).toEqual(['Ctrl', 'P']);
    registry.changeShortcut('palette.open', '');
    expect(await keys()).toEqual([]);
  });
});
