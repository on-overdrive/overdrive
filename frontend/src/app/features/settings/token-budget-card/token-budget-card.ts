import { Component, inject, signal } from '@angular/core';
import { type BudgetSettings, Service as UsageService } from '@backend/features/usage';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';

const amounts = (...dollars: number[]): SegmentOption<string>[] => [
  { value: '0', label: 'None' },
  ...dollars.map((amount) => ({ value: `${amount}`, label: `$${amount}` })),
];

const DEFAULT_SETTINGS: BudgetSettings = { unattended: 0, stopUnattended: true, task: 0 };

/** What agents may spend before Overdrive warns, or stops them. */
@Component({
  selector: 'app-token-budget-card',
  imports: [TranslatePipe, SegmentedControl],
  templateUrl: './token-budget-card.html',
  styleUrls: ['../settings-card.css'],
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
