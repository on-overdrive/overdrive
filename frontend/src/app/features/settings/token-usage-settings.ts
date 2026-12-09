import { Component, computed, inject, signal } from '@angular/core';
import { Service as UsageService, type TokenHistory } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { friendlyModelName } from '@shared/model-names';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import {
  dateOfDay,
  modelsOf,
  periodsOf,
  rangeStart,
  type TokenPeriod,
  type TokenRange,
} from './token-history';

const RANGES: SegmentOption<TokenRange>[] = [
  { value: 'days', label: '30 days' },
  { value: 'months', label: 'Months' },
];

/** Below this amount of dollars, the cost keeps its cents. */
const MINIMUM_CENTS_AMOUNT = 100;

/**
 * Every token Claude Code used on this computer: the totals, a bar for each
 * day or month, and the share of each model.
 */
@Component({
  selector: 'app-token-usage-settings',
  imports: [TranslatePipe, SegmentedControl],
  templateUrl: './token-usage-settings.html',
  styleUrls: ['./settings-section.css', './settings-card.css', './token-usage-settings.css'],
})
export class TokenUsageSettings {
  private readonly i18n = inject(I18nStore);
  protected readonly ranges = RANGES;
  protected readonly range = signal<TokenRange>('days');
  protected readonly history = signal<TokenHistory | undefined>(undefined);
  protected readonly failure = signal('');
  protected readonly hovered = signal<TokenPeriod | undefined>(undefined);
  private readonly today = new Date();

  protected readonly days = computed(() => this.history()?.days ?? []);

  protected readonly allTime = computed(() =>
    this.days().reduce(
      (sum, usage) => ({
        total: sum.total + usage.tokens.total,
        apiCost: sum.apiCost + usage.tokens.apiCost,
        unpriced: sum.unpriced || usage.tokens.unpricedTokens > 0,
      }),
      { total: 0, apiCost: 0, unpriced: false },
    ),
  );

  protected readonly firstDay = computed(() => {
    const first = this.days()[0]?.day;
    return first
      ? new Intl.DateTimeFormat(this.i18n.language(), { dateStyle: 'medium' }).format(
          dateOfDay(first),
        )
      : '';
  });

  protected readonly lastMonth = computed(() =>
    periodsOf(this.days(), 'days', this.today).reduce((sum, period) => sum + period.total, 0),
  );

  protected readonly periods = computed(() => periodsOf(this.days(), this.range(), this.today));
  private readonly maximum = computed(() =>
    Math.max(0, ...this.periods().map((period) => period.total)),
  );
  protected readonly scale = computed(() => this.compact(this.maximum()));

  /** What the chart reads out: the bar under the pointer, or the latest one. */
  protected readonly readout = computed(() => {
    const period = this.hovered() ?? this.periods().at(-1);
    return period ? this.describe(period) : '';
  });

  protected readonly models = computed(() => {
    const models = modelsOf(this.days(), rangeStart(this.range(), this.today));
    const total = models.reduce((sum, model) => sum + model.total, 0);
    return models.map((model) => ({
      name: model.model ? friendlyModelName(model.model) : this.i18n.t('Unknown model'),
      identifier: model.model,
      tokens: this.compact(model.total),
      cost: model.apiCost > 0 ? this.money(model.apiCost) : '',
      share: total > 0 ? (model.total / total) * 100 : 0,
    }));
  });

  constructor() {
    void this.load();
  }

  protected heightOf(period: TokenPeriod): number {
    const maximum = this.maximum();
    return maximum > 0 ? (period.total / maximum) * 100 : 0;
  }

  protected labelOf(period: TokenPeriod | undefined): string {
    if (!period) {
      return '';
    }
    const options: Intl.DateTimeFormatOptions =
      this.range() === 'days'
        ? { day: 'numeric', month: 'short' }
        : { month: 'short', year: 'numeric' };
    return new Intl.DateTimeFormat(this.i18n.language(), options).format(period.start);
  }

  protected describe(period: TokenPeriod): string {
    const parts = [
      this.labelOf(period),
      this.i18n.t('{count} tokens', { count: this.compact(period.total) }),
    ];
    if (period.apiCost > 0) {
      parts.push(this.money(period.apiCost));
    }
    return parts.join(' · ');
  }

  protected compact(tokens: number): string {
    return new Intl.NumberFormat(this.i18n.language(), {
      notation: 'compact',
      maximumFractionDigits: 1,
    }).format(tokens);
  }

  protected money(dollars: number): string {
    return new Intl.NumberFormat(this.i18n.language(), {
      style: 'currency',
      currency: 'USD',
      maximumFractionDigits: dollars < MINIMUM_CENTS_AMOUNT ? 2 : 0,
    }).format(dollars);
  }

  private async load(): Promise<void> {
    if (!inDesktopHost()) {
      this.history.set({ days: [], readAt: '' });
      return;
    }
    try {
      this.history.set(await UsageService.TokenHistory());
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
  }
}
