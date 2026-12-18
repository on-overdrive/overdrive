import { Component, computed, input, linkedSignal, output, signal } from '@angular/core';
import { Access, type Description } from '@backend/features/plugins';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { PluginPermissionList, type PermissionChange } from './plugin-permission-list';
import { PluginSettingsForm } from './plugin-settings-form';

/** Accesses the user chose for permissions of a plugin. */
export type PermissionAccesses = Record<string, Access>;

/**
 * A plugin with what it contributes, where it comes from, its actions and its
 * permissions, opened for review while some are undecided.
 */
@Component({
  selector: 'app-plugin-list-item',
  imports: [TranslatePipe, Icon, IconButton, PluginPermissionList, PluginSettingsForm],
  template: `
    <div class="row">
      <div class="text">
        <span class="name"
          >{{ plugin().name }} <span class="version">{{ plugin().version }}</span>
          @if (plugin().verified) {
            <span
              class="verified"
              [attr.title]="'From the official repositories of Overdrive, unchanged' | t"
              ><app-icon name="verified" [size]="13" />{{ 'Verified' | t }}</span
            >
          }
        </span>
        @if (plugin().error) {
          <span class="error">{{ plugin().error }}</span>
        } @else {
          <span class="muted">{{ plugin().description }}</span>
          <span class="contributions">{{ contributions() }}</span>
        }
        @if (plugin().source) {
          <span class="source monospace" [attr.title]="plugin().source">{{ plugin().source }}</span>
        }
        @if (permissionCount() > 0) {
          <button type="button" class="link" (click)="expanded.set(!expanded())">
            {{
              (expanded() ? 'Hide the permissions' : 'Permissions ({count})')
                | t: { count: permissionCount() }
            }}
          </button>
        }
        @if (settingCount() > 0 && !plugin().error) {
          <button type="button" class="link" (click)="settingsShown.set(!settingsShown())">
            {{
              (settingsShown() ? 'Hide the settings' : 'Settings ({count})')
                | t: { count: settingCount() }
            }}
          </button>
        }
      </div>
      @if (plugin().source) {
        <app-icon-button
          icon="pull"
          label="Update the plugin"
          [disabled]="busy()"
          (pressed)="updateRequested.emit()"
        />
      }
      <app-icon-button
        icon="trash"
        label="Uninstall the plugin"
        tone="danger"
        [disabled]="busy()"
        (pressed)="uninstallRequested.emit()"
      />
      <input
        type="checkbox"
        class="switch"
        [attr.aria-label]="'Enable {name}' | t: { name: plugin().name }"
        [checked]="plugin().enabled"
        [disabled]="!!plugin().error || busy()"
        (change)="toggled.emit($any($event.target).checked)"
      />
    </div>
    @if (plugin().needsReview && !plugin().error) {
      <div class="review">
        <span>{{
          (plugin().runsCode
            ? 'This plugin runs code. Review what it may do: nothing runs before you approve.'
            : 'Review what this plugin may do: nothing applies before you approve'
          ) | t
        }}</span>
        <button type="button" class="button small primary" [disabled]="busy()" (click)="approve()">
          {{ 'Approve' | t }}
        </button>
      </div>
    }
    @if (settingsShown() && settingCount() > 0) {
      <app-plugin-settings-form
        [pluginIdentifier]="plugin().identifier"
        [settings]="plugin().settings ?? []"
      />
    }
    @if (expanded() && permissionCount() > 0) {
      <app-plugin-permission-list
        class="permissions"
        [permissions]="plugin().permissions ?? []"
        [disabled]="busy()"
        (changed)="change($event)"
      />
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      padding: var(--space-4) 0;
      border-bottom: 1px solid var(--color-border);
    }
    .row {
      display: flex;
      align-items: center;
      gap: var(--space-3);
    }
    .link {
      align-self: flex-start;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-size: var(--text-xs);
      cursor: pointer;
    }
    .review {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-3) var(--space-4);
      border: 1px solid var(--color-border-strong);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      color: var(--color-text);
      font-size: var(--text-sm);
    }
    .review span {
      flex: 1;
    }
    .permissions {
      padding: 0 var(--space-4);
      border-radius: var(--radius-md);
      background: var(--color-surface);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
      margin-right: var(--space-3);
    }
    .name {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .verified {
      display: inline-flex;
      align-items: center;
      gap: var(--space-1);
      margin-left: var(--space-2);
      color: var(--color-info);
      font-size: var(--text-xs);
      font-weight: 500;
      vertical-align: middle;
    }
    .version,
    .contributions,
    .source {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 400;
    }
    .source {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .error {
      color: var(--color-danger);
      font-size: var(--text-sm);
    }
  `,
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
