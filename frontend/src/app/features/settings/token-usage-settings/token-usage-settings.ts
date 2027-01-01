import { Component, computed, inject, signal } from '@angular/core';
import { Service as UsageService, type TokenHistory } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { friendlyModelName } from '@shared/model-names';
import { SegmentedControl } from '@shared/segmented-control/segmented-control';
import { ActivityYear } from '../activity-year/activity-year';
import { TokenBreakdown } from '../token-breakdown/token-breakdown';
import { TokenCacheCard } from '../token-cache-card/token-cache-card';
import { TokenTaskCosts } from '../token-task-costs/token-task-costs';
import { TokenShareList, type ShareRow } from '../token-share-list/token-share-list';
import { compactTokens, dollars } from '@core/usage/token-format';
import {
  TIME_RANGES,
  dateOfDay,
  isMonthly,
  rangeStart,
  storedRange,
  storeRange,
  type TimeRange,
} from '@core/usage/time-range';
import { firstDayOf, modelsOf, periodsOf, type TokenPeriod } from '@core/usage/token-history';

/**
 * The activity of each day, then every token Claude Code used on this
 * computer: the totals, a bar for each day or month, and the share of each
 * model, project, conversation and tool. One range applies to them all.
 */
@Component({
  selector: 'app-token-usage-settings',
  imports: [
    ActivityYear,
    TranslatePipe,
    SegmentedControl,
    TokenShareList,
    TokenCacheCard,
    TokenTaskCosts,
    TokenBreakdown,
  ],
  templateUrl: './token-usage-settings.html',
  styleUrls: ['../settings-section.css', '../settings-card.css', './token-usage-settings.css'],
})
export class TokenUsageSettings {
  private readonly i18n = inject(I18nStore);
  protected readonly ranges = TIME_RANGES;
  protected readonly range = signal<TimeRange>(storedRange());
  protected readonly history = signal<TokenHistory | undefined>(undefined);
  protected readonly failure = signal('');
  protected readonly hovered = signal<TokenPeriod | undefined>(undefined);
  private readonly today = new Date();

  protected readonly days = computed(() => this.history()?.days ?? []);

  /** The first day of the range, as 2006-01-02; empty for every day. */
  protected readonly since = computed(() => rangeStart(this.range(), this.today));
  private readonly daysInRange = computed(() =>
    this.days().filter((usage) => usage.day >= this.since()),
  );

  protected readonly totals = computed(() => {
    const total = this.daysInRange().reduce(
      (sum, usage) => ({
        tokens: sum.tokens + usage.tokens.total,
        apiCost: sum.apiCost + usage.tokens.apiCost,
        unpriced: sum.unpriced || usage.tokens.unpricedTokens > 0,
      }),
      { tokens: 0, apiCost: 0, unpriced: false },
    );
    const activeDays = new Set(
      this.daysInRange()
        .filter((usage) => usage.tokens.total > 0)
        .map((usage) => usage.day),
    ).size;
    return { ...total, perActiveDay: activeDays > 0 ? total.tokens / activeDays : 0 };
  });

  /** When the count starts: with the range, or with the first tokens known. */
  protected readonly firstDay = computed(() => {
    const known = firstDayOf(this.days());
    const first = known > this.since() ? known : this.since();
    return new Intl.DateTimeFormat(this.i18n.language(), { dateStyle: 'medium' }).format(
      dateOfDay(first),
    );
  });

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

  protected readonly models = computed<ShareRow[]>(() =>
    modelsOf(this.days(), this.since()).map((model) => ({
      key: model.model,
      name: model.model ? friendlyModelName(model.model) : this.i18n.t('Unknown model'),
      tooltip: model.model,
      total: model.total,
      apiCost: model.apiCost,
    })),
  );

  constructor() {
    void this.load();
  }

  protected choose(range: TimeRange): void {
    this.range.set(range);
    storeRange(range);
  }

  protected heightOf(period: TokenPeriod): number {
    const maximum = this.maximum();
    return maximum > 0 ? (period.total / maximum) * 100 : 0;
  }

  protected labelOf(period: TokenPeriod | undefined): string {
    if (!period) {
      return '';
    }
    const options: Intl.DateTimeFormatOptions = isMonthly(this.range())
      ? { month: 'short', year: 'numeric' }
      : { day: 'numeric', month: 'short' };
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
    return compactTokens(this.i18n.language(), tokens);
  }

  protected money(amount: number): string {
    return dollars(this.i18n.language(), amount);
  }

  private async load(): Promise<void> {
    if (!inDesktopHost()) {
      this.history.set({
        days: [],
        projects: [],
        conversations: [],
        tools: [],
        cacheRebuilds: [],
        labels: {},
        tasks: {},
        readAt: '',
      });
      return;
    }
    try {
      this.history.set(await UsageService.TokenHistory());
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
  }
}
