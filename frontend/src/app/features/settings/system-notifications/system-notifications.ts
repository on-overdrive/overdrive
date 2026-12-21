import { Component, DestroyRef, inject, signal } from '@angular/core';
import { Service as NotificationsService, type SystemState } from '@backend/features/notifications';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Whether the system lets the notifications through, with a way to check. */
@Component({
  selector: 'app-system-notifications',
  imports: [TranslatePipe],
  templateUrl: './system-notifications.html',
  styleUrl: '../settings-card.css',
  styles: `
    :host {
      display: block;
    }
    .blocked {
      color: var(--color-warning);
    }
    .actions {
      display: flex;
      gap: var(--space-4);
    }
  `,
})
export class SystemNotifications {
  private readonly toasts = inject(ToastStore);
  protected readonly state = signal<SystemState | undefined>(undefined);

  constructor() {
    // The user comes back from the system settings: read the answer again.
    const refresh = () => void this.refresh();
    window.addEventListener('focus', refresh);
    inject(DestroyRef).onDestroy(() => window.removeEventListener('focus', refresh));
    refresh();
  }

  protected async test(): Promise<void> {
    try {
      await NotificationsService.SendTest();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async openSettings(): Promise<void> {
    try {
      await NotificationsService.OpenSystemSettings();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.state.set(await NotificationsService.SystemState());
    }
  }
}
