import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { PanelsStore } from '@core/workspace/panels-store';
import { SettingsDialog } from './settings-dialog';

describe('SettingsDialog', () => {
  const dialog = document.createElement('app-dialog-frame');
  afterEach(() => dialog.remove());

  it('leaves Escape to the dialog open over it', () => {
    TestBed.overrideComponent(SettingsDialog, {
      set: { imports: [], template: '<div #body></div>', templateUrl: undefined },
    });
    const panels = TestBed.inject(PanelsStore);
    panels.settingsOpen.set(true);
    TestBed.createComponent(SettingsDialog);
    const pressEscape = () =>
      document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));

    document.body.append(dialog);
    pressEscape();
    expect(panels.settingsOpen()).toBe(true);

    dialog.remove();
    pressEscape();
    expect(panels.settingsOpen()).toBe(false);
  });
});
