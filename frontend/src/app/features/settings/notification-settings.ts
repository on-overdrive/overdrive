import { Component, signal } from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** Turns the native notifications on or off. */
@Component({
  selector: 'app-notification-settings',
  template: `
    <h3>Notifications</h3>
    <label class="toggle">
      <input type="checkbox" [checked]="enabled()" (change)="change($any($event.target).checked)" />
      Notify me when an agent asks a question, finishes its turn or fails
    </label>
    <p class="muted">Tasks you are looking at, in a focused window, never notify.</p>
  `,
  styleUrl: './settings-section.css',
  styles: `
    .toggle {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
  `,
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
