import { Component, inject } from '@angular/core';
import { UsageStore } from '@core/workspace/usage-store';
import { timeUntil } from '@shared/time-until';
import { UsageMeter } from '@shared/usage-meter';

/** The five hour and seven day limits of the Claude plan, when known. */
@Component({
  selector: 'app-plan-usage',
  imports: [UsageMeter],
  template: `
    @if (usage.currentFiveHour(); as window) {
      <app-usage-meter
        label="5h"
        [percentage]="window.usedPercentage"
        [detail]="'Claude five hour limit, resets in ' + resetIn(window.resetsAt)"
      />
    }
    @if (usage.currentSevenDay(); as window) {
      <app-usage-meter
        label="7d"
        [percentage]="window.usedPercentage"
        [detail]="'Claude weekly limit, resets in ' + resetIn(window.resetsAt)"
      />
    }
  `,
  styles: `
    :host {
      display: inline-flex;
      gap: var(--space-6);
    }
  `,
})
export class PlanUsage {
  protected readonly usage = inject(UsageStore);

  protected resetIn(resetsAt: string): string {
    return timeUntil(resetsAt);
  }
}
