import { Component, inject, output } from '@angular/core';
import type { Entry } from '@backend/features/notifications';
import { NotificationHistoryStore } from '@core/notifications/notification-history-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon, type IconName } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { NotificationTarget } from '../notification-target';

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
  question: 'The agent is waiting for you',
  finished: 'The agent finished its turn',
  failure: 'The agent stopped with an error',
  merged: 'The pull request was merged automatically',
};

/** The history of the notifications, above the bell of the status bar. */
@Component({
  selector: 'app-notification-panel',
  imports: [TranslatePipe, Icon, IconButton],
  host: { '(document:keydown.escape)': '$event.preventDefault(); closed.emit()' },
  templateUrl: './notification-panel.html',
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
