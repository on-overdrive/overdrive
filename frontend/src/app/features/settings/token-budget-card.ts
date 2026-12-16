import { Component, inject, signal } from '@angular/core';
import { type BudgetSettings, Service as UsageService } from '@backend/features/usage';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';

const amounts = (...dollars: number[]): SegmentOption<string>[] => [
  { value: '0', label: 'None' },
  ...dollars.map((amount) => ({ value: `${amount}`, label: `$${amount}` })),
];

const DEFAULT_SETTINGS: BudgetSettings = { unattended: 0, stopUnattended: true, task: 0 };

/** What agents may spend before Overdrive warns, or stops them. */
@Component({
  selector: 'app-token-budget-card',
  imports: [TranslatePipe, SegmentedControl],
  template: `
    <h3 class="card-title">{{ 'Budgets' | t }}</h3>
    <div class="card">
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Budget of an automatic run' | t }}</span>
          <span class="row-hint">{{
            'For each run of a scheduled task, or of a bot working in the background, at the API prices. Only Claude Code tells what it spends.'
              | t
          }}</span>
        </span>
        <app-segmented-control
          [options]="unattendedAmounts"
          [value]="'' + settings().unattended"
          (valueChange)="save({ unattended: +$event })"
        />
      </div>
      @if (settings().unattended > 0) {
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Stop the agent at its budget' | t }}</span>
            <span class="row-hint">{{
              'Its work so far stays, and its conversation can be resumed. Otherwise, a notification only warns. Checked every 30 seconds, so a run can go a little over.'
                | t
            }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="settings().stopUnattended"
            (change)="save({ stopUnattended: $any($event.target).checked })"
          />
        </label>
      }
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Budget of a task' | t }}</span>
          <span class="row-hint">{{
            'Warns each time a task you work on spends this much more, all its conversations together. It never stops an agent.'
              | t
          }}</span>
        </span>
        <app-segmented-control
          [options]="taskAmounts"
          [value]="'' + settings().task"
          (valueChange)="save({ task: +$event })"
        />
      </div>
    </div>
  `,
  styleUrls: ['./settings-card.css'],
  styles: `
    :host {
      display: block;
    }
  `,
})
export class TokenBudgetCard {
  private readonly toasts = inject(ToastStore);
  protected readonly unattendedAmounts = amounts(1, 2, 5, 10, 25);
  protected readonly taskAmounts = amounts(5, 10, 25, 50, 100);
  protected readonly settings = signal<BudgetSettings>(DEFAULT_SETTINGS);

  constructor() {
    if (inDesktopHost()) {
      void UsageService.BudgetSettings().then((settings) => this.settings.set(settings));
    }
  }

  protected async save(change: Partial<BudgetSettings>): Promise<void> {
    const previous = this.settings();
    const next = { ...previous, ...change };
    this.settings.set(next);
    if (!inDesktopHost()) {
      return;
    }
    try {
      await UsageService.SetBudgetSettings(next);
    } catch (error) {
      this.settings.set(previous);
      this.toasts.showFailure(error);
    }
  }
}
