import { Component, computed, input, output } from '@angular/core';
import type { Description } from '@backend/features/plugins';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A plugin with what it contributes, where it comes from and its actions. */
@Component({
  selector: 'app-plugin-list-item',
  imports: [TranslatePipe, IconButton],
  template: `
    <div class="text">
      <span class="name"
        >{{ plugin().name }} <span class="version">{{ plugin().version }}</span></span
      >
      @if (plugin().error) {
        <span class="error">{{ plugin().error }}</span>
      } @else {
        <span class="muted">{{ plugin().description }}</span>
        <span class="contributions">{{ contributions() }}</span>
      }
      @if (plugin().source) {
        <span class="source monospace" [attr.title]="plugin().source">{{ plugin().source }}</span>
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
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-4) 0;
      border-bottom: 1px solid var(--color-border);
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
}
