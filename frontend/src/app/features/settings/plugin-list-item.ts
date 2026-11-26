import { Component, computed, input, output } from '@angular/core';
import type { Description } from '@backend/features/plugins';

/** A plugin with what it contributes and its enable switch. */
@Component({
  selector: 'app-plugin-list-item',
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
    </div>
    <label class="switch">
      <input
        type="checkbox"
        [checked]="plugin().enabled"
        [disabled]="!!plugin().error"
        (change)="toggled.emit($any($event.target).checked)"
      />
      Enabled
    </label>
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-4) 0;
      border-bottom: 1px solid var(--color-border);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
    }
    .name {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .version,
    .contributions {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 400;
    }
    .error {
      color: var(--color-danger);
      font-size: var(--text-sm);
    }
    .switch {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
  `,
})
export class PluginListItem {
  readonly plugin = input.required<Description>();
  readonly toggled = output<boolean>();
  protected readonly contributions = computed(() => {
    const plugin = this.plugin();
    const parts = [
      [plugin.themeCount, 'theme'],
      [plugin.agentCount, 'agent'],
      [plugin.profileCount, 'profile'],
    ]
      .filter(([count]) => (count as number) > 0)
      .map(([count, noun]) => `${count} ${noun}${count === 1 ? '' : 's'}`);
    return parts.join(' · ') || 'No contribution';
  });
}
