import { Component, inject, signal } from '@angular/core';
import { NotificationHistoryStore } from '@core/notifications/notification-history-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { NotificationPanel } from '../notification-panel/notification-panel';

/** Past this many unread notifications, the badge shows "99+". */
const MAXIMUM_BADGE_COUNT = 99;

/** The bell of the status bar, with the number of unread notifications. */
@Component({
  selector: 'app-notification-button',
  imports: [Icon, TranslatePipe, NotificationPanel],
  templateUrl: './notification-button.html',
  styleUrl: './notification-button.css',
})
export class NotificationButton {
  protected readonly history = inject(NotificationHistoryStore);
  protected readonly open = signal(false);

  protected badge(): string {
    const unread = this.history.unread();
    return unread > MAXIMUM_BADGE_COUNT ? `${MAXIMUM_BADGE_COUNT}+` : String(unread);
  }
}
