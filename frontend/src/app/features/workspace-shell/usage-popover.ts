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
import { Icon } from '@shared/icon';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { timeUntil } from '@shared/time-until';
import { UsageChart } from './usage-chart';

/** A plan window of Claude: five hours or seven days. */
export type UsageWindowName = 'fiveHour' | 'sevenDay';

const WINDOWS: SegmentOption<UsageWindowName>[] = [
  { value: 'fiveHour', label: '5 hours' },
  { value: 'sevenDay', label: '7 days' },
];

/** How often the report is read again while the popover is open. */
const REFRESH_MILLISECONDS = 60_000;
const TOKENS_PER_MILLION = 1_000_000;

/**
 * Where a plan window stands: the share used, when the limit would be
 * reached at the recent pace, the tokens used and the next reset.
 */
@Component({
  selector: 'app-usage-popover',
  imports: [DecimalPipe, Icon, SegmentedControl, UsageChart],
  templateUrl: './usage-popover.html',
  styleUrl: './usage-popover.css',
  host: {
    role: 'dialog',
    'aria-label': 'Claude plan usage',
    '(document:pointerdown)': 'closeOutside($event)',
    '(document:keydown.escape)': 'closed.emit()',
  },
})
export class UsagePopover {
  readonly window = model<UsageWindowName>('fiveHour');
  readonly closed = output<void>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  protected readonly windows = WINDOWS;
  protected readonly report = signal<WindowReport | undefined>(undefined);
  protected readonly failure = signal('');

  protected readonly resetText = computed(() => {
    const report = this.report();
    return report ? `${formatTime(report.resetsAt)} · in ${timeUntil(report.resetsAt)}` : '';
  });

  /** When the limit falls at the recent pace, or what is left at the reset. */
  protected readonly forecast = computed(() => {
    const projection = this.report()?.projection;
    if (!projection) {
      return { warning: false, text: 'Not enough history yet to tell a pace.' };
    }
    if (projection.limitAt) {
      return {
        warning: true,
        text: `Limit reached around ${formatTime(projection.limitAt)}, in ${timeUntil(projection.limitAt)}`,
      };
    }
    return {
      warning: false,
      text: `Enough until the reset: about ${Math.round(projection.percentageAtReset)}% by then`,
    };
  });

  protected readonly pace = computed(() => {
    const rate = this.report()?.projection?.ratePerHour;
    if (rate === undefined) {
      return '';
    }
    const perDay = this.window() === 'sevenDay';
    const value = perDay ? rate * 24 : rate;
    return `${value >= 0 ? '+' : ''}${value.toFixed(1)}% per ${perDay ? 'day' : 'hour'}`;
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
      void this.load(window);
      const timer = setInterval(() => void this.load(window), REFRESH_MILLISECONDS);
      onCleanup(() => clearInterval(timer));
    });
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
      this.report.set(await UsageService.Report(window));
      this.failure.set('');
    } catch (error) {
      this.report.set(undefined);
      this.failure.set(readFailure(error).message);
    }
  }
}

function millions(tokens: number): string {
  const value = tokens / TOKENS_PER_MILLION;
  return `${value < 10 ? value.toFixed(2) : value.toFixed(1)} M`;
}

function formatTime(value: string): string {
  const date = new Date(value);
  const sameDay = date.toDateString() === new Date().toDateString();
  return date.toLocaleString(undefined, {
    weekday: sameDay ? undefined : 'short',
    hour: '2-digit',
    minute: '2-digit',
  });
}
