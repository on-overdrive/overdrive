import { Component, computed, inject } from '@angular/core';
import { Icon } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Marks a worktree whose pull request was merged more than a day ago. */
@Component({
  selector: 'app-stale-worktree-badge',
  imports: [Icon, TranslatePipe],
  host: { '[title]': 'hint()', '[attr.aria-label]': 'hint()' },
  template: `<app-icon name="merged" [size]="12" />{{ 'Stale' | t }}`,
  styles: `
    :host {
      display: inline-flex;
      flex-shrink: 0;
      align-items: center;
      gap: var(--space-1);
      padding: 0 var(--space-2);
      border-radius: var(--radius-sm);
      background: color-mix(in srgb, var(--color-warning) 15%, transparent);
      color: var(--color-warning);
      font-size: var(--text-xs);
      font-weight: 600;
    }
  `,
})
export class StaleWorktreeBadge {
  private readonly i18n = inject(I18nStore);
  protected readonly hint = computed(() =>
    this.i18n.t('Merged more than a day ago: this worktree can be deleted.'),
  );
}
