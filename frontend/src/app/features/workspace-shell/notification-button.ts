import { Component, inject, signal } from '@angular/core';
import { NotificationHistoryStore } from '@core/notifications/notification-history-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { NotificationPanel } from './notification-panel';

/** Past this many unread notifications, the badge shows "99+". */
const MAXIMUM_BADGE_COUNT = 99;

/** The bell of the status bar, with the number of unread notifications. */
@Component({
  selector: 'app-notification-button',
  imports: [Icon, TranslatePipe, NotificationPanel],
  template: `
    <button
      type="button"
      class="bell"
      [class.active]="open()"
      [attr.aria-expanded]="open()"
      [attr.aria-label]="'Notifications' | t"
      [title]="'Notifications' | t"
      (click)="open.set(!open())"
    >
      <app-icon name="bell" [size]="14" />
      @if (history.unread() > 0) {
        <span class="badge" aria-hidden="true">{{ badge() }}</span>
      }
    </button>
    @if (open()) {
      <app-notification-panel (closed)="open.set(false)" />
    }
  `,
  styles: `
    :host {
      display: inline-flex;
    }
    .bell {
      position: relative;
      display: inline-flex;
      align-items: center;
      height: var(--status-item-height, 22px);
      padding: 0 var(--space-3);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    .bell:hover,
    .bell.active {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .badge {
      position: absolute;
      top: -4px;
      right: -4px;
      min-width: 14px;
      height: 14px;
      padding: 0 3px;
      border-radius: 999px;
      background: var(--color-danger);
      color: var(--color-on-accent);
      font-size: 9px;
      font-weight: 700;
      line-height: 14px;
      text-align: center;
      pointer-events: none;
    }
  `,
})
export class NotificationButton {
  protected readonly history = inject(NotificationHistoryStore);
  protected readonly open = signal(false);

  protected badge(): string {
    const unread = this.history.unread();
    return unread > MAXIMUM_BADGE_COUNT ? `${MAXIMUM_BADGE_COUNT}+` : String(unread);
  }
}
