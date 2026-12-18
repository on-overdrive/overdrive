import { Component, effect, inject, input, signal } from '@angular/core';
import {
  Service as PluginsService,
  SettingType,
  type SettingDefinition,
} from '@backend/features/plugins';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The settings of a plugin, saved as soon as one changes. */
@Component({
  selector: 'app-plugin-settings-form',
  imports: [TranslatePipe],
  template: `
    @for (setting of settings(); track setting.identifier) {
      <label class="setting">
        <span class="title">{{ setting.title }}</span>
        @switch (setting.type) {
          @case (types.SettingTypeBoolean) {
            <input
              type="checkbox"
              class="switch"
              [checked]="values()[setting.identifier] === true"
              (change)="save(setting, $any($event.target).checked)"
            />
          }
          @case (types.SettingTypeChoice) {
            <select
              class="input"
              [value]="values()[setting.identifier]"
              (change)="save(setting, $any($event.target).value)"
            >
              @for (choice of setting.choices ?? []; track choice.value) {
                <option [value]="choice.value">{{ choice.title }}</option>
              }
            </select>
          }
          @case (types.SettingTypeNumber) {
            <input
              type="number"
              class="input"
              [value]="values()[setting.identifier]"
              (change)="save(setting, $any($event.target).valueAsNumber)"
            />
          }
          @default {
            <input
              type="text"
              class="input"
              [value]="values()[setting.identifier] ?? ''"
              (change)="save(setting, $any($event.target).value)"
            />
          }
        }
        @if (setting.description) {
          <span class="field-hint">{{ setting.description }}</span>
        }
      </label>
    } @empty {
      <p class="muted">{{ 'This plugin has no setting' | t }}</p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      padding: var(--space-4);
      border-radius: var(--radius-md);
      background: var(--color-surface);
    }
    .setting {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    .title {
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      font-weight: 500;
    }
  `,
})
export class PluginSettingsForm {
  readonly pluginIdentifier = input.required<string>();
  readonly settings = input.required<SettingDefinition[]>();
  private readonly toasts = inject(ToastStore);
  protected readonly types = SettingType;
  protected readonly values = signal<Record<string, unknown>>({});

  constructor() {
    effect(() => {
      const identifier = this.pluginIdentifier();
      if (inDesktopHost()) {
        void PluginsService.SettingValues(identifier).then((values) =>
          this.values.set(values ?? {}),
        );
      }
    });
  }

  protected async save(setting: SettingDefinition, value: unknown): Promise<void> {
    if (setting.type === SettingType.SettingTypeNumber && Number.isNaN(value)) {
      return;
    }
    const values = { ...this.values(), [setting.identifier]: value };
    try {
      await PluginsService.SaveSettingValues(this.pluginIdentifier(), values);
      this.values.set(values);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
