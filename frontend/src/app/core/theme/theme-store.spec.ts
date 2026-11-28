import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import type { ThemeDefinition } from './theme-definition';
import { ThemeStore } from './theme-store';

const theme = (identifier: string, appearance: 'light' | 'dark'): ThemeDefinition => ({
  identifier,
  name: identifier,
  appearance,
  tokens: { '--color-background': '#000000' },
  terminal: {},
});

describe('ThemeStore', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });

  it('brings back the dark theme chosen after a detour through light', () => {
    const store = TestBed.inject(ThemeStore);
    store.setCustomThemes([theme('ember', 'dark'), theme('clay', 'light')]);

    store.chooseTheme('dark', 'ember');
    expect(store.appearance()).toBe('dark');
    expect(store.customTheme()?.identifier).toBe('ember');

    store.setPreference('light');
    expect(store.customTheme()).toBeUndefined();

    store.setPreference('dark');
    expect(store.customTheme()?.identifier).toBe('ember');
  });

  it('goes back to the default theme of an appearance', () => {
    const store = TestBed.inject(ThemeStore);
    store.setCustomThemes([theme('ember', 'dark')]);
    store.chooseTheme('dark', 'ember');

    store.chooseTheme('dark', '');
    expect(store.customTheme()).toBeUndefined();
    expect(store.appearance()).toBe('dark');
  });

  it('adopts the single theme remembered by earlier versions', () => {
    localStorage.setItem('overdrive.custom-theme', 'ember');
    const store = TestBed.inject(ThemeStore);
    store.setCustomThemes([theme('ember', 'dark')]);

    expect(store.chosenThemes().dark).toBe('ember');
  });
});
