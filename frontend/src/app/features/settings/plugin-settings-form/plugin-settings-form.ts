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
  templateUrl: './plugin-settings-form.html',
  styleUrl: './plugin-settings-form.css',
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
