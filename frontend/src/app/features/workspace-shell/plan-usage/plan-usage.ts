import { Component, inject, signal } from '@angular/core';
import { UsageStore } from '@core/workspace/usage-store';
import { timeUntil } from '@shared/time-until';
import { UsageMeter } from '@shared/usage-meter/usage-meter';
import { UsagePopover, type UsageWindowName } from '../usage-popover/usage-popover';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The five hour and seven day limits of the Claude plan, when known. */
@Component({
  selector: 'app-plan-usage',
  imports: [TranslatePipe, UsageMeter, UsagePopover],
  templateUrl: './plan-usage.html',
  styleUrl: './plan-usage.css',
})
export class PlanUsage {
  protected readonly usage = inject(UsageStore);
  protected readonly openWindow = signal<UsageWindowName | undefined>(undefined);

  protected toggle(window: UsageWindowName): void {
    this.openWindow.update((open) => (open === window ? undefined : window));
  }

  protected resetIn(resetsAt: string): string {
    return timeUntil(resetsAt);
  }
}
