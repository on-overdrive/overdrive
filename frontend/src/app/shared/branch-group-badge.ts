import { Component, computed, inject, input } from '@angular/core';
import { Icon } from './icon';
import { I18nStore } from './i18n/i18n-store';

/**
 * Marks a workspace whose branch is also checked out in other projects: the
 * colour of the branch and the number of projects of the change.
 */
@Component({
  selector: 'app-branch-group-badge',
  imports: [Icon],
  host: {
    '[style.--group-color]': 'color()',
    '[attr.title]': 'title()',
    '[attr.aria-label]': 'title()',
    role: 'img',
  },
  template: `<app-icon name="branch" [size]="10" />{{ projectCount() }}`,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: 2px;
      height: 16px;
      padding: 0 5px;
      border-radius: 8px;
      background: color-mix(in srgb, var(--group-color) 20%, transparent);
      color: var(--group-color);
      font-size: var(--text-xs);
      font-weight: 600;
      line-height: 1;
    }
  `,
})
export class BranchGroupBadge {
  readonly color = input.required<string>();
  readonly projectCount = input.required<number>();
  /** The other projects of the change. */
  readonly otherProjects = input<string[]>([]);
  private readonly i18n = inject(I18nStore);
  protected readonly title = computed(() =>
    this.i18n.t('Same branch in {projects}', { projects: this.otherProjects().join(', ') }),
  );
}
