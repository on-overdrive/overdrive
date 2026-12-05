import { Component, inject, signal } from '@angular/core';
import { UsageStore } from '@core/workspace/usage-store';
import { timeUntil } from '@shared/time-until';
import { UsageMeter } from '@shared/usage-meter';
import { FIVE_HOUR_WINDOW_MILLISECONDS, SEVEN_DAY_WINDOW_MILLISECONDS } from '@shared/usage-pace';
import { UsagePopover, type UsageWindowName } from './usage-popover';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The five hour and seven day limits of the Claude plan, when known. */
@Component({
  selector: 'app-plan-usage',
  imports: [TranslatePipe, UsageMeter, UsagePopover],
  template: `
    @if (usage.currentFiveHour(); as window) {
      <button
        type="button"
        class="meter"
        [attr.aria-expanded]="openWindow() === 'fiveHour'"
        (click)="toggle('fiveHour')"
      >
        <app-usage-meter
          label="5h"
          [percentage]="window.usedPercentage"
          [pace]="usage.paceOf(window, fiveHours)"
          [detail]="
            'Claude five hour limit, resets in {duration}'
              | t: { duration: resetIn(window.resetsAt) }
          "
        />
      </button>
    }
    @if (usage.currentSevenDay(); as window) {
      <button
        type="button"
        class="meter"
        [attr.aria-expanded]="openWindow() === 'sevenDay'"
        (click)="toggle('sevenDay')"
      >
        <app-usage-meter
          label="7d"
          [percentage]="window.usedPercentage"
          [pace]="usage.paceOf(window, sevenDays)"
          [detail]="
            'Claude weekly limit, resets in {duration}' | t: { duration: resetIn(window.resetsAt) }
          "
        />
      </button>
    }
    @if (openWindow(); as window) {
      <app-usage-popover
        [window]="window"
        (windowChange)="openWindow.set($event)"
        (closed)="openWindow.set(undefined)"
      />
    }
  `,
  styles: `
    :host {
      position: relative;
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
    }
    /* Without a limit to show, the meter takes no place, nor a gap of the bar. */
    :host:empty {
      display: none;
    }
    /* A box of the height of the other items of the status bar, the meter
       centred in it rather than set on a line of text. */
    .meter {
      display: inline-flex;
      align-items: center;
      height: var(--status-item-height, 22px);
      padding: 0 var(--space-3);
      line-height: 1;
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      cursor: pointer;
    }
    .meter:hover,
    .meter[aria-expanded='true'] {
      background: var(--color-hover);
    }
  `,
})
export class PlanUsage {
  protected readonly usage = inject(UsageStore);
  protected readonly fiveHours = FIVE_HOUR_WINDOW_MILLISECONDS;
  protected readonly sevenDays = SEVEN_DAY_WINDOW_MILLISECONDS;
  protected readonly openWindow = signal<UsageWindowName | undefined>(undefined);

  protected toggle(window: UsageWindowName): void {
    this.openWindow.update((open) => (open === window ? undefined : window));
  }

  protected resetIn(resetsAt: string): string {
    return timeUntil(resetsAt);
  }
}
