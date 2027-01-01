import { Component, signal } from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { NotificationKindSettings } from '../notification-kind-settings/notification-kind-settings';
import { SystemNotifications } from '../system-notifications/system-notifications';
import { UsageAlertSettings } from '../usage-alert-settings/usage-alert-settings';

/** Turns the notifications on or off, all at once or kind by kind, and chooses their sounds. */
@Component({
  selector: 'app-notification-settings',
  imports: [TranslatePipe, NotificationKindSettings, SystemNotifications, UsageAlertSettings],
  templateUrl: './notification-settings.html',
  styleUrls: ['../settings-section.css', '../settings-card.css'],
})
export class NotificationSettings {
  protected readonly enabled = signal(true);

  constructor() {
    if (inDesktopHost()) {
      void NotificationsService.Enabled().then((enabled) => this.enabled.set(enabled));
    }
  }

  protected async change(enabled: boolean): Promise<void> {
    this.enabled.set(enabled);
    if (inDesktopHost()) {
      await NotificationsService.SetEnabled(enabled);
    }
  }
}
