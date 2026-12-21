import { Component, computed, inject, input, signal } from '@angular/core';
import { Service as ThemesService } from '@backend/features/themes';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ThemeLoader } from '@core/theme/theme-loader';
import type { Appearance } from '@core/theme/theme-definition';
import { ThemeStore } from '@core/theme/theme-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A theme as the picker shows it. */
interface ThemeChoice {
  identifier: string;
  name: string;
  background: string;
  accent: string;
}

/** The themes of styles.css, chosen with an empty identifier. */
const DEFAULT_THEMES: Record<Appearance, ThemeChoice> = {
  light: { identifier: '', name: 'Overdrive light', background: '#f6f7f8', accent: '#5d866c' },
  dark: { identifier: '', name: 'Overdrive dark', background: '#16181d', accent: '#d96868' },
};

/** The bundled, user and plugin themes, with a preview of their colors. */
@Component({
  selector: 'app-theme-picker',
  imports: [TranslatePipe, Icon, IconButton],
  templateUrl: './theme-picker.html',
  styleUrl: './theme-picker.css',
})
export class ThemePicker {
  /** Shows the themes alone, without the heading and the explanation. */
  readonly compact = input(false);
  protected readonly themeStore = inject(ThemeStore);
  /** The default theme of each appearance first, then the custom ones. */
  protected readonly groups = computed(() =>
    (['light', 'dark'] as const).map((appearance) => ({
      appearance,
      label: appearance === 'dark' ? 'Dark' : 'Light',
      themes: [
        DEFAULT_THEMES[appearance],
        ...this.themeStore
          .customThemes()
          .filter((theme) => theme.appearance === appearance)
          .map((theme) => ({
            identifier: theme.identifier,
            name: theme.name,
            background: theme.tokens['--color-background'],
            accent: theme.tokens['--color-accent'],
          })),
      ],
    })),
  );
  protected readonly loader = inject(ThemeLoader);
  protected readonly directory = signal('');

  constructor() {
    if (inDesktopHost()) {
      void ThemesService.Directory().then((directory) => this.directory.set(directory));
    }
  }
}
