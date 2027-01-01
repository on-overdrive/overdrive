import { Component, computed, inject, input, signal } from '@angular/core';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { compactTokens, dollars } from '@core/usage/token-format';

/** One thing that used tokens: a model, a project, a conversation or a tool. */
export interface ShareRow {
  key: string;
  name: string;
  /** A second line, such as the project of a conversation. */
  detail?: string;
  tooltip?: string;
  total: number;
  apiCost: number;
  /** How many times a tool was called; left out for the rest. */
  calls?: number;
}

/** The rows shown before the user asks for every one. */
const ROWS_SHOWN = 8;

/**
 * A titled card listing what used the most tokens, each with its share of
 * the list's total.
 */
@Component({
  selector: 'app-token-share-list',
  imports: [TranslatePipe],
  templateUrl: './token-share-list.html',
  styleUrls: ['../settings-card.css', './token-share-list.css'],
})
export class TokenShareList {
  private readonly i18n = inject(I18nStore);
  readonly title = input.required<string>();
  readonly rows = input.required<ShareRow[]>();
  /** What the list counts, told under it. */
  readonly hint = input('');
  protected readonly expanded = signal(false);

  private readonly total = computed(() => this.rows().reduce((sum, row) => sum + row.total, 0));
  protected readonly hidden = computed(() => Math.max(0, this.rows().length - ROWS_SHOWN));

  protected readonly shown = computed(() => {
    const rows = this.expanded() ? this.rows() : this.rows().slice(0, ROWS_SHOWN);
    const total = this.total();
    const language = this.i18n.language();
    return rows.map((row) => ({
      ...row,
      tokens: compactTokens(language, row.total),
      cost: row.apiCost > 0 ? dollars(language, row.apiCost) : '',
      share: total > 0 ? (row.total / total) * 100 : 0,
      percent: total > 0 ? Math.round((row.total / total) * 100) : 0,
    }));
  });
}
