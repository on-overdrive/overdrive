import { Component, signal } from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { NotificationKindSettings } from './notification-kind-settings';
import { NotificationSoundSettings } from './notification-sound-settings';
import { SystemNotifications } from './system-notifications';

/** Turns the notifications on or off, all at once or kind by kind, and their sounds. */
@Component({
  selector: 'app-notification-settings',
  imports: [
    TranslatePipe,
    NotificationKindSettings,
    NotificationSoundSettings,
    SystemNotifications,
  ],
  template: `
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Notifications' | t }}</span>
          <span class="row-hint">
            {{ 'Turns them all on or off; choose them one by one below.' | t }}
          </span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="enabled()"
          (change)="change($any($event.target).checked)"
        />
      </label>
    </div>
    <app-notification-kind-settings [active]="enabled()" />
    <app-notification-sound-settings />
    <app-system-notifications />
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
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
