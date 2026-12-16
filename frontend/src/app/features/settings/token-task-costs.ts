import { Component, computed, inject, input } from '@angular/core';
import type { TokenHistory } from '@backend/features/usage';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { dollars } from './token-format';
import { TokenShareList, type ShareRow } from './token-share-list';
import { mergedTotalOf, taskTotalsOf } from './token-tasks';

/** What each task used, and what a merged pull request costs on average. */
@Component({
  selector: 'app-token-task-costs',
  imports: [TranslatePipe, TokenShareList],
  template: `
    @if (merged(); as merged) {
      <section>
        <h3 class="card-title">{{ 'Merged pull requests' | t }}</h3>
        <div class="card">
          <div class="row">
            <span class="row-text">
              <span class="row-label">{{ 'Average cost of a merged pull request' | t }}</span>
              <span class="row-hint">{{
                'Merged in this range: {count}. Everything spent on their tasks counts, at the API prices.'
                  | t: { count: merged.count }
              }}</span>
            </span>
            <span class="value">{{ merged.average }}</span>
          </div>
        </div>
      </section>
    }
    @if (tasks().length > 0) {
      <app-token-share-list
        title="Tasks"
        [rows]="tasks()"
        hint="The conversations Overdrive ran, those of removed tasks included when it still knew them. Merges are noted from this version on."
      />
    }
  `,
  styleUrls: ['./settings-card.css'],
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
