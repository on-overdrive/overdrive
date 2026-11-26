import { computed, Injectable, signal } from '@angular/core';
import type { ITheme } from '@xterm/xterm';
import { terminalPaletteFor } from './terminal-palettes';
import type { Appearance, AppearancePreference, ThemeDefinition } from './theme-definition';

const PREFERENCE_STORAGE_KEY = 'gouvern-ai.appearance';
const CUSTOM_THEME_STORAGE_KEY = 'gouvern-ai.custom-theme';
const DARK_MEDIA_QUERY = '(prefers-color-scheme: dark)';

/**
 * Applies the chosen appearance through a `data-theme` attribute on the
 * document, which the design tokens read, and overlays the tokens of a custom
 * theme. The choice is remembered on this computer.
 */
@Injectable({ providedIn: 'root' })
export class ThemeStore {
  readonly preference = signal<AppearancePreference>(readPreference());
  readonly customThemes = signal<ThemeDefinition[]>([]);
  readonly customThemeIdentifier = signal<string>(readStoredValue(CUSTOM_THEME_STORAGE_KEY));

  private readonly systemPrefersDark = signal(
    window.matchMedia?.(DARK_MEDIA_QUERY).matches ?? false,
  );
  private appliedTokenNames: string[] = [];

  readonly customTheme = computed(() =>
    this.customThemes().find((theme) => theme.identifier === this.customThemeIdentifier()),
  );

  readonly appearance = computed<Appearance>(() => {
    const custom = this.customTheme();
    if (custom) {
      return custom.appearance;
    }
    const preference = this.preference();
    if (preference === 'system') {
      return this.systemPrefersDark() ? 'dark' : 'light';
    }
    return preference;
  });

  readonly terminalTheme = computed<ITheme>(() => ({
    ...terminalPaletteFor(this.appearance()),
    ...(this.customTheme()?.terminal ?? {}),
  }));

  constructor() {
    window.matchMedia?.(DARK_MEDIA_QUERY).addEventListener('change', (event) => {
      this.systemPrefersDark.set(event.matches);
    });
    this.apply();
  }

  setPreference(preference: AppearancePreference): void {
    this.preference.set(preference);
    this.customThemeIdentifier.set('');
    storeValue(PREFERENCE_STORAGE_KEY, preference);
    storeValue(CUSTOM_THEME_STORAGE_KEY, '');
    this.apply();
  }

  setCustomTheme(identifier: string): void {
    this.customThemeIdentifier.set(identifier);
    storeValue(CUSTOM_THEME_STORAGE_KEY, identifier);
    this.apply();
  }

  setCustomThemes(themes: ThemeDefinition[]): void {
    this.customThemes.set(themes);
    this.apply();
  }

  /** Cycles light, dark and system, for the keyboard shortcut. */
  cyclePreference(): void {
    const order: AppearancePreference[] = ['light', 'dark', 'system'];
    const next = order[(order.indexOf(this.preference()) + 1) % order.length];
    this.setPreference(next);
  }

  private apply(): void {
    const root = document.documentElement;
    const custom = this.customTheme();
    const preference = this.preference();

    if (custom) {
      root.dataset['theme'] = custom.appearance;
    } else if (preference === 'system') {
      delete root.dataset['theme'];
    } else {
      root.dataset['theme'] = preference;
    }

    for (const name of this.appliedTokenNames) {
      root.style.removeProperty(name);
    }
    const tokens = custom?.tokens ?? {};
    this.appliedTokenNames = Object.keys(tokens).filter((name) => name.startsWith('--'));
    for (const name of this.appliedTokenNames) {
      root.style.setProperty(name, tokens[name]);
    }
  }
}

function readPreference(): AppearancePreference {
  const stored = readStoredValue(PREFERENCE_STORAGE_KEY);
  return stored === 'light' || stored === 'dark' ? stored : 'system';
}

function readStoredValue(key: string): string {
  try {
    return localStorage.getItem(key) ?? '';
  } catch {
    return '';
  }
}

function storeValue(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // The choice still applies to this session.
  }
}
