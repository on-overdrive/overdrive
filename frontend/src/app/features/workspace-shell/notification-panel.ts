import { Component, inject, output } from '@angular/core';
import type { Entry } from '@backend/features/notifications';
import { NotificationHistoryStore } from '@core/notifications/notification-history-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon, type IconName } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { NotificationTarget } from './notification-target';

/** The icon of each kind of notification. */
const KIND_ICONS: Record<string, IconName> = {
  question: 'question',
  finished: 'check',
  failure: 'failed',
  script: 'failed',
  ssh: 'terminal',
  build: 'build',
  pullRequest: 'pullRequest',
  merged: 'merged',
  usage: 'gauge',
};

/** The text of the notifications of an agent, which the backend writes in English. */
const AGENT_MESSAGES: Record<string, string> = {
  question: 'The agent is waiting for you.',
  finished: 'The agent finished its turn.',
  failure: 'The agent stopped with an error.',
  merged: 'The pull request was merged automatically.',
};

/** The history of the notifications, above the bell of the status bar. */
@Component({
  selector: 'app-notification-panel',
  imports: [TranslatePipe, Icon, IconButton],
  host: { '(document:keydown.escape)': 'closed.emit()' },
  template: `
    <div class="backdrop" (click)="closed.emit()"></div>
    <section class="panel" role="dialog" [attr.aria-label]="'Notifications' | t">
      <header>
        <span class="heading">{{ 'Notifications' | t }}</span>
        @if (history.unread() > 0) {
          <app-icon-button
            icon="readAll"
            label="Mark all as read"
            [size]="14"
            (pressed)="run(history.markRead())"
          />
        }
        @if (history.hasEntries()) {
          <app-icon-button
            icon="trash"
            label="Clear the notifications"
            [size]="14"
            (pressed)="run(history.clear())"
          />
        }
      </header>
      @if (history.hasEntries()) {
        <ul>
          @for (entry of history.entries(); track entry.id) {
            <li>
              <button
                type="button"
                [class.unread]="!entry.read"
                [attr.data-kind]="entry.kind"
                (click)="open(entry)"
              >
                <app-icon class="kind" [name]="iconOf(entry)" [size]="16" />
                <span class="text">
                  <span class="title">{{ entry.title | t }}</span>
                  <span class="body">{{ bodyOf(entry) | t }}</span>
                </span>
                <span class="when">{{ when(entry) }}</span>
              </button>
            </li>
          }
        </ul>
      } @else {
        <p class="empty">{{ 'No notification yet.' | t }}</p>
      }
    </section>
  `,
  styleUrl: './notification-panel.css',
})
export class NotificationPanel {
  readonly closed = output<void>();
  protected readonly history = inject(NotificationHistoryStore);
  private readonly target = inject(NotificationTarget);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected iconOf(entry: Entry): IconName {
    return KIND_ICONS[entry.kind] ?? 'bell';
  }

  protected bodyOf(entry: Entry): string {
    return AGENT_MESSAGES[entry.kind] ?? entry.body;
  }

  protected when(entry: Entry): string {
    return timeSince(entry.createdAt, this.i18n.language());
  }

  protected open(entry: Entry): void {
    this.closed.emit();
    this.run(this.history.markRead(entry));
    this.target.open(entry);
  }

  protected run(action: Promise<void>): void {
    action.catch((error: unknown) => this.toasts.showFailure(error));
  }
}
