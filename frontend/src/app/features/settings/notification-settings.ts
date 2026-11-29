import { Component, signal } from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { NotificationSoundSettings } from './notification-sound-settings';
import { SystemNotifications } from './system-notifications';

/** Turns the native notifications on or off. */
@Component({
  selector: 'app-notification-settings',
  imports: [TranslatePipe, NotificationSoundSettings, SystemNotifications],
  template: `
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Agent notifications' | t }}</span>
          <span class="row-hint">
            {{ 'A question, a finished turn or a failure, unless you are looking at it.' | t }}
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
