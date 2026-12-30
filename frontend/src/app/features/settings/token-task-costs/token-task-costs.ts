import { Component, computed, inject, input } from '@angular/core';
import type { TokenHistory } from '@backend/features/usage';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { dollars } from '@core/usage/token-format';
import { TokenShareList, type ShareRow } from '../token-share-list/token-share-list';
import { mergedTotalOf, taskTotalsOf } from '@core/usage/token-tasks';

/** What each task used, and what a merged pull request costs on average. */
@Component({
  selector: 'app-token-task-costs',
  imports: [TranslatePipe, TokenShareList],
  templateUrl: './token-task-costs.html',
  styleUrls: ['../settings-card.css'],
  styles: `
    :host {
      display: contents;
    }
    .value {
      color: var(--color-text-strong);
      font-weight: 600;
      font-variant-numeric: tabular-nums;
    }
  `,
})
export class TokenTaskCosts {
  private readonly i18n = inject(I18nStore);
  readonly history = input.required<TokenHistory>();
  /** The first day counted, as 2006-01-02; every day when empty. */
  readonly since = input.required<string>();

  protected readonly merged = computed(() => {
    const { count, apiCost } = mergedTotalOf(this.history(), this.since());
    return count > 0
      ? { count, average: dollars(this.i18n.language(), apiCost / count) }
      : undefined;
  });

  protected readonly tasks = computed<ShareRow[]>(() =>
    taskTotalsOf(this.history(), this.since()).map(({ key, label, total, apiCost }) => ({
      key,
      name: label.title,
      detail: label.pullRequest
        ? this.i18n.t('#{number} merged', { number: label.pullRequest.number })
        : '',
      total,
      apiCost,
    })),
  );
}
