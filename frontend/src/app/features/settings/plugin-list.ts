import { Component, inject, signal } from '@angular/core';
import {
  Service as PluginsService,
  type Access,
  type Description,
} from '@backend/features/plugins';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { IconButton } from '@shared/icon-button';
import { PluginInstallForm } from './plugin-install-form';
import { PluginListItem } from './plugin-list-item';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The installed plugins, enabled or not, and the form installing new ones. */
@Component({
  selector: 'app-plugin-list',
  imports: [TranslatePipe, PluginListItem, PluginInstallForm, IconButton],
  template: `
    <div class="heading">
      <p class="muted">
        {{ 'Folders with a' | t }} <span class="monospace">plugin.json</span>
        {{
          'manifest. Plugins add themes, agents, profiles, styles, commands, status bar items and panels, and can run code in a sandbox. They may only do what you allow.'
            | t
        }}
      </p>
      <app-icon-button icon="refresh" label="Reload the plugins" (pressed)="reload()" />
    </div>
    <app-plugin-install-form (installed)="installed($event)" />
    <div>
      @for (plugin of plugins(); track plugin.identifier) {
        <app-plugin-list-item
          [plugin]="plugin"
          [busy]="busy() === plugin.identifier"
          (toggled)="setEnabled(plugin, $event)"
          (updateRequested)="update(plugin)"
          (uninstallRequested)="uninstall(plugin)"
          (permissionsChanged)="setPermissions(plugin, $event)"
        />
      } @empty {
        <p class="muted">{{ 'No plugin installed.' | t }}</p>
      }
    </div>
    <p class="field-hint">
      {{ 'Plugins folder:' | t }} <span class="monospace">{{ directory() }}</span>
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
  private readonly confirmation = inject(ConfirmationStore);
  private readonly i18n = inject(I18nStore);
  protected readonly plugins = signal<Description[]>([]);
  protected readonly directory = signal('');
  /** The identifier of the plugin being updated or uninstalled. */
  protected readonly busy = signal<string | undefined>(undefined);

  constructor() {
    if (inDesktopHost()) {
      void PluginsService.List().then((plugins) => this.plugins.set(plugins ?? []));
      void PluginsService.Directory().then((directory) => this.directory.set(directory));
    }
  }

  protected async reload(): Promise<void> {
    await this.show(PluginsService.Reload());
  }

  protected async installed(plugins: Description[]): Promise<void> {
    await this.show(Promise.resolve(plugins));
    this.toasts.show('Plugin installed.');
  }

  protected async setEnabled(plugin: Description, enabled: boolean): Promise<void> {
    await this.show(PluginsService.SetEnabled(plugin.identifier, enabled));
  }

  protected async setPermissions(
    plugin: Description,
    accesses: Record<string, Access>,
  ): Promise<void> {
    this.busy.set(plugin.identifier);
    try {
      await this.show(PluginsService.SetPermissions(plugin.identifier, accesses));
    } finally {
      this.busy.set(undefined);
    }
  }

  protected async update(plugin: Description): Promise<void> {
    this.busy.set(plugin.identifier);
    try {
      await this.show(PluginsService.Update(plugin.identifier));
    } finally {
      this.busy.set(undefined);
    }
  }

  protected async uninstall(plugin: Description): Promise<void> {
    const confirmed = await this.confirmation.ask({
      title: this.i18n.t('Uninstall {name}?', { name: plugin.name }),
      message: this.i18n.t('This deletes {folder}.', { folder: plugin.directory }),
      confirmLabel: 'Uninstall',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    this.busy.set(plugin.identifier);
    try {
      await this.show(PluginsService.Uninstall(plugin.identifier));
    } finally {
      this.busy.set(undefined);
    }
  }

  private async show(request: Promise<Description[] | null>): Promise<void> {
    try {
      this.plugins.set((await request) ?? []);
      await this.agents.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
