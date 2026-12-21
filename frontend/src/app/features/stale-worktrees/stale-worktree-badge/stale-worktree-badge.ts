import { Component, computed, inject } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Marks a worktree whose pull request was merged more than a day ago. */
@Component({
  selector: 'app-stale-worktree-badge',
  imports: [Icon, TranslatePipe],
  host: { '[title]': 'hint()', '[attr.aria-label]': 'hint()' },
  template: `<app-icon name="merged" [size]="12" />{{ 'Stale' | t }}`,
  styleUrl: './stale-worktree-badge.css',
})
export class StaleWorktreeBadge {
  private readonly i18n = inject(I18nStore);
  protected readonly hint = computed(() =>
    this.i18n.t('Merged more than a day ago: this worktree can be deleted'),
  );
}
