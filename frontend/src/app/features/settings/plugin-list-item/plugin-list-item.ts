import { Component, computed, input, linkedSignal, output, signal } from '@angular/core';
import { Access, type Description } from '@backend/features/plugins';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import {
  PluginPermissionList,
  type PermissionChange,
} from '../plugin-permission-list/plugin-permission-list';
import { PluginSettingsForm } from '../plugin-settings-form/plugin-settings-form';

/** Accesses the user chose for permissions of a plugin. */
export type PermissionAccesses = Record<string, Access>;

/**
 * A plugin with what it contributes, where it comes from, its actions and its
 * permissions, opened for review while some are undecided.
 */
@Component({
  selector: 'app-plugin-list-item',
  imports: [TranslatePipe, Icon, IconButton, PluginPermissionList, PluginSettingsForm],
  templateUrl: './plugin-list-item.html',
  styleUrl: './plugin-list-item.css',
})
export class PluginListItem {
  readonly plugin = input.required<Description>();
  readonly busy = input(false);
  readonly toggled = output<boolean>();
  readonly updateRequested = output();
  readonly uninstallRequested = output();
  readonly permissionsChanged = output<PermissionAccesses>();
  protected readonly permissionCount = computed(() => this.plugin().permissions?.length ?? 0);
  protected readonly settingCount = computed(() => this.plugin().settings?.length ?? 0);
  protected readonly settingsShown = signal(false);
  /** The permissions show while some wait for a review, and on demand. */
  protected readonly expanded = linkedSignal(() => this.plugin().needsReview);
  protected readonly contributions = computed(() => {
    const plugin = this.plugin();
    const parts = [
      [plugin.themeCount, 'theme'],
      [plugin.agentCount, 'agent'],
      [plugin.profileCount, 'profile'],
      [plugin.interfaceCount, 'interface change'],
    ]
      .filter(([count]) => (count as number) > 0)
      .map(([count, noun]) => `${count} ${noun}${count === 1 ? '' : 's'}`);
    return parts.join(' · ') || 'No contribution';
  });

  /** Gives every undecided permission its default access. */
  protected approve(): void {
    const accesses: PermissionAccesses = {};
    for (const permission of this.plugin().permissions ?? []) {
      if (!permission.reviewed) {
        accesses[permission.name] = permission.askable ? Access.AccessAsk : Access.AccessAllow;
      }
    }
    this.permissionsChanged.emit(accesses);
  }

  protected change(change: PermissionChange): void {
    this.permissionsChanged.emit({ [change.permission]: change.access });
  }
}
