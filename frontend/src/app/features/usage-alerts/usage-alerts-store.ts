import { inject, Injectable } from '@angular/core';
import type { BudgetReachedEvent, UsageAlertEvent } from '@backend/domain';
import { Service as NotificationsService } from '@backend/features/notifications';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { NotificationTarget } from '@features/workspace-shell/notification-target';
import { I18nStore } from '@shared/i18n/i18n-store';
import { budgetRow, budgetTitle } from './budget-alerts';
import { alertRows, alertSummary, alertTaskId, alertTitle } from './usage-alerts';

/** An alert stays long enough to read the conversations it names. */
const TOAST_MILLISECONDS = 20_000;

/**
 * Shows in the window the alerts of the Claude limits filling up fast; the
 * system shows them while the window is in the background.
 */
@Injectable({ providedIn: 'root' })
export class UsageAlertsStore {
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly target = inject(NotificationTarget);

  constructor() {
    if (inDesktopHost()) {
      onRuntimeEvent<UsageAlertEvent>('usage:alert', (alert) => void this.show(alert));
      onRuntimeEvent<BudgetReachedEvent>(
        'usage:budget-reached',
        (reached) => void this.showBudget(reached),
      );
    }
  }

  private async showBudget(reached: BudgetReachedEvent): Promise<void> {
    if (!(await wanted())) {
      return;
    }
    this.toasts.show(
      this.i18n.t(budgetTitle(reached)),
      'warning',
      {
        label: this.i18n.t('Open'),
        run: () => this.target.open({ taskId: reached.taskId }),
      },
      TOAST_MILLISECONDS,
      { rows: [budgetRow(reached, this.i18n.language())] },
    );
  }

  private async show(alert: UsageAlertEvent): Promise<void> {
    const title = alertTitle(alert);
    if (!title || !(await wanted())) {
      return;
    }
    const summary = alertSummary(alert, this.i18n.language());
    const taskId = alertTaskId(alert);
    const action = taskId
      ? { label: this.i18n.t('Open'), run: () => this.target.open({ taskId }) }
      : undefined;
    this.toasts.show(this.i18n.t(title), 'warning', action, TOAST_MILLISECONDS, {
      summary: this.i18n.t(summary.text, summary.values),
      rows: alertRows(alert),
    });
  }
}

/** Whether the user wants these alerts: notifications on, and this kind too. */
async function wanted(): Promise<boolean> {
  try {
    const [enabled, kinds] = await Promise.all([
      NotificationsService.Enabled(),
      NotificationsService.Kinds(),
    ]);
    return enabled && (kinds?.['usage'] ?? true);
  } catch {
    return true;
  }
}
