import { Component, inject, signal } from '@angular/core';
import { Service as ThemesService } from '@backend/features/themes';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ThemeLoader } from '@core/theme/theme-loader';
import { ThemeStore } from '@core/theme/theme-store';
import { IconButton } from '@shared/icon-button';

/** The bundled, user and plugin themes, with a preview of their colors. */
@Component({
  selector: 'app-theme-picker',
  imports: [IconButton],
  template: `
    <div class="heading">
      <span class="field-label">Themes</span>
      <app-icon-button icon="refresh" label="Reload the themes" (pressed)="loader.refresh()" />
    </div>
    <div class="themes">
      @for (theme of themeStore.customThemes(); track theme.identifier) {
        <button
          type="button"
          [attr.aria-pressed]="theme.identifier === themeStore.customThemeIdentifier()"
          (click)="themeStore.setCustomTheme(theme.identifier)"
        >
          <span class="swatch" [style.background]="theme.tokens['--color-background']">
            <span [style.background]="theme.tokens['--color-accent']"></span>
          </span>
          {{ theme.name }}
        </button>
      }
    </div>
    <p class="field-hint">
      Drop a theme JSON file in <span class="monospace">{{ directory() }}</span>, then reload.
    </p>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
    }
    .heading {
      display: flex;
      align-items: center;
      justify-content: space-between;
    }
    .themes {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
      gap: var(--space-4);
    }
    button {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      cursor: pointer;
    }
    button[aria-pressed='true'] {
      border-color: var(--color-accent);
      box-shadow: 0 0 0 3px var(--color-accent-soft);
    }
    .swatch {
      display: flex;
      align-items: flex-end;
      justify-content: flex-end;
      width: 28px;
      height: 20px;
      padding: 3px;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-sm);
    }
    .swatch span {
      width: 8px;
      height: 8px;
      border-radius: 50%;
    }
  `,
})
export class ThemePicker {
  protected readonly themeStore = inject(ThemeStore);
  protected readonly loader = inject(ThemeLoader);
  protected readonly directory = signal('');

  constructor() {
    if (inDesktopHost()) {
      void ThemesService.Directory().then((directory) => this.directory.set(directory));
    }
  }
}
