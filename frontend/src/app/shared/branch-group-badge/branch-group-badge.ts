import { Component, computed, inject, input } from '@angular/core';
import { Icon } from '../icon/icon';
import { I18nStore } from '../i18n/i18n-store';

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
  styleUrl: './branch-group-badge.css',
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
