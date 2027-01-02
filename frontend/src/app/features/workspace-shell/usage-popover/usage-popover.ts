import {
  Component,
  computed,
  effect,
  inject,
  model,
  output,
  signal,
  ElementRef,
} from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { Service as UsageService, type WindowReport } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { timeOfDay } from '@shared/time-of-day';
import { timeUntil } from '@shared/time-until';
import { UsageChart } from '../usage-chart/usage-chart';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';

/** A plan window of Claude: five hours or seven days. */
export type UsageWindowName = 'fiveHour' | 'sevenDay';

const WINDOWS: SegmentOption<UsageWindowName>[] = [
  { value: 'fiveHour', label: '5 hours' },
  { value: 'sevenDay', label: '7 days' },
];

/** How often the report is read again while the popover is open. */
const REFRESH_MILLISECONDS = 60_000;
/** A seven day limit due sooner than this shows its pace per hour. */
const PACE_PER_HOUR_MILLISECONDS = 24 * 3_600_000;
/** The facts a report usually tells: the forecast, the tokens and their price. */
const PLACEHOLDER_FACTS = [1, 2, 3];
const TOKENS_PER_MILLION = 1_000_000;
/** Below this amount of dollars, the cost keeps its cents. */
const MINIMUM_CENTS_AMOUNT = 100;

/**
 * Where a plan window stands: the share used, when the limit would be
 * reached at the present pace, the tokens used and the next reset.
 */
@Component({
  selector: 'app-usage-popover',
  imports: [TranslatePipe, DecimalPipe, Icon, IconButton, SegmentedControl, UsageChart],
  templateUrl: './usage-popover.html',
  styleUrl: './usage-popover.css',
  host: {
    role: 'dialog',
    'aria-label': 'Claude plan usage',
    '(document:pointerdown)': 'closeOutside($event)',
    '(document:keydown.escape)': '$event.preventDefault(); closed.emit()',
  },
})
export class UsagePopover {
  readonly window = model<UsageWindowName>('fiveHour');
  readonly closed = output<void>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly i18n = inject(I18nStore);
  protected readonly windows = WINDOWS;
  protected readonly placeholderFacts = PLACEHOLDER_FACTS;
  protected readonly report = signal<WindowReport | undefined>(undefined);
  protected readonly failure = signal('');
  protected readonly refreshing = signal(false);
  /** The report shown is still the one of the other window. */
  protected readonly switching = computed(() => {
    const report = this.report();
    return report !== undefined && report.window !== this.window();
  });

  /** The reset, shown beside the share used: in how long, and when. */
  protected readonly reset = computed(() => {
    const report = this.report();
    return report
      ? {
          duration: timeUntil(report.resetsAt),
          time: timeOfDay(report.resetsAt, this.i18n.language()),
        }
      : { duration: '', time: '' };
  });

  /** What the tokens of the window would have cost through the API. */
  protected readonly apiCost = computed(() => {
    const tokens = this.report()?.tokens;
    if (!tokens || tokens.apiCost <= 0) {
      return undefined;
    }
    return {
      amount: new Intl.NumberFormat(this.i18n.language(), {
        style: 'currency',
        currency: 'USD',
        maximumFractionDigits: tokens.apiCost < MINIMUM_CENTS_AMOUNT ? 2 : 0,
      }).format(tokens.apiCost),
      partial: tokens.unpricedTokens > 0,
    };
  });

  /** When the limit falls at the present pace, or what is left at the reset. */
  protected readonly forecast = computed(() => {
    const projection = this.report()?.projection;
    if (!projection) {
      return { warning: false, text: this.i18n.t('Not enough history yet to tell a pace') };
    }
    if (projection.limitAt) {
      return {
        warning: true,
        text: this.i18n.t('Limit reached around {time}, in {duration}', {
          time: timeOfDay(projection.limitAt, this.i18n.language()),
          duration: timeUntil(projection.limitAt),
        }),
      };
    }
    return {
      warning: false,
      text: this.i18n.t('Enough until the reset: about {percentage}% by then', {
        percentage: Math.round(projection.percentageAtReset),
      }),
    };
  });

  protected readonly pace = computed(() => {
    const projection = this.report()?.projection;
    if (!projection) {
      return '';
    }
    const rate = projection.ratePerHour;
    const limitIsNear =
      projection.limitAt !== null &&
      new Date(projection.limitAt).getTime() - Date.now() < PACE_PER_HOUR_MILLISECONDS;
    const perDay = this.window() === 'sevenDay' && !limitIsNear;
    const value = perDay ? rate * 24 : rate;
    const amount = `${value >= 0 ? '+' : ''}${value.toFixed(1)}`;
    return this.i18n.t(perDay ? '{amount}% per day' : '{amount}% per hour', { amount });
  });

  protected readonly tokens = computed(() => {
    const tokens = this.report()?.tokens;
    if (!tokens || tokens.total === 0) {
      return undefined;
    }
    return {
      total: millions(tokens.total),
      details: [
        `input ${millions(tokens.input)}`,
        `output ${millions(tokens.output)}`,
        `cache ${millions(tokens.cacheRead + tokens.cacheCreation)}`,
      ].join(' · '),
    };
  });

  constructor() {
    effect((onCleanup) => {
      const window = this.window();
      this.failure.set('');
      void this.load(window);
      const timer = setInterval(() => void this.load(window), REFRESH_MILLISECONDS);
      onCleanup(() => clearInterval(timer));
    });
  }

  protected async refresh(): Promise<void> {
    this.refreshing.set(true);
    await this.load(this.window());
    this.refreshing.set(false);
  }

  protected closeOutside(event: PointerEvent): void {
    const target = event.target as Node;
    // The meters toggle the popover themselves.
    const meters = this.host.nativeElement.parentElement;
    if (!meters?.contains(target)) {
      this.closed.emit();
    }
  }

  private async load(window: UsageWindowName): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      const report = await UsageService.Report(window);
      // The user may have switched to the other window meanwhile.
      if (window !== this.window()) {
        return;
      }
      this.report.set(report);
      this.failure.set('');
    } catch (error) {
      if (window !== this.window()) {
        return;
      }
      this.report.set(undefined);
      this.failure.set(readFailure(error).message);
    }
  }
}

function millions(tokens: number): string {
  const value = tokens / TOKENS_PER_MILLION;
  return `${value < 10 ? value.toFixed(2) : value.toFixed(1)} M`;
}
