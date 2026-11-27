import { Component, inject, signal } from '@angular/core';
import { Service as PluginsService, type Description } from '@backend/features/plugins';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { IconButton } from '@shared/icon-button';
import { PluginListItem } from './plugin-list-item';

/** The installed plugins, enabled or not. */
@Component({
  selector: 'app-plugin-list',
  imports: [PluginListItem, IconButton],
  template: `
    <div class="heading">
      <p class="muted">
        A plugin is a folder with a <span class="monospace">plugin.json</span> manifest contributing
        themes, custom agents and context profiles. Plugins run no code.
      </p>
      <app-icon-button icon="refresh" label="Reload the plugins" (pressed)="reload()" />
    </div>
    <div>
      @for (plugin of plugins(); track plugin.identifier) {
        <app-plugin-list-item [plugin]="plugin" (toggled)="setEnabled(plugin, $event)" />
      } @empty {
        <p class="muted">No plugin installed.</p>
      }
    </div>
    <p class="field-hint">
      Plugins folder: <span class="monospace">{{ directory() }}</span>
    </p>
  `,
  styleUrl: './settings-section.css',
  styles: `
    .heading {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: var(--space-5);
    }
  `,
})
export class PluginList {
  private readonly toasts = inject(ToastStore);
  private readonly agents = inject(AgentsStore);
  protected readonly plugins = signal<Description[]>([]);
  protected readonly directory = signal('');

  constructor() {
    if (inDesktopHost()) {
      void PluginsService.List().then((plugins) => this.plugins.set(plugins ?? []));
      void PluginsService.Directory().then((directory) => this.directory.set(directory));
    }
  }

  protected async reload(): Promise<void> {
    this.plugins.set((await PluginsService.Reload()) ?? []);
    await this.agents.refresh();
  }

  protected async setEnabled(plugin: Description, enabled: boolean): Promise<void> {
    try {
      this.plugins.set((await PluginsService.SetEnabled(plugin.identifier, enabled)) ?? []);
      await this.agents.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
