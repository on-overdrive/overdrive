import { Component, computed, inject, input } from '@angular/core';
import type { BackgroundShell } from '@backend/domain';
import { I18nStore } from '@shared/i18n/i18n-store';
import { Icon } from '@shared/icon/icon';

/**
 * Tells that agents run commands in the background, such as a development
 * server: a terminal icon with their count, the commands in its title.
 */
@Component({
  selector: 'app-background-shells-badge',
  imports: [Icon],
  host: { '[attr.title]': 'title()', '[attr.aria-label]': 'title()', role: 'img' },
  template: `<app-icon name="terminal" [size]="11" />{{ shells().length }}`,
  styleUrl: './background-shells-badge.css',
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
