import { Component, computed, inject, input } from '@angular/core';
import type { BackgroundShell } from '@backend/domain';
import { I18nStore } from '@shared/i18n/i18n-store';
import { Icon } from '@shared/icon';

/**
 * Tells that agents run commands in the background, such as a development
 * server: a terminal icon with their count, the commands in its title.
 */
@Component({
  selector: 'app-background-shells-badge',
  imports: [Icon],
  host: { '[attr.title]': 'title()', '[attr.aria-label]': 'title()', role: 'img' },
  template: `<app-icon name="terminal" [size]="11" />{{ shells().length }}`,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: 2px;
      height: 16px;
      padding: 0 var(--space-2);
      border-radius: 8px;
      background: color-mix(in srgb, var(--color-info) 16%, transparent);
      color: var(--color-info);
      font-size: var(--text-xs);
      font-variant-numeric: tabular-nums;
      font-weight: 600;
      line-height: 1;
    }
  `,
})
export class BackgroundShellsBadge {
  readonly shells = input.required<BackgroundShell[]>();
  private readonly i18n = inject(I18nStore);
  protected readonly title = computed(() => {
    const heading = this.i18n.t('{count} shells running in the background', {
      count: this.shells().length,
    });
    return [heading, ...this.shells().map((shell) => `• ${shell.command}`)].join('\n');
  });
}
